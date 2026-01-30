package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/service"
	"github.com/litegate/lite-gate/testutil/mocks"
	"github.com/stretchr/testify/assert"
)

func TestRuleHandler_Create(t *testing.T) {
	mockRuleRepo := &mocks.MockRuleRepository{}
	mockFlagRepo := &mocks.MockFlagRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	mockWebhookRepo := &mocks.MockWebhookRepository{}
	webhookService := service.NewWebhookService(mockWebhookRepo)
	h := NewRuleHandler(mockRuleRepo, mockFlagRepo, auditService, webhookService)

	flagID := uuid.New()
	envID := uuid.New()

	t.Run("Success", func(t *testing.T) {
		input := domain.CreateRuleInput{
			Name:      "Test Rule",
			Condition: `user.country == "US"`,
		}

		mockRuleRepo.CreateFunc = func(ctx context.Context, in domain.CreateRuleInput) (*domain.Rule, error) {
			assert.Equal(t, flagID, in.FlagID)
			assert.Equal(t, envID, in.EnvironmentID)
			return &domain.Rule{
				ID:            uuid.New(),
				FlagID:        in.FlagID,
				EnvironmentID: in.EnvironmentID,
				Name:          in.Name,
				Condition:     in.Condition,
			}, nil
		}

		body, _ := json.Marshal(input)
		req, _ := http.NewRequest("POST", "/rules", bytes.NewBuffer(body))

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", flagID.String())
		rctx.URLParams.Add("envId", envID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		h.Create(rr, req)

		assert.Equal(t, http.StatusCreated, rr.Code)
		var resp domain.Rule
		json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.Equal(t, input.Condition, resp.Condition)
	})

	t.Run("Invalid condition expression", func(t *testing.T) {
		input := domain.CreateRuleInput{
			Name:      "Bad Rule",
			Condition: `user.country ==`, // Invalid - missing right side
		}

		body, _ := json.Marshal(input)
		req, _ := http.NewRequest("POST", "/rules", bytes.NewBuffer(body))

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", flagID.String())
		rctx.URLParams.Add("envId", envID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		h.Create(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})

	t.Run("Invalid flag ID", func(t *testing.T) {
		input := domain.CreateRuleInput{
			Name:      "Test Rule",
			Condition: "true",
		}

		body, _ := json.Marshal(input)
		req, _ := http.NewRequest("POST", "/rules", bytes.NewBuffer(body))

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", "invalid-uuid")
		rctx.URLParams.Add("envId", envID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		h.Create(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})

	t.Run("Missing condition", func(t *testing.T) {
		input := domain.CreateRuleInput{
			Name:      "Test Rule",
			Condition: "", // Empty condition
		}

		body, _ := json.Marshal(input)
		req, _ := http.NewRequest("POST", "/rules", bytes.NewBuffer(body))

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", flagID.String())
		rctx.URLParams.Add("envId", envID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		h.Create(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})
}

func TestRuleHandler_Get(t *testing.T) {
	mockRuleRepo := &mocks.MockRuleRepository{}
	mockFlagRepo := &mocks.MockFlagRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	mockWebhookRepo := &mocks.MockWebhookRepository{}
	webhookService := service.NewWebhookService(mockWebhookRepo)
	h := NewRuleHandler(mockRuleRepo, mockFlagRepo, auditService, webhookService)

	ruleID := uuid.New()
	flagID := uuid.New()
	envID := uuid.New()

	t.Run("Found", func(t *testing.T) {
		mockRuleRepo.GetByIDFunc = func(ctx context.Context, id uuid.UUID) (*domain.Rule, error) {
			return &domain.Rule{
				ID:            id,
				FlagID:        flagID,
				EnvironmentID: envID,
				Name:          "Test Rule",
				Condition:     "true",
			}, nil
		}

		req, _ := http.NewRequest("GET", "/rules/"+ruleID.String(), nil)

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", ruleID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		h.Get(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		var resp domain.Rule
		json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.Equal(t, ruleID, resp.ID)
	})

	t.Run("Not Found", func(t *testing.T) {
		mockRuleRepo.GetByIDFunc = func(ctx context.Context, id uuid.UUID) (*domain.Rule, error) {
			return nil, domain.ErrNotFound
		}

		req, _ := http.NewRequest("GET", "/rules/"+ruleID.String(), nil)

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", ruleID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		h.Get(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
	})

	t.Run("Invalid ID", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/rules/invalid-uuid", nil)

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", "invalid-uuid")
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		h.Get(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})
}

func TestRuleHandler_Update(t *testing.T) {
	mockRuleRepo := &mocks.MockRuleRepository{}
	mockFlagRepo := &mocks.MockFlagRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	mockWebhookRepo := &mocks.MockWebhookRepository{}
	webhookService := service.NewWebhookService(mockWebhookRepo)
	h := NewRuleHandler(mockRuleRepo, mockFlagRepo, auditService, webhookService)

	ruleID := uuid.New()

	t.Run("Success", func(t *testing.T) {
		newCondition := `user.country == "UK"`
		input := domain.UpdateRuleInput{
			Condition: &newCondition,
		}

		mockRuleRepo.GetByIDFunc = func(ctx context.Context, id uuid.UUID) (*domain.Rule, error) {
			return &domain.Rule{ID: id, FlagID: uuid.New()}, nil
		}

		mockRuleRepo.UpdateFunc = func(ctx context.Context, id uuid.UUID, in domain.UpdateRuleInput) (*domain.Rule, error) {
			assert.Equal(t, ruleID, id)
			return &domain.Rule{
				ID:        id,
				Condition: *in.Condition,
			}, nil
		}

		body, _ := json.Marshal(input)
		req, _ := http.NewRequest("PUT", "/rules/"+ruleID.String(), bytes.NewBuffer(body))

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", ruleID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		h.Update(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	})

	t.Run("Invalid condition expression", func(t *testing.T) {
		invalidCondition := `user.country == AND` // Invalid
		input := domain.UpdateRuleInput{
			Condition: &invalidCondition,
		}

		body, _ := json.Marshal(input)
		req, _ := http.NewRequest("PUT", "/rules/"+ruleID.String(), bytes.NewBuffer(body))

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", ruleID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		h.Update(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})

	t.Run("Not Found", func(t *testing.T) {
		newCondition := "true"
		input := domain.UpdateRuleInput{
			Condition: &newCondition,
		}

		mockRuleRepo.UpdateFunc = func(ctx context.Context, id uuid.UUID, in domain.UpdateRuleInput) (*domain.Rule, error) {
			return nil, domain.ErrNotFound
		}

		body, _ := json.Marshal(input)
		req, _ := http.NewRequest("PUT", "/rules/"+ruleID.String(), bytes.NewBuffer(body))

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", ruleID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		h.Update(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
	})
}

func TestRuleHandler_Delete(t *testing.T) {
	mockRuleRepo := &mocks.MockRuleRepository{}
	mockFlagRepo := &mocks.MockFlagRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	mockWebhookRepo := &mocks.MockWebhookRepository{}
	webhookService := service.NewWebhookService(mockWebhookRepo)
	h := NewRuleHandler(mockRuleRepo, mockFlagRepo, auditService, webhookService)

	ruleID := uuid.New()

	t.Run("Success", func(t *testing.T) {
		mockRuleRepo.GetByIDFunc = func(ctx context.Context, id uuid.UUID) (*domain.Rule, error) {
			return &domain.Rule{ID: id, FlagID: uuid.New()}, nil
		}
		mockRuleRepo.DeleteFunc = func(ctx context.Context, id uuid.UUID) error {
			assert.Equal(t, ruleID, id)
			return nil
		}

		req, _ := http.NewRequest("DELETE", "/rules/"+ruleID.String(), nil)

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", ruleID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		h.Delete(rr, req)

		assert.Equal(t, http.StatusNoContent, rr.Code)
	})

	t.Run("Not Found", func(t *testing.T) {
		mockRuleRepo.DeleteFunc = func(ctx context.Context, id uuid.UUID) error {
			return domain.ErrNotFound
		}

		req, _ := http.NewRequest("DELETE", "/rules/"+ruleID.String(), nil)

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", ruleID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		h.Delete(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
	})
}

func TestRuleHandler_ListByFlagAndEnv(t *testing.T) {
	mockRuleRepo := &mocks.MockRuleRepository{}
	mockFlagRepo := &mocks.MockFlagRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	mockWebhookRepo := &mocks.MockWebhookRepository{}
	webhookService := service.NewWebhookService(mockWebhookRepo)
	h := NewRuleHandler(mockRuleRepo, mockFlagRepo, auditService, webhookService)

	flagID := uuid.New()
	envID := uuid.New()

	t.Run("Success", func(t *testing.T) {
		rules := []domain.Rule{
			{ID: uuid.New(), Name: "Rule 1", Condition: "true"},
			{ID: uuid.New(), Name: "Rule 2", Condition: `user.country == "US"`},
		}

		mockRuleRepo.ListByFlagAndEnvFunc = func(ctx context.Context, fID, eID uuid.UUID) ([]domain.Rule, error) {
			assert.Equal(t, flagID, fID)
			assert.Equal(t, envID, eID)
			return rules, nil
		}

		req, _ := http.NewRequest("GET", "/rules", nil)

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", flagID.String())
		rctx.URLParams.Add("envId", envID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		h.ListByFlagAndEnv(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		var resp []domain.Rule
		json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.Len(t, resp, 2)
	})

	t.Run("Empty list", func(t *testing.T) {
		mockRuleRepo.ListByFlagAndEnvFunc = func(ctx context.Context, fID, eID uuid.UUID) ([]domain.Rule, error) {
			return []domain.Rule{}, nil
		}

		req, _ := http.NewRequest("GET", "/rules", nil)

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", flagID.String())
		rctx.URLParams.Add("envId", envID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		h.ListByFlagAndEnv(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	})
}

func TestRuleHandler_Reorder(t *testing.T) {
	mockRuleRepo := &mocks.MockRuleRepository{}
	mockFlagRepo := &mocks.MockFlagRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	mockWebhookRepo := &mocks.MockWebhookRepository{}
	webhookService := service.NewWebhookService(mockWebhookRepo)
	h := NewRuleHandler(mockRuleRepo, mockFlagRepo, auditService, webhookService)

	flagID := uuid.New()
	envID := uuid.New()
	rule1ID := uuid.New()
	rule2ID := uuid.New()

	t.Run("Success", func(t *testing.T) {
		input := domain.ReorderRulesInput{
			RuleIDs: []uuid.UUID{rule2ID, rule1ID}, // Swapped order
		}

		mockRuleRepo.ReorderFunc = func(ctx context.Context, fID, eID uuid.UUID, ruleIDs []uuid.UUID) error {
			assert.Equal(t, flagID, fID)
			assert.Equal(t, envID, eID)
			assert.Equal(t, []uuid.UUID{rule2ID, rule1ID}, ruleIDs)
			return nil
		}

		body, _ := json.Marshal(input)
		req, _ := http.NewRequest("POST", "/rules/reorder", bytes.NewBuffer(body))

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", flagID.String())
		rctx.URLParams.Add("envId", envID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		h.Reorder(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	})
}

func TestRuleHandler_ValidateCondition(t *testing.T) {
	mockRuleRepo := &mocks.MockRuleRepository{}
	mockFlagRepo := &mocks.MockFlagRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	mockWebhookRepo := &mocks.MockWebhookRepository{}
	webhookService := service.NewWebhookService(mockWebhookRepo)
	h := NewRuleHandler(mockRuleRepo, mockFlagRepo, auditService, webhookService)

	t.Run("Valid condition", func(t *testing.T) {
		input := struct {
			Condition string `json:"condition"`
		}{
			Condition: `user.country == "US" AND user.premium == true`,
		}

		body, _ := json.Marshal(input)
		req, _ := http.NewRequest("POST", "/rules/validate", bytes.NewBuffer(body))

		rr := httptest.NewRecorder()
		h.ValidateCondition(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)

		var resp map[string]interface{}
		json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.True(t, resp["valid"].(bool))
		assert.Contains(t, resp, "parsed")
	})

	t.Run("Invalid condition", func(t *testing.T) {
		input := struct {
			Condition string `json:"condition"`
		}{
			Condition: `user.country ==`, // Missing right side
		}

		body, _ := json.Marshal(input)
		req, _ := http.NewRequest("POST", "/rules/validate", bytes.NewBuffer(body))

		rr := httptest.NewRecorder()
		h.ValidateCondition(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)

		var resp map[string]interface{}
		json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.False(t, resp["valid"].(bool))
		assert.Contains(t, resp, "error")
	})

	t.Run("Complex valid condition", func(t *testing.T) {
		input := struct {
			Condition string `json:"condition"`
		}{
			// Simplified complex condition that the parser supports
			Condition: `user.country == "US" AND user.age >= 18 OR user.role == "admin"`,
		}

		body, _ := json.Marshal(input)
		req, _ := http.NewRequest("POST", "/rules/validate", bytes.NewBuffer(body))

		rr := httptest.NewRecorder()
		h.ValidateCondition(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)

		var resp map[string]interface{}
		json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.True(t, resp["valid"].(bool))
	})

	t.Run("Empty IN operator condition", func(t *testing.T) {
		input := struct {
			Condition string `json:"condition"`
		}{
			Condition: `user.country IN []`,
		}

		body, _ := json.Marshal(input)
		req, _ := http.NewRequest("POST", "/rules/validate", bytes.NewBuffer(body))

		rr := httptest.NewRecorder()
		h.ValidateCondition(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)

		var resp map[string]interface{}
		json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.True(t, resp["valid"].(bool))
	})

	t.Run("String operators", func(t *testing.T) {
		conditions := []string{
			`user.email CONTAINS "@gmail.com"`,
			`user.name STARTSWITH "John"`,
			`user.domain ENDSWITH ".com"`,
		}

		for _, cond := range conditions {
			input := struct {
				Condition string `json:"condition"`
			}{
				Condition: cond,
			}

			body, _ := json.Marshal(input)
			req, _ := http.NewRequest("POST", "/rules/validate", bytes.NewBuffer(body))

			rr := httptest.NewRecorder()
			h.ValidateCondition(rr, req)

			assert.Equal(t, http.StatusOK, rr.Code)

			var resp map[string]interface{}
			json.Unmarshal(rr.Body.Bytes(), &resp)
			assert.True(t, resp["valid"].(bool), "Condition should be valid: %s", cond)
		}
	})
}
