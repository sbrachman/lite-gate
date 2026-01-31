package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/service"
	"github.com/litegate/lite-gate/testutil/mocks"
	"github.com/stretchr/testify/assert"
)

func TestSegmentHandler_ListByProject(t *testing.T) {
	projectID := uuid.New()
	segments := []domain.Segment{
		{
			ID:        uuid.New(),
			ProjectID: projectID,
			Name:      "Beta Users",
			Key:       "beta-users",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        uuid.New(),
			ProjectID: projectID,
			Name:      "VIP Customers",
			Key:       "vip-customers",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	repo := &mocks.MockSegmentRepository{
		ListByProjectFunc: func(ctx context.Context, pID uuid.UUID) ([]domain.Segment, error) {
			assert.Equal(t, projectID, pID)
			return segments, nil
		},
	}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	mockEvalService := &mocks.MockEvaluationService{}
	mockWebhookRepo := &mocks.MockWebhookRepository{}
	webhookService := service.NewWebhookService(mockWebhookRepo)
	handler := NewSegmentHandler(repo, auditService, mockEvalService, webhookService)

	req := httptest.NewRequest("GET", "/projects/"+projectID.String()+"/segments", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("projectId", projectID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.ListByProject(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result []domain.Segment
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Len(t, result, 2)
}

func TestSegmentHandler_ListByProject_InvalidProjectID(t *testing.T) {
	repo := &mocks.MockSegmentRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	mockEvalService := &mocks.MockEvaluationService{}
	mockWebhookRepo := &mocks.MockWebhookRepository{}
	webhookService := service.NewWebhookService(mockWebhookRepo)
	handler := NewSegmentHandler(repo, auditService, mockEvalService, webhookService)

	req := httptest.NewRequest("GET", "/projects/invalid-uuid/segments", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("projectId", "invalid-uuid")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.ListByProject(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSegmentHandler_Create(t *testing.T) {
	projectID := uuid.New()
	segmentID := uuid.New()

	repo := &mocks.MockSegmentRepository{
		CreateFunc: func(ctx context.Context, input domain.CreateSegmentInput) (*domain.Segment, error) {
			return &domain.Segment{
				ID:        segmentID,
				ProjectID: input.ProjectID,
				Name:      input.Name,
				Key:       input.Key,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil
		},
	}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	mockEvalService := &mocks.MockEvaluationService{}
	mockWebhookRepo := &mocks.MockWebhookRepository{}
	webhookService := service.NewWebhookService(mockWebhookRepo)
	handler := NewSegmentHandler(repo, auditService, mockEvalService, webhookService)

	body := domain.CreateSegmentInput{
		Name:  "Beta Users",
		Key:   "beta-users",
		Rules: []domain.SegmentRuleInput{},
	}
	bodyJSON, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/projects/"+projectID.String()+"/segments", bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("projectId", projectID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.Create(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var result domain.Segment
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, segmentID, result.ID)
	assert.Equal(t, "Beta Users", result.Name)
}

func TestSegmentHandler_Create_InvalidJSON(t *testing.T) {
	repo := &mocks.MockSegmentRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	mockEvalService := &mocks.MockEvaluationService{}
	mockWebhookRepo := &mocks.MockWebhookRepository{}
	webhookService := service.NewWebhookService(mockWebhookRepo)
	handler := NewSegmentHandler(repo, auditService, mockEvalService, webhookService)

	req := httptest.NewRequest("POST", "/projects/"+uuid.New().String()+"/segments", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("projectId", uuid.New().String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.Create(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSegmentHandler_Create_WithValidCondition(t *testing.T) {
	projectID := uuid.New()
	segmentID := uuid.New()

	repo := &mocks.MockSegmentRepository{
		CreateFunc: func(ctx context.Context, input domain.CreateSegmentInput) (*domain.Segment, error) {
			return &domain.Segment{
				ID:        segmentID,
				ProjectID: input.ProjectID,
				Name:      input.Name,
				Key:       input.Key,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil
		},
	}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	mockEvalService := &mocks.MockEvaluationService{}
	mockWebhookRepo := &mocks.MockWebhookRepository{}
	webhookService := service.NewWebhookService(mockWebhookRepo)
	handler := NewSegmentHandler(repo, auditService, mockEvalService, webhookService)

	body := domain.CreateSegmentInput{
		Name: "Beta Users",
		Key:  "beta-users",
		Rules: []domain.SegmentRuleInput{
			{Condition: "user.plan == \"premium\""},
		},
	}
	bodyJSON, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/projects/"+projectID.String()+"/segments", bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("projectId", projectID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.Create(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestSegmentHandler_Create_InvalidCondition(t *testing.T) {
	projectID := uuid.New()

	repo := &mocks.MockSegmentRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	mockEvalService := &mocks.MockEvaluationService{}
	mockWebhookRepo := &mocks.MockWebhookRepository{}
	webhookService := service.NewWebhookService(mockWebhookRepo)
	handler := NewSegmentHandler(repo, auditService, mockEvalService, webhookService)

	body := domain.CreateSegmentInput{
		Name: "Beta Users",
		Key:  "beta-users",
		Rules: []domain.SegmentRuleInput{
			{Condition: "invalid condition !! syntax"}, // Invalid CEL syntax
		},
	}
	bodyJSON, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/projects/"+projectID.String()+"/segments", bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("projectId", projectID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.Create(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSegmentHandler_Get(t *testing.T) {
	segmentID := uuid.New()
	projectID := uuid.New()

	repo := &mocks.MockSegmentRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Segment, error) {
			return &domain.Segment{
				ID:        segmentID,
				ProjectID: projectID,
				Name:      "Beta Users",
				Key:       "beta-users",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil
		},
	}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	mockEvalService := &mocks.MockEvaluationService{}
	mockWebhookRepo := &mocks.MockWebhookRepository{}
	webhookService := service.NewWebhookService(mockWebhookRepo)
	handler := NewSegmentHandler(repo, auditService, mockEvalService, webhookService)

	req := httptest.NewRequest("GET", "/segments/"+segmentID.String(), nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", segmentID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.Get(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result domain.Segment
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, segmentID, result.ID)
}

func TestSegmentHandler_Get_NotFound(t *testing.T) {
	repo := &mocks.MockSegmentRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Segment, error) {
			return nil, domain.ErrNotFound
		},
	}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	mockEvalService := &mocks.MockEvaluationService{}
	mockWebhookRepo := &mocks.MockWebhookRepository{}
	webhookService := service.NewWebhookService(mockWebhookRepo)
	handler := NewSegmentHandler(repo, auditService, mockEvalService, webhookService)

	req := httptest.NewRequest("GET", "/segments/"+uuid.New().String(), nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", uuid.New().String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.Get(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestSegmentHandler_Get_InvalidID(t *testing.T) {
	repo := &mocks.MockSegmentRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	mockEvalService := &mocks.MockEvaluationService{}
	mockWebhookRepo := &mocks.MockWebhookRepository{}
	webhookService := service.NewWebhookService(mockWebhookRepo)
	handler := NewSegmentHandler(repo, auditService, mockEvalService, webhookService)

	req := httptest.NewRequest("GET", "/segments/invalid-uuid", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "invalid-uuid")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.Get(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSegmentHandler_Update(t *testing.T) {
	segmentID := uuid.New()
	projectID := uuid.New()

	repo := &mocks.MockSegmentRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Segment, error) {
			return &domain.Segment{ID: id, Name: "Before Name"}, nil
		},
		UpdateFunc: func(ctx context.Context, id uuid.UUID, input domain.UpdateSegmentInput) (*domain.Segment, error) {
			return &domain.Segment{
				ID:        segmentID,
				ProjectID: projectID,
				Name:      *input.Name,
				Key:       "beta-users",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil
		},
	}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	mockEvalService := &mocks.MockEvaluationService{}
	mockWebhookRepo := &mocks.MockWebhookRepository{}
	webhookService := service.NewWebhookService(mockWebhookRepo)
	handler := NewSegmentHandler(repo, auditService, mockEvalService, webhookService)

	newName := "Updated Beta Users"
	body := domain.UpdateSegmentInput{
		Name: &newName,
	}
	bodyJSON, _ := json.Marshal(body)

	req := httptest.NewRequest("PUT", "/segments/"+segmentID.String(), bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", segmentID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.Update(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result domain.Segment
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, "Updated Beta Users", result.Name)
}

func TestSegmentHandler_Delete(t *testing.T) {
	segmentID := uuid.New()
	deleteCalled := false

	repo := &mocks.MockSegmentRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Segment, error) {
			return &domain.Segment{ID: id, Name: "To Delete"}, nil
		},
		DeleteFunc: func(ctx context.Context, id uuid.UUID) error {
			assert.Equal(t, segmentID, id)
			deleteCalled = true
			return nil
		},
	}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	mockEvalService := &mocks.MockEvaluationService{}
	mockWebhookRepo := &mocks.MockWebhookRepository{}
	webhookService := service.NewWebhookService(mockWebhookRepo)
	handler := NewSegmentHandler(repo, auditService, mockEvalService, webhookService)

	req := httptest.NewRequest("DELETE", "/segments/"+segmentID.String(), nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", segmentID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.Delete(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.True(t, deleteCalled)
}

func TestSegmentHandler_Delete_NotFound(t *testing.T) {
	repo := &mocks.MockSegmentRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Segment, error) {
			return nil, domain.ErrNotFound
		},
		DeleteFunc: func(ctx context.Context, id uuid.UUID) error {
			return domain.ErrNotFound
		},
	}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	mockEvalService := &mocks.MockEvaluationService{}
	handler := NewSegmentHandler(repo, auditService, mockEvalService, nil)

	req := httptest.NewRequest("DELETE", "/segments/"+uuid.New().String(), nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", uuid.New().String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.Delete(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}
