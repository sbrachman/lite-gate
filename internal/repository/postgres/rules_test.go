package postgres

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRuleRepository_Create(t *testing.T) {
	if testDB == nil {
		t.Skip("Database not available")
	}

	ctx := context.Background()
	repo := NewRuleRepository(testDB)

	// Create test data prerequisites
	projectID, envID, flagID := setupTestFlag(t, ctx)

	t.Run("Create rule with condition and serveValue", func(t *testing.T) {
		input := domain.CreateRuleInput{
			FlagID:        flagID,
			EnvironmentID: envID,
			Name:          "Test Rule",
			Condition:     "user.country == \"US\"",
			ServeValue:    "us-welcome",
		}

		rule, err := repo.Create(ctx, input)
		require.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, rule.ID)
		assert.Equal(t, "Test Rule", rule.Name)
		assert.Equal(t, "user.country == \"US\"", rule.Condition)
		assert.Equal(t, "us-welcome", rule.ServeValue)
		assert.Equal(t, 0, rule.Priority)

		// Cleanup
		_ = repo.Delete(ctx, rule.ID)
	})

	t.Run("Create rule with serveValue (string)", func(t *testing.T) {
		input := domain.CreateRuleInput{
			FlagID:        flagID,
			EnvironmentID: envID,
			Name:          "String Serve Rule",
			Condition:     "user.tier == \"premium\"",
			ServeValue:    "premium-welcome",
		}

		rule, err := repo.Create(ctx, input)
		require.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, rule.ID)
		assert.Equal(t, "premium-welcome", rule.ServeValue)

		// Cleanup
		_ = repo.Delete(ctx, rule.ID)
	})

	t.Run("Create rule with serveValue (boolean)", func(t *testing.T) {
		input := domain.CreateRuleInput{
			FlagID:        flagID,
			EnvironmentID: envID,
			Name:          "Boolean Serve Rule",
			Condition:     "user.active == true",
			ServeValue:    true,
		}

		rule, err := repo.Create(ctx, input)
		require.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, rule.ID)
		assert.Equal(t, true, rule.ServeValue)

		// Cleanup
		_ = repo.Delete(ctx, rule.ID)
	})

	t.Run("Create rule with serveValue (number)", func(t *testing.T) {
		input := domain.CreateRuleInput{
			FlagID:        flagID,
			EnvironmentID: envID,
			Name:          "Number Serve Rule",
			Condition:     "user.score > 100",
			ServeValue:    float64(42),
		}

		rule, err := repo.Create(ctx, input)
		require.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, rule.ID)
		assert.Equal(t, float64(42), rule.ServeValue)

		// Cleanup
		_ = repo.Delete(ctx, rule.ID)
	})

	t.Run("Create rule with serveValue (JSON object)", func(t *testing.T) {
		jsonValue := map[string]interface{}{
			"theme":    "dark",
			"maxItems": float64(10),
		}
		input := domain.CreateRuleInput{
			FlagID:        flagID,
			EnvironmentID: envID,
			Name:          "JSON Serve Rule",
			Condition:     "user.premium == true",
			ServeValue:    jsonValue,
		}

		rule, err := repo.Create(ctx, input)
		require.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, rule.ID)
		assert.NotNil(t, rule.ServeValue)

		// Cleanup
		_ = repo.Delete(ctx, rule.ID)
	})

	t.Run("Create rule with rollout percentage", func(t *testing.T) {
		rollout := 50
		input := domain.CreateRuleInput{
			FlagID:         flagID,
			EnvironmentID:  envID,
			Name:           "Rollout Rule",
			Condition:      "true",
			ServeValue:     "rollout-test",
			RolloutPercent: &rollout,
		}

		rule, err := repo.Create(ctx, input)
		require.NoError(t, err)
		assert.NotNil(t, rule.RolloutPercent)
		assert.Equal(t, 50, *rule.RolloutPercent)

		// Cleanup
		_ = repo.Delete(ctx, rule.ID)
	})

	t.Run("Priority increments for each new rule", func(t *testing.T) {
		input1 := domain.CreateRuleInput{
			FlagID:        flagID,
			EnvironmentID: envID,
			Name:          "First Rule",
			Condition:     "true",
			ServeValue:    "first",
		}
		rule1, err := repo.Create(ctx, input1)
		require.NoError(t, err)

		input2 := domain.CreateRuleInput{
			FlagID:        flagID,
			EnvironmentID: envID,
			Name:          "Second Rule",
			Condition:     "true",
			ServeValue:    "second",
		}
		rule2, err := repo.Create(ctx, input2)
		require.NoError(t, err)

		assert.Equal(t, rule1.Priority+1, rule2.Priority)

		// Cleanup
		_ = repo.Delete(ctx, rule1.ID)
		_ = repo.Delete(ctx, rule2.ID)
	})

	// Cleanup test flag
	cleanupTestFlag(t, ctx, projectID)
}

