package service

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/evaluation"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Mock repositories (simplified)
type mockFlagRepo struct {
	mock.Mock
}

func (m *mockFlagRepo) Create(ctx context.Context, input domain.CreateFlagInput) (*domain.Flag, error) {
	return nil, nil
}
func (m *mockFlagRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Flag, error) {
	return nil, nil
}
func (m *mockFlagRepo) GetByKey(ctx context.Context, projectID uuid.UUID, key string) (*domain.Flag, error) {
	return nil, nil
}
func (m *mockFlagRepo) ListByProject(ctx context.Context, projectID uuid.UUID) ([]domain.Flag, error) {
	return nil, nil
}
func (m *mockFlagRepo) ListByProjectPaginated(ctx context.Context, projectID uuid.UUID, pagination domain.PaginationInput) (domain.PaginatedResult[domain.Flag], error) {
	return domain.PaginatedResult[domain.Flag]{}, nil
}
func (m *mockFlagRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpdateFlagInput) (*domain.Flag, error) {
	return nil, nil
}
func (m *mockFlagRepo) Delete(ctx context.Context, id uuid.UUID) error { return nil }
func (m *mockFlagRepo) GetFlagEnvironment(ctx context.Context, flagID, envID uuid.UUID) (*domain.FlagEnvironment, error) {
	return nil, nil
}
func (m *mockFlagRepo) SetFlagEnabled(ctx context.Context, flagID, envID uuid.UUID, enabled bool) error {
	return nil
}
func (m *mockFlagRepo) SetRolloutPercentage(ctx context.Context, flagID, envID uuid.UUID, percentage *int) error {
	return nil
}
func (m *mockFlagRepo) GetVariations(ctx context.Context, flagID uuid.UUID) ([]domain.Variation, error) {
	return nil, nil
}
func (m *mockFlagRepo) ListByEnvironment(ctx context.Context, envID uuid.UUID) ([]domain.FlagWithEnvironment, error) {
	args := m.Called(ctx, envID)
	return args.Get(0).([]domain.FlagWithEnvironment), args.Error(1)
}

type mockRuleRepo struct {
	mock.Mock
}

func (m *mockRuleRepo) Create(ctx context.Context, input domain.CreateRuleInput) (*domain.Rule, error) {
	return nil, nil
}
func (m *mockRuleRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Rule, error) {
	return nil, nil
}
func (m *mockRuleRepo) ListByFlagAndEnv(ctx context.Context, flagID, envID uuid.UUID) ([]domain.Rule, error) {
	args := m.Called(ctx, flagID, envID)
	return args.Get(0).([]domain.Rule), args.Error(1)
}
func (m *mockRuleRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpdateRuleInput) (*domain.Rule, error) {
	return nil, nil
}
func (m *mockRuleRepo) Reorder(ctx context.Context, flagID, envID uuid.UUID, ruleIDs []uuid.UUID) error {
	return nil
}
func (m *mockRuleRepo) Delete(ctx context.Context, id uuid.UUID) error { return nil }

type mockSegmentRepo struct {
	mock.Mock
}

func (m *mockSegmentRepo) Create(ctx context.Context, input domain.CreateSegmentInput) (*domain.Segment, error) {
	return nil, nil
}
func (m *mockSegmentRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Segment, error) {
	return nil, nil
}
func (m *mockSegmentRepo) GetByKey(ctx context.Context, projectID uuid.UUID, key string) (*domain.Segment, error) {
	return nil, nil
}
func (m *mockSegmentRepo) ListByProject(ctx context.Context, projectID uuid.UUID) ([]domain.Segment, error) {
	return nil, nil
}
func (m *mockSegmentRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpdateSegmentInput) (*domain.Segment, error) {
	return nil, nil
}
func (m *mockSegmentRepo) Delete(ctx context.Context, id uuid.UUID) error { return nil }
func (m *mockSegmentRepo) GetByIDs(ctx context.Context, ids []uuid.UUID) ([]domain.Segment, error) {
	args := m.Called(ctx, ids)
	return args.Get(0).([]domain.Segment), args.Error(1)
}

