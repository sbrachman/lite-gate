package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/api/handlers"
	"github.com/litegate/lite-gate/internal/api/middleware"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/service"
	"github.com/litegate/lite-gate/testutil/mocks"
	"github.com/stretchr/testify/assert"
)

func TestSDKIntegration(t *testing.T) {
	envRepo := new(mocks.MockEnvironmentRepository)
	flagRepo := new(mocks.MockFlagRepository)
	ruleRepo := new(mocks.MockRuleRepository)
	segmentRepo := new(mocks.MockSegmentRepository)

	evalService := service.NewEvaluationService(flagRepo, ruleRepo, segmentRepo)
	sdkHandler := handlers.NewSDKHandler(evalService)

	r := chi.NewRouter()
	r.Route("/sdk/v1", func(r chi.Router) {
		r.Use(middleware.SDKAuthMiddleware(envRepo))
		r.Get("/definitions", sdkHandler.GetDefinitions)
		r.Post("/flags", sdkHandler.GetAllFlags)
	})

	envID := uuid.New()
	sdkKey := "sdk_test_key"
	clientKey := "pk_test_key"

	t.Run("Server SDK: Get Definitions Success", func(t *testing.T) {
		env := &domain.Environment{
			ID:     envID,
			SDKKey: sdkKey,
		}
		envRepo.GetBySDKKeyFunc = func(ctx context.Context, key string) (*domain.Environment, error) {
			if key == sdkKey {
				return env, nil
			}
			return nil, domain.ErrNotFound
		}

		flagID := uuid.New()
		flags := []domain.FlagWithEnvironment{
			{
				Flag: domain.Flag{
					ID:           flagID,
					Key:          "test-flag",
					DefaultValue: false,
				},
				Environments: map[string]domain.FlagEnvironment{
					envID.String(): {Enabled: true},
				},
			},
		}
		flagRepo.ListByEnvironmentFunc = func(ctx context.Context, id uuid.UUID) ([]domain.FlagWithEnvironment, error) {
			return flags, nil
		}
		ruleRepo.ListByFlagAndEnvFunc = func(ctx context.Context, fID, eID uuid.UUID) ([]domain.Rule, error) {
			return []domain.Rule{}, nil
		}

		req, _ := http.NewRequest("GET", "/sdk/v1/definitions", nil)
		req.Header.Set("X-SDK-Key", sdkKey)

		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		var resp []interface{}
		json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.Len(t, resp, 1)
	})

	t.Run("Client SDK: Get Flags Success", func(t *testing.T) {
		env := &domain.Environment{
			ID:        envID,
			ClientKey: clientKey,
		}
		envRepo.GetByClientKeyFunc = func(ctx context.Context, key string) (*domain.Environment, error) {
			if key == clientKey {
				return env, nil
			}
			return nil, domain.ErrNotFound
		}

		flagID := uuid.New()
		flags := []domain.FlagWithEnvironment{
			{
				Flag: domain.Flag{
					ID:           flagID,
					Key:          "test-flag",
					DefaultValue: true,
				},
				Environments: map[string]domain.FlagEnvironment{
					envID.String(): {Enabled: true},
				},
			},
		}
		flagRepo.ListByEnvironmentFunc = func(ctx context.Context, id uuid.UUID) ([]domain.FlagWithEnvironment, error) {
			return flags, nil
		}
		ruleRepo.ListByFlagAndEnvFunc = func(ctx context.Context, fID, eID uuid.UUID) ([]domain.Rule, error) {
			return []domain.Rule{}, nil
		}

		req, _ := http.NewRequest("POST", "/sdk/v1/flags", bytes.NewBufferString(`{"entities": {"user": {"key": "user-1"}}}`))
		req.Header.Set("X-SDK-Key", clientKey)

		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		var resp map[string]domain.FlagEvaluation
		json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.Equal(t, true, resp["test-flag"].Value)
	})

	t.Run("Auth Failure: Invalid Key", func(t *testing.T) {
		envRepo.GetBySDKKeyFunc = func(ctx context.Context, key string) (*domain.Environment, error) {
			return nil, domain.ErrNotFound
		}
		envRepo.GetByClientKeyFunc = func(ctx context.Context, key string) (*domain.Environment, error) {
			return nil, domain.ErrNotFound
		}

		req, _ := http.NewRequest("GET", "/sdk/v1/definitions", nil)
		req.Header.Set("X-SDK-Key", "invalid")

		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusUnauthorized, rr.Code)
	})

	t.Run("Client SDK: Complex Rule Evaluation", func(t *testing.T) {
		env := &domain.Environment{
			ID:        envID,
			ClientKey: clientKey,
		}
		envRepo.GetByClientKeyFunc = func(ctx context.Context, key string) (*domain.Environment, error) {
			return env, nil
		}

		flagID := uuid.New()
		flags := []domain.FlagWithEnvironment{
			{
				Flag: domain.Flag{
					ID:           flagID,
					Key:          "complex-flag",
					DefaultValue: false,
					Variations: []domain.Variation{
						{ID: uuid.New(), Value: true},
					},
				},
				Environments: map[string]domain.FlagEnvironment{
					envID.String(): {Enabled: true},
				},
			},
		}
		flagRepo.ListByEnvironmentFunc = func(ctx context.Context, id uuid.UUID) ([]domain.FlagWithEnvironment, error) {
			return flags, nil
		}

		// Rule: user.country == "US" AND user.age >= 18
		rules := []domain.Rule{
			{
				ID:          uuid.New(),
				FlagID:      flagID,
				Condition:   `user.country == "US" && user.age >= 18`,
				VariationID: flags[0].Variations[0].ID,
				Priority:    1,
			},
		}
		ruleRepo.ListByFlagAndEnvFunc = func(ctx context.Context, fID, eID uuid.UUID) ([]domain.Rule, error) {
			if fID == flagID {
				return rules, nil
			}
			return []domain.Rule{}, nil
		}

		// Case 1: Match (US, 20)
		bodyMatch := `{"entities": {"user": {"key": "user-1", "attributes": {"country": "US", "age": 20}}}}`
		reqMatch, _ := http.NewRequest("POST", "/sdk/v1/flags", bytes.NewBufferString(bodyMatch))
		reqMatch.Header.Set("X-SDK-Key", clientKey)

		rrMatch := httptest.NewRecorder()
		r.ServeHTTP(rrMatch, reqMatch)

		assert.Equal(t, http.StatusOK, rrMatch.Code)
		var respMatch map[string]domain.FlagEvaluation
		json.Unmarshal(rrMatch.Body.Bytes(), &respMatch)
		assert.Equal(t, true, respMatch["complex-flag"].Value)
		assert.Equal(t, "rule_match", respMatch["complex-flag"].Reason)

		// Case 2: No Match (CA, 20)
		bodyNoMatch := `{"entities": {"user": {"key": "user-2", "attributes": {"country": "CA", "age": 20}}}}`
		reqNoMatch, _ := http.NewRequest("POST", "/sdk/v1/flags", bytes.NewBufferString(bodyNoMatch))
		reqNoMatch.Header.Set("X-SDK-Key", clientKey)

		rrNoMatch := httptest.NewRecorder()
		r.ServeHTTP(rrNoMatch, reqNoMatch)

		assert.Equal(t, http.StatusOK, rrNoMatch.Code)
		var respNoMatch map[string]domain.FlagEvaluation
		json.Unmarshal(rrNoMatch.Body.Bytes(), &respNoMatch)
		assert.Equal(t, false, respNoMatch["complex-flag"].Value)
		assert.Equal(t, "default", respNoMatch["complex-flag"].Reason)
	})
}