func TestRuleRepository_GetByID(t *testing.T) {
	if testDB == nil {
		t.Skip("Database not available")
	}

	ctx := context.Background()
	repo := NewRuleRepository(testDB)

	projectID, envID, flagID := setupTestFlag(t, ctx)

	t.Run("Get existing rule", func(t *testing.T) {
		input := domain.CreateRuleInput{
			FlagID:        flagID,
			EnvironmentID: envID,
			Name:          "Test Rule",
			Condition:     "user.country == \"UK\"",
			ServeValue:    "uk-welcome",
		}
		created, err := repo.Create(ctx, input)
		require.NoError(t, err)

		found, err := repo.GetByID(ctx, created.ID)
		require.NoError(t, err)
		assert.Equal(t, created.ID, found.ID)
		assert.Equal(t, "Test Rule", found.Name)
		assert.Equal(t, "uk-welcome", found.ServeValue)

		_ = repo.Delete(ctx, created.ID)
	})

	t.Run("Get non-existent rule", func(t *testing.T) {
		_, err := repo.GetByID(ctx, uuid.New())
		assert.ErrorIs(t, err, domain.ErrNotFound)
	})

	cleanupTestFlag(t, ctx, projectID)
}

func TestRuleRepository_ListByFlagAndEnv(t *testing.T) {
	if testDB == nil {
		t.Skip("Database not available")
	}

	ctx := context.Background()
	repo := NewRuleRepository(testDB)

	projectID, envID, flagID := setupTestFlag(t, ctx)

	// Create multiple rules
	var ruleIDs []uuid.UUID
	for i := 0; i < 3; i++ {
		input := domain.CreateRuleInput{
			FlagID:        flagID,
			EnvironmentID: envID,
			Name:          "Rule " + string(rune('A'+i)),
			Condition:     "true",
			ServeValue:    i,
		}
		rule, err := repo.Create(ctx, input)
		require.NoError(t, err)
		ruleIDs = append(ruleIDs, rule.ID)
	}

	rules, err := repo.ListByFlagAndEnv(ctx, flagID, envID)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(rules), 3)

	// Should be ordered by priority
	for i := 1; i < len(rules); i++ {
		assert.GreaterOrEqual(t, rules[i].Priority, rules[i-1].Priority)
	}

	// Cleanup
	for _, id := range ruleIDs {
		_ = repo.Delete(ctx, id)
	}
	cleanupTestFlag(t, ctx, projectID)
}

func TestRuleRepository_Update(t *testing.T) {
	if testDB == nil {
		t.Skip("Database not available")
	}

	ctx := context.Background()
	repo := NewRuleRepository(testDB)

	projectID, envID, flagID := setupTestFlag(t, ctx)

	t.Run("Update name and condition", func(t *testing.T) {
		input := domain.CreateRuleInput{
			FlagID:        flagID,
			EnvironmentID: envID,
			Name:          "Original Name",
			Condition:     "true",
			ServeValue:    "original",
		}
		created, err := repo.Create(ctx, input)
		require.NoError(t, err)

		newName := "Updated Name"
		newCondition := "user.premium == true"
		updated, err := repo.Update(ctx, created.ID, domain.UpdateRuleInput{
			Name:      &newName,
			Condition: &newCondition,
		})
		require.NoError(t, err)
		assert.Equal(t, "Updated Name", updated.Name)
		assert.Equal(t, "user.premium == true", updated.Condition)

		_ = repo.Delete(ctx, created.ID)
	})

	t.Run("Update serveValue", func(t *testing.T) {
		input := domain.CreateRuleInput{
			FlagID:        flagID,
			EnvironmentID: envID,
			Name:          "Value Rule",
			Condition:     "true",
			ServeValue:    "old-value",
		}
		created, err := repo.Create(ctx, input)
		require.NoError(t, err)

		updated, err := repo.Update(ctx, created.ID, domain.UpdateRuleInput{
			ServeValue: "new-value",
		})
		require.NoError(t, err)
		assert.Equal(t, "new-value", updated.ServeValue)

		_ = repo.Delete(ctx, created.ID)
	})

	cleanupTestFlag(t, ctx, projectID)
}

func TestRuleRepository_Delete(t *testing.T) {
	if testDB == nil {
		t.Skip("Database not available")
	}

	ctx := context.Background()
	repo := NewRuleRepository(testDB)

	projectID, envID, flagID := setupTestFlag(t, ctx)

	t.Run("Delete existing rule", func(t *testing.T) {
		input := domain.CreateRuleInput{
			FlagID:        flagID,
			EnvironmentID: envID,
			Name:          "To Delete",
			Condition:     "true",
			ServeValue:    "delete-me",
		}
		created, err := repo.Create(ctx, input)
		require.NoError(t, err)

		err = repo.Delete(ctx, created.ID)
		require.NoError(t, err)

		_, err = repo.GetByID(ctx, created.ID)
		assert.ErrorIs(t, err, domain.ErrNotFound)
	})

	t.Run("Delete non-existent rule", func(t *testing.T) {
		err := repo.Delete(ctx, uuid.New())
		assert.ErrorIs(t, err, domain.ErrNotFound)
	})

	cleanupTestFlag(t, ctx, projectID)
}

