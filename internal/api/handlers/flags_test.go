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

func TestFlagHandler_Create(t *testing.T) {
	mockFlagRepo := &mocks.MockFlagRepository{}
	mockRuleRepo := &mocks.MockRuleRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	mockEvalService := &mocks.MockEvaluationService{}
	mockEnvRepo := &mocks.MockEnvironmentRepository{}
	mockWebhookRepo := &mocks.MockWebhookRepository{}
	webhookService := service.NewWebhookService(mockWebhookRepo)
	h := NewFlagHandler(mockFlagRepo, mockRuleRepo, mockEnvRepo, auditService, mockEvalService, webhookService)

	projectID := uuid.New()

	t.Run("Success", func(t *testing.T) {
		input := domain.CreateFlagInput{
			Key:  "new-flag",
			Name: "New Flag",
			Type: domain.FlagTypeBoolean,
		}

		mockFlagRepo.CreateFunc = func(ctx context.Context, in domain.CreateFlagInput) (*domain.Flag, error) {
			assert.Equal(t, projectID, in.ProjectID)
			return &domain.Flag{
				ID:        uuid.New(),
				ProjectID: in.ProjectID,
				Key:       in.Key,
				Name:      in.Name,
				Type:      in.Type,
			}, nil
		}

		body, _ := json.Marshal(input)
		req, _ := http.NewRequest("POST", "/flags", bytes.NewBuffer(body))

		// Setup chi context for URL param
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("projectId", projectID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		h.Create(rr, req)

		assert.Equal(t, http.StatusCreated, rr.Code)
		var resp domain.Flag
		json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.Equal(t, input.Key, resp.Key)
	})

	t.Run("Invalid Input", func(t *testing.T) {
		input := domain.CreateFlagInput{
			Key:  "invalid flag key", // spaces invalid
			Name: "Flag",
			Type: domain.FlagTypeBoolean,
		}

		body, _ := json.Marshal(input)
		req, _ := http.NewRequest("POST", "/flags", bytes.NewBuffer(body))

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("projectId", projectID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		h.Create(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})
}

func TestFlagHandler_Get(t *testing.T) {
	mockFlagRepo := &mocks.MockFlagRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	mockEvalService := &mocks.MockEvaluationService{}
	mockWebhookRepo := &mocks.MockWebhookRepository{}
	webhookService := service.NewWebhookService(mockWebhookRepo)
	h := NewFlagHandler(mockFlagRepo, nil, &mocks.MockEnvironmentRepository{}, auditService, mockEvalService, webhookService)

	flagID := uuid.New()

	t.Run("Found", func(t *testing.T) {
		mockFlagRepo.GetByIDFunc = func(ctx context.Context, id uuid.UUID) (*domain.Flag, error) {
			return &domain.Flag{ID: id, Key: "found-flag"}, nil
		}

		req, _ := http.NewRequest("GET", "/flags/"+flagID.String(), nil)

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", flagID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		h.Get(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		var resp domain.Flag
		json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.Equal(t, "found-flag", resp.Key)
	})

	t.Run("Not Found", func(t *testing.T) {
		mockFlagRepo.GetByIDFunc = func(ctx context.Context, id uuid.UUID) (*domain.Flag, error) {
			return nil, domain.ErrNotFound
		}

		req, _ := http.NewRequest("GET", "/flags/"+flagID.String(), nil)

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", flagID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		h.Get(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
	})
}