func TestDeterministicHashing(t *testing.T) {

	// Since deterministicHashing is now internal to Evaluator, we should integration test via Evaluator
	// Or create Evaluator directly to test it.

	// Access via internal field, but field is private.
	// But we can test it via a helper or direct instantiation of Evaluator if exported?
	// Evaluator methods are exported!

	evaluator := evaluation.NewEvaluator(nil) // Engine not needed for hashing

	val1 := evaluator.DeterministicHashing("flag1", "user1")
	val2 := evaluator.DeterministicHashing("flag1", "user1")
	assert.Equal(t, val1, val2, "Hashing should be deterministic for same input")

	val3 := evaluator.DeterministicHashing("flag1", "user2")
	assert.NotEqual(t, val1, val3, "Hashing should be different for different user")

	val4 := evaluator.DeterministicHashing("flag2", "user1")
	assert.NotEqual(t, val1, val4, "Hashing should be different for different flag")
}

func TestEvaluateFlagInternal(t *testing.T) {
	flagRepo := &mockFlagRepo{}
	ruleRepo := &mockRuleRepo{}
	segmentRepo := &mockSegmentRepo{}
	service := NewEvaluationService(flagRepo, ruleRepo, segmentRepo)

	envID := uuid.New()
	flagID := uuid.New()

	variationAID := uuid.New()
	variationBID := uuid.New()

	variationA := domain.Variation{ID: variationAID, Value: true}
	variationB := domain.Variation{ID: variationBID, Value: false}

	flag := &domain.FlagWithEnvironment{
		Flag: domain.Flag{
			ID:               flagID,
			Key:              "test-flag",
			HashingAttribute: "key",
			Variations:       []domain.Variation{variationA, variationB},
			DefaultValue:     false,
		},
		Environments: map[string]domain.FlagEnvironment{
			envID.String(): {
				Enabled: true,
			},
		},
	}

	// Helper to create simple user context
	createUserCtx := func(key string, attrs map[string]interface{}) *evaluation.EvaluationContext {
		if attrs == nil {
			attrs = make(map[string]interface{})
		}
		return &evaluation.EvaluationContext{
			Entities: map[string]evaluation.EntityContext{
				"user": {Key: key, Attributes: attrs},
			},
		}
	}

	// s is used later? No, it's recreated in TestEvaluateFlagInternal.
	// Ah, TestDeterministicHashing creates 's' but doesn't use it.

	t.Run("Rule Match", func(t *testing.T) {
		rules := []domain.Rule{
			{
				ID:          uuid.New(),
				Condition:   "user.country == 'US'",
				VariationID: variationAID,
			},
		}

		ruleRepo.On("ListByFlagAndEnv", mock.Anything, flagID, envID).Return(rules, nil).Once()

		evalCtx := createUserCtx("user-1", map[string]interface{}{"country": "US"})

		result, err := service.evaluateFlagInternal(context.Background(), flag, envID, evalCtx)
		assert.NoError(t, err)
		assert.Equal(t, true, result.Value)
		assert.Equal(t, "rule_match", result.Reason)
		ruleRepo.AssertExpectations(t)
	})

	t.Run("Rollout Match", func(t *testing.T) {
		percent := 100
		rules := []domain.Rule{
			{
				ID:             uuid.New(),
				Condition:      "true",
				VariationID:    variationAID,
				RolloutPercent: &percent,
			},
		}

		ruleRepo.On("ListByFlagAndEnv", mock.Anything, flagID, envID).Return(rules, nil).Once()

		evalCtx := createUserCtx("user-1", nil)

		result, err := service.evaluateFlagInternal(context.Background(), flag, envID, evalCtx)
		assert.NoError(t, err)
		assert.Equal(t, true, result.Value)
		ruleRepo.AssertExpectations(t)
	})

	t.Run("Rollout No Match", func(t *testing.T) {
		percent := 0
		rules := []domain.Rule{
			{
				ID:             uuid.New(),
				Condition:      "true",
				VariationID:    variationAID,
				RolloutPercent: &percent,
			},
		}

		ruleRepo.On("ListByFlagAndEnv", mock.Anything, flagID, envID).Return(rules, nil).Once()

		evalCtx := createUserCtx("user-1", nil)

		result, err := service.evaluateFlagInternal(context.Background(), flag, envID, evalCtx)
		assert.NoError(t, err)
		assert.Equal(t, false, result.Value) // Default value
		assert.Equal(t, "default", result.Reason)
		ruleRepo.AssertExpectations(t)
	})

	t.Run("Segment Targeting", func(t *testing.T) {
		segmentID := uuid.New()
		rules := []domain.Rule{
			{
				ID:          uuid.New(),
				Condition:   "true",
				VariationID: variationAID,
				SegmentIDs:  []uuid.UUID{segmentID},
			},
		}

		segments := []domain.Segment{
			{
				ID: segmentID,
				Rules: []domain.SegmentRule{
					{Condition: "user.is_beta == true"},
				},
			},
		}

		ruleRepo.On("ListByFlagAndEnv", mock.Anything, flagID, envID).Return(rules, nil).Once()
		segmentRepo.On("GetByIDs", mock.Anything, []uuid.UUID{segmentID}).Return(segments, nil).Once()

		evalCtx := createUserCtx("user-1", map[string]interface{}{"is_beta": true})

		result, err := service.evaluateFlagInternal(context.Background(), flag, envID, evalCtx)
		assert.NoError(t, err)
		assert.Equal(t, true, result.Value)
		ruleRepo.AssertExpectations(t)
		segmentRepo.AssertExpectations(t)
	})

	t.Run("Custom Hashing Attribute", func(t *testing.T) {
		flagWithCustomHash := *flag
		flagWithCustomHash.HashingAttribute = "user.email"

		percent := 100
		rules := []domain.Rule{
			{
				ID:             uuid.New(),
				Condition:      "true",
				VariationID:    variationAID,
				RolloutPercent: &percent,
			},
		}

		ruleRepo.On("ListByFlagAndEnv", mock.Anything, flagID, envID).Return(rules, nil).Once()

		evalCtx := createUserCtx("user-1", map[string]interface{}{"email": "test@example.com"})

		result, err := service.evaluateFlagInternal(context.Background(), &flagWithCustomHash, envID, evalCtx)
		assert.NoError(t, err)
		assert.Equal(t, true, result.Value)
		ruleRepo.AssertExpectations(t)
	})

	t.Run("Multiple Rules Priority", func(t *testing.T) {
		rules := []domain.Rule{
			{
				ID:          uuid.New(),
				Condition:   "user.is_vip == true",
				VariationID: variationAID,
				Priority:    1,
			},
			{
				ID:          uuid.New(),
				Condition:   "true",
				VariationID: variationBID,
				Priority:    2,
			},
		}

		ruleRepo.On("ListByFlagAndEnv", mock.Anything, flagID, envID).Return(rules, nil).Once()

		evalCtx := createUserCtx("user-1", map[string]interface{}{"is_vip": true})

		result, err := service.evaluateFlagInternal(context.Background(), flag, envID, evalCtx)
		assert.NoError(t, err)
		assert.Equal(t, true, result.Value)
		assert.Equal(t, "rule_match", result.Reason)
		ruleRepo.AssertExpectations(t)
	})

	t.Run("Flag Disabled", func(t *testing.T) {
		flagDisabled := *flag
		flagDisabled.Environments = map[string]domain.FlagEnvironment{
			envID.String(): {
				Enabled: false,
			},
		}

		evalCtx := createUserCtx("user-1", nil)

		result, err := service.evaluateFlagInternal(context.Background(), &flagDisabled, envID, evalCtx)
		assert.NoError(t, err)
		assert.Equal(t, false, result.Value)
		assert.Equal(t, "disabled", result.Reason)
	})

	t.Run("Flag-Level Rollout Excluded", func(t *testing.T) {
		// Test flag-level rollout percentage (0% means no one gets it)
		rolloutPercent := 0
		flagWithRollout := *flag
		flagWithRollout.Environments = map[string]domain.FlagEnvironment{
			envID.String(): {
				Enabled:           true,
				RolloutPercentage: &rolloutPercent,
			},
		}

		evalCtx := createUserCtx("user-1", nil)

		result, err := service.evaluateFlagInternal(context.Background(), &flagWithRollout, envID, evalCtx)
		assert.NoError(t, err)
		assert.Equal(t, false, result.Value) // Default value since excluded by rollout
		assert.Equal(t, "rollout_excluded", result.Reason)
	})

	t.Run("Flag-Level Rollout Included", func(t *testing.T) {
		// Test flag-level rollout percentage (100% means everyone gets it)
		rolloutPercent := 100
		flagWithRollout := *flag
		flagWithRollout.Environments = map[string]domain.FlagEnvironment{
			envID.String(): {
				Enabled:           true,
				RolloutPercentage: &rolloutPercent,
			},
		}

		rules := []domain.Rule{
			{
				ID:          uuid.New(),
				Condition:   "true",
				VariationID: variationAID,
			},
		}

		ruleRepo.On("ListByFlagAndEnv", mock.Anything, flagID, envID).Return(rules, nil).Once()

		evalCtx := createUserCtx("user-1", nil)

		result, err := service.evaluateFlagInternal(context.Background(), &flagWithRollout, envID, evalCtx)
		assert.NoError(t, err)
		assert.Equal(t, true, result.Value)
		assert.Equal(t, "rule_match", result.Reason)
		ruleRepo.AssertExpectations(t)
	})

	t.Run("ServeValue Returns Inline Value Instead Of Variation", func(t *testing.T) {
		// This test verifies that when a rule has ServeValue set,
		// it returns that value directly instead of looking up the variation
		ruleID := uuid.New()
		rules := []domain.Rule{
			{
				ID:         ruleID,
				Condition:  "user.country == 'US'",
				ServeValue: float64(42), // Inline numeric value
				// Note: VariationID is not set
			},
		}

		ruleRepo.On("ListByFlagAndEnv", mock.Anything, flagID, envID).Return(rules, nil).Once()

		evalCtx := createUserCtx("user-1", map[string]interface{}{"country": "US"})

		result, err := service.evaluateFlagInternal(context.Background(), flag, envID, evalCtx)
		assert.NoError(t, err)
		assert.Equal(t, float64(42), result.Value, "Should return the inline ServeValue")
		assert.Equal(t, "rule_match", result.Reason)
		assert.Equal(t, &ruleID, result.RuleID, "RuleID should be set")
		ruleRepo.AssertExpectations(t)
	})

	t.Run("ServeValue With String Value", func(t *testing.T) {
		ruleID := uuid.New()
		rules := []domain.Rule{
			{
				ID:         ruleID,
				Condition:  "true",
				ServeValue: "premium-banner", // Inline string value
			},
		}

		ruleRepo.On("ListByFlagAndEnv", mock.Anything, flagID, envID).Return(rules, nil).Once()

		evalCtx := createUserCtx("user-1", nil)

		result, err := service.evaluateFlagInternal(context.Background(), flag, envID, evalCtx)
		assert.NoError(t, err)
		assert.Equal(t, "premium-banner", result.Value, "Should return the inline string ServeValue")
		assert.Equal(t, "rule_match", result.Reason)
		ruleRepo.AssertExpectations(t)
	})

	t.Run("ServeValue With Boolean Value", func(t *testing.T) {
		ruleID := uuid.New()
		rules := []domain.Rule{
			{
				ID:         ruleID,
				Condition:  "user.is_beta == true",
				ServeValue: true, // Inline boolean value
			},
		}

		ruleRepo.On("ListByFlagAndEnv", mock.Anything, flagID, envID).Return(rules, nil).Once()

		evalCtx := createUserCtx("user-1", map[string]interface{}{"is_beta": true})

		result, err := service.evaluateFlagInternal(context.Background(), flag, envID, evalCtx)
		assert.NoError(t, err)
		assert.Equal(t, true, result.Value, "Should return the inline boolean ServeValue")
		assert.Equal(t, "rule_match", result.Reason)
		ruleRepo.AssertExpectations(t)
	})

	t.Run("ServeValue With JSON Object Value", func(t *testing.T) {
		ruleID := uuid.New()
		jsonValue := map[string]interface{}{
			"theme":  "dark",
			"layout": "compact",
		}
		rules := []domain.Rule{
			{
				ID:         ruleID,
				Condition:  "true",
				ServeValue: jsonValue, // Inline JSON object
			},
		}

		ruleRepo.On("ListByFlagAndEnv", mock.Anything, flagID, envID).Return(rules, nil).Once()

		evalCtx := createUserCtx("user-1", nil)

		result, err := service.evaluateFlagInternal(context.Background(), flag, envID, evalCtx)
		assert.NoError(t, err)
		assert.Equal(t, jsonValue, result.Value, "Should return the inline JSON ServeValue")
		assert.Equal(t, "rule_match", result.Reason)
		ruleRepo.AssertExpectations(t)
	})

	t.Run("RuleName Populated On Match", func(t *testing.T) {
		// This test verifies that when a rule matches, the RuleName is populated
		ruleID := uuid.New()
		rules := []domain.Rule{
			{
				ID:          ruleID,
				Name:        "Premium US Users",
				Condition:   "user.country == 'US'",
				VariationID: variationAID,
			},
		}

		ruleRepo.On("ListByFlagAndEnv", mock.Anything, flagID, envID).Return(rules, nil).Once()

		evalCtx := createUserCtx("user-1", map[string]interface{}{"country": "US"})

		result, err := service.evaluateFlagInternal(context.Background(), flag, envID, evalCtx)
		assert.NoError(t, err)
		assert.Equal(t, "rule_match", result.Reason)
		assert.Equal(t, &ruleID, result.RuleID, "RuleID should be set")
		assert.NotNil(t, result.RuleName, "RuleName should be set when rule has a name")
		assert.Equal(t, "Premium US Users", *result.RuleName, "RuleName should match the rule's name")
		ruleRepo.AssertExpectations(t)
	})

	t.Run("RuleName Not Set When Rule Has No Name", func(t *testing.T) {
		// This test verifies that RuleName is nil when the rule has no name
		ruleID := uuid.New()
		rules := []domain.Rule{
			{
				ID:          ruleID,
				Name:        "", // Empty name
				Condition:   "true",
				VariationID: variationAID,
			},
		}

		ruleRepo.On("ListByFlagAndEnv", mock.Anything, flagID, envID).Return(rules, nil).Once()

		evalCtx := createUserCtx("user-1", nil)

		result, err := service.evaluateFlagInternal(context.Background(), flag, envID, evalCtx)
		assert.NoError(t, err)
		assert.Equal(t, "rule_match", result.Reason)
		assert.Equal(t, &ruleID, result.RuleID, "RuleID should be set")
		assert.Nil(t, result.RuleName, "RuleName should be nil when rule has no name")
		ruleRepo.AssertExpectations(t)
	})

	t.Run("ServeValue Preferred Over VariationID", func(t *testing.T) {
		// When both ServeValue and VariationID are set, ServeValue should take precedence
		ruleID := uuid.New()
		rules := []domain.Rule{
			{
				ID:          ruleID,
				Condition:   "true",
				ServeValue:  "inline-value",
				VariationID: variationAID, // This would return 'true' if used
			},
		}

		ruleRepo.On("ListByFlagAndEnv", mock.Anything, flagID, envID).Return(rules, nil).Once()

		evalCtx := createUserCtx("user-1", nil)

		result, err := service.evaluateFlagInternal(context.Background(), flag, envID, evalCtx)
		assert.NoError(t, err)
		assert.Equal(t, "inline-value", result.Value, "ServeValue should take precedence over VariationID")
		assert.Equal(t, "rule_match", result.Reason)
		// VariationID/Name should not be set when using ServeValue
		assert.Nil(t, result.VariationID, "VariationID should not be set when using ServeValue")
		ruleRepo.AssertExpectations(t)
	})
}