func TestRuleRepository_Reorder(t *testing.T) {
	if testDB == nil {
		t.Skip("Database not available")
	}

	ctx := context.Background()
	repo := NewRuleRepository(testDB)

	projectID, envID, flagID := setupTestFlag(t, ctx)

	// Create 3 rules
	var rules []domain.Rule
	for i := 0; i < 3; i++ {
		input := domain.CreateRuleInput{
			FlagID:        flagID,
			EnvironmentID: envID,
			Name:          "Rule " + string(rune('A'+i)),
			Condition:     "true",
			ServeValue:    i,
		}
		rule, err := repo.Create(ctx, input)
		require.NoError(t, err)
		rules = append(rules, *rule)
	}

	// Reorder: C, A, B
	newOrder := []uuid.UUID{rules[2].ID, rules[0].ID, rules[1].ID}
	err := repo.Reorder(ctx, flagID, envID, newOrder)
	require.NoError(t, err)

	// Verify new order
	reordered, err := repo.ListByFlagAndEnv(ctx, flagID, envID)
	require.NoError(t, err)
	assert.Equal(t, rules[2].ID, reordered[0].ID)
	assert.Equal(t, rules[0].ID, reordered[1].ID)
	assert.Equal(t, rules[1].ID, reordered[2].ID)

	// Cleanup
	for _, r := range rules {
		_ = repo.Delete(ctx, r.ID)
	}
	cleanupTestFlag(t, ctx, projectID)
}

// Helper functions to set up test data

func setupTestFlag(t *testing.T, ctx context.Context) (projectID, envID, flagID uuid.UUID) {
	t.Helper()

	// Create organization
	orgID := uuid.New()
	slug := "test-org-" + orgID.String()[:8]
	_, err := testDB.Pool.Exec(ctx, `
		INSERT INTO organizations (id, name, slug, created_at, updated_at)
		VALUES ($1, 'Test Org', $2, NOW(), NOW())
	`, orgID, slug)
	require.NoError(t, err)

	// Create project
	projectID = uuid.New()
	projectKey := "test-project-" + projectID.String()[:8]
	_, err = testDB.Pool.Exec(ctx, `
		INSERT INTO projects (id, organization_id, name, key, created_at, updated_at)
		VALUES ($1, $2, 'Test Project', $3, NOW(), NOW())
	`, projectID, orgID, projectKey)
	require.NoError(t, err)

	// Create environment
	envID = uuid.New()
	envKey := "test-env-" + envID.String()[:8]
	sdkKey := "sdk_test_" + envID.String()[:8]
	_, err = testDB.Pool.Exec(ctx, `
		INSERT INTO environments (id, project_id, name, key, sdk_key, created_at)
		VALUES ($1, $2, 'Test Env', $3, $4, NOW())
	`, envID, projectID, envKey, sdkKey)
	require.NoError(t, err)

	// Create flag
	flagID = uuid.New()
	flagKey := "test-flag-" + flagID.String()[:8]
	_, err = testDB.Pool.Exec(ctx, `
		INSERT INTO flags (id, project_id, name, key, type, default_value, created_at, updated_at)
		VALUES ($1, $2, 'Test Flag', $3, 'boolean', 'false', NOW(), NOW())
	`, flagID, projectID, flagKey)
	require.NoError(t, err)

	return projectID, envID, flagID
}

func cleanupTestFlag(t *testing.T, ctx context.Context, projectID uuid.UUID) {
	t.Helper()

	// Delete in reverse order of dependencies
	testDB.Pool.Exec(ctx, "DELETE FROM flag_environments WHERE environment_id IN (SELECT id FROM environments WHERE project_id = $1)", projectID)
	testDB.Pool.Exec(ctx, "DELETE FROM rule_segments WHERE rule_id IN (SELECT id FROM rules WHERE flag_id IN (SELECT id FROM flags WHERE project_id = $1))", projectID)
	testDB.Pool.Exec(ctx, "DELETE FROM rules WHERE flag_id IN (SELECT id FROM flags WHERE project_id = $1)", projectID)
	testDB.Pool.Exec(ctx, "DELETE FROM variations WHERE flag_id IN (SELECT id FROM flags WHERE project_id = $1)", projectID)
	testDB.Pool.Exec(ctx, "DELETE FROM flags WHERE project_id = $1", projectID)
	testDB.Pool.Exec(ctx, "DELETE FROM environments WHERE project_id = $1", projectID)
	testDB.Pool.Exec(ctx, "DELETE FROM projects WHERE id = $1", projectID)
	testDB.Pool.Exec(ctx, "DELETE FROM organizations WHERE id IN (SELECT organization_id FROM projects WHERE id = $1)", projectID)
}
