package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFlagRepository_CRUD(t *testing.T) {
	if testDB == nil {
		t.Skip("Database not available")
	}

	ctx := context.Background()
	repo := NewFlagRepository(testDB)

	// Setup prerequisites: Org and Project
	projectID, _ := setupTestProject(t, ctx)

	t.Run("Create and Get Flag", func(t *testing.T) {
		input := domain.CreateFlagInput{
			ProjectID:    projectID,
			Name:         "New Feature",
			Key:          "new-feature-" + uuid.NewString()[:8],
			Type:         domain.FlagTypeBoolean,
			DefaultValue: json.RawMessage([]byte("false")),
		}

		created, err := repo.Create(ctx, input)
		require.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, created.ID)
		assert.Equal(t, input.Name, created.Name)
		assert.Equal(t, input.Key, created.Key)
		assert.Equal(t, input.Type, created.Type)
		assert.Equal(t, false, created.DefaultValue)

		found, err := repo.GetByID(ctx, created.ID)
		require.NoError(t, err)
		assert.Equal(t, created.ID, found.ID)
		assert.Equal(t, created.Name, found.Name)

		foundByKey, err := repo.GetByKey(ctx, projectID, input.Key)
		require.NoError(t, err)
		assert.Equal(t, created.ID, foundByKey.ID)
	})

	t.Run("Update Flag", func(t *testing.T) {
		input := domain.CreateFlagInput{
			ProjectID:    projectID,
			Name:         "Flag to Update",
			Key:          "update-me-" + uuid.NewString()[:8],
			Type:         domain.FlagTypeString,
			DefaultValue: json.RawMessage([]byte("\"old\"")),
		}
		created, _ := repo.Create(ctx, input)

		newName := "Updated Name"
		newDesc := "Updated Description"
		updated, err := repo.Update(ctx, created.ID, domain.UpdateFlagInput{
			Name:        &newName,
			Description: &newDesc,
		})
		require.NoError(t, err)
		assert.Equal(t, newName, updated.Name)
		assert.Equal(t, newDesc, updated.Description)
	})

	t.Run("Delete Flag", func(t *testing.T) {
		input := domain.CreateFlagInput{
			ProjectID:    projectID,
			Name:         "Flag to Delete",
			Key:          "delete-me-" + uuid.NewString()[:8],
			Type:         domain.FlagTypeBoolean,
			DefaultValue: json.RawMessage([]byte("false")),
		}
		created, _ := repo.Create(ctx, input)

		err := repo.Delete(ctx, created.ID)
		require.NoError(t, err)

		deleted, err := repo.GetByID(ctx, created.ID)
		assert.NoError(t, err)
		assert.NotNil(t, deleted.DeletedAt)
	})

	t.Run("List Flags by Project", func(t *testing.T) {
		// Create a few flags
		for i := 0; i < 3; i++ {
			repo.Create(ctx, domain.CreateFlagInput{
				ProjectID:    projectID,
				Name:         fmt.Sprintf("Listed Flag %d", i),
				Key:          fmt.Sprintf("list-flag-%d-%s", i, uuid.NewString()[:4]),
				Type:         domain.FlagTypeBoolean,
				DefaultValue: json.RawMessage([]byte("false")),
			})
		}

		flags, err := repo.ListByProject(ctx, projectID)
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(flags), 3)
	})

	t.Run("Soft Delete and Key Reuse", func(t *testing.T) {
		key := "reusable-key-" + uuid.NewString()[:8]
		input := domain.CreateFlagInput{
			ProjectID:    projectID,
			Name:         "Flag 1",
			Key:          key,
			Type:         domain.FlagTypeBoolean,
			DefaultValue: json.RawMessage([]byte("false")),
		}

		// 1. Create first flag
		created1, err := repo.Create(ctx, input)
		require.NoError(t, err)

		// 2. Soft delete it
		err = repo.Delete(ctx, created1.ID)
		require.NoError(t, err)

		// 3. Verify it's still retrievable but marked as deleted
		deleted, err := repo.GetByID(ctx, created1.ID)
		assert.NoError(t, err)
		assert.NotNil(t, deleted.DeletedAt)

		// 4. Verify we can reuse the key
		input2 := domain.CreateFlagInput{
			ProjectID:    projectID,
			Name:         "Flag 2 (Same Key)",
			Key:          key, // Reusing key
			Type:         domain.FlagTypeBoolean,
			DefaultValue: json.RawMessage([]byte("true")),
		}
		created2, err := repo.Create(ctx, input2)
		require.NoError(t, err)
		assert.NotEqual(t, created1.ID, created2.ID)
		assert.Equal(t, key, created2.Key)

		// 5. Restore original flag should FAIL due to conflict
		err = repo.Restore(ctx, created1.ID)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already in use")

		// 6. Delete the new flag
		err = repo.Delete(ctx, created2.ID)
		assert.NoError(t, err)

		// 7. Now Restore original flag should SUCCEED
		err = repo.Restore(ctx, created1.ID)
		assert.NoError(t, err)

		// 8. Verify it is active
		restoredFlag, err := repo.GetByID(ctx, created1.ID)
		assert.NoError(t, err)
		assert.Nil(t, restoredFlag.DeletedAt)
	})
}

func TestFlagRepository_EnvironmentSettings(t *testing.T) {
	if testDB == nil {
		t.Skip("Database not available")
	}

	ctx := context.Background()
	repo := NewFlagRepository(testDB)

	projectID, envID := setupTestProject(t, ctx)

	input := domain.CreateFlagInput{
		ProjectID:    projectID,
		Name:         "Env Settings Flag",
		Key:          "env-settings-" + uuid.NewString()[:8],
		Type:         domain.FlagTypeBoolean,
		DefaultValue: json.RawMessage([]byte("false")),
	}
	flag, _ := repo.Create(ctx, input)

	t.Run("Enable/Disable Flag in Environment", func(t *testing.T) {
		err := repo.SetFlagEnabled(ctx, flag.ID, envID, true)
		require.NoError(t, err)

		flagEnv, err := repo.GetFlagEnvironment(ctx, flag.ID, envID)
		require.NoError(t, err)
		assert.True(t, flagEnv.Enabled)

		err = repo.SetFlagEnabled(ctx, flag.ID, envID, false)
		require.NoError(t, err)

		flagEnv, _ = repo.GetFlagEnvironment(ctx, flag.ID, envID)
		assert.False(t, flagEnv.Enabled)
	})

	t.Run("Set Rollout Percentage", func(t *testing.T) {
		pct := 75
		err := repo.SetRolloutPercentage(ctx, flag.ID, envID, &pct)
		require.NoError(t, err)

		flagEnv, err := repo.GetFlagEnvironment(ctx, flag.ID, envID)
		require.NoError(t, err)
		assert.NotNil(t, flagEnv.RolloutPercentage)
		assert.Equal(t, 75, *flagEnv.RolloutPercentage)
	})
}

// Helpers

func setupTestProject(t *testing.T, ctx context.Context) (projectID, envID uuid.UUID) {
	t.Helper()

	orgID := uuid.New()
	slug := "org-" + orgID.String()[:8]
	_, err := testDB.Pool.Exec(ctx, `
		INSERT INTO organizations (id, name, slug, created_at, updated_at)
		VALUES ($1, 'Test Org', $2, NOW(), NOW())
	`, orgID, slug)
	require.NoError(t, err)

	projectID = uuid.New()
	projectKey := "proj-" + projectID.String()[:8]
	_, err = testDB.Pool.Exec(ctx, `
		INSERT INTO projects (id, organization_id, name, key, created_at, updated_at)
		VALUES ($1, $2, 'Test Project', $3, NOW(), NOW())
	`, projectID, orgID, projectKey)
	require.NoError(t, err)

	envID = uuid.New()
	envKey := "env-" + envID.String()[:8]
	_, err = testDB.Pool.Exec(ctx, `
		INSERT INTO environments (id, project_id, name, key, sdk_key, created_at)
		VALUES ($1, $2, 'Test Env', $3, $4, NOW())
	`, envID, projectID, envKey, "sdk-"+envKey)
	require.NoError(t, err)

	return projectID, envID
}
