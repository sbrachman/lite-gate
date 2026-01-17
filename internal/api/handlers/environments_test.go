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

func TestEnvironmentHandler_ListByProject(t *testing.T) {
	projectID := uuid.New()
	envs := []domain.Environment{
		{
			ID:        uuid.New(),
			ProjectID: projectID,
			Name:      "Production",
			Key:       "production",
			SDKKey:    "sdk-key-prod",
			ClientKey: "client-key-prod",
			CreatedAt: time.Now(),
		},
		{
			ID:        uuid.New(),
			ProjectID: projectID,
			Name:      "Development",
			Key:       "development",
			SDKKey:    "sdk-key-dev",
			ClientKey: "client-key-dev",
			CreatedAt: time.Now(),
		},
	}

	repo := &mocks.MockEnvironmentRepository{
		ListByProjectFunc: func(ctx context.Context, pID uuid.UUID) ([]domain.Environment, error) {
			assert.Equal(t, projectID, pID)
			return envs, nil
		},
	}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewEnvironmentHandler(repo, auditService)

	req := httptest.NewRequest("GET", "/projects/"+projectID.String()+"/environments", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("projectId", projectID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.ListByProject(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result []domain.Environment
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Len(t, result, 2)
}

func TestEnvironmentHandler_ListByProject_InvalidProjectID(t *testing.T) {
	repo := &mocks.MockEnvironmentRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewEnvironmentHandler(repo, auditService)

	req := httptest.NewRequest("GET", "/projects/invalid-uuid/environments", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("projectId", "invalid-uuid")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.ListByProject(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestEnvironmentHandler_Create(t *testing.T) {
	projectID := uuid.New()
	envID := uuid.New()

	repo := &mocks.MockEnvironmentRepository{
		CreateFunc: func(ctx context.Context, input domain.CreateEnvironmentInput) (*domain.Environment, error) {
			return &domain.Environment{
				ID:        envID,
				ProjectID: input.ProjectID,
				Name:      input.Name,
				Key:       input.Key,
				SDKKey:    "generated-sdk-key",
				ClientKey: "generated-client-key",
				CreatedAt: time.Now(),
			}, nil
		},
	}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewEnvironmentHandler(repo, auditService)

	body := domain.CreateEnvironmentInput{
		Name: "Staging",
		Key:  "staging",
	}
	bodyJSON, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/projects/"+projectID.String()+"/environments", bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("projectId", projectID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.Create(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var result domain.Environment
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, envID, result.ID)
	assert.Equal(t, "Staging", result.Name)
}

func TestEnvironmentHandler_Create_InvalidJSON(t *testing.T) {
	repo := &mocks.MockEnvironmentRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewEnvironmentHandler(repo, auditService)

	req := httptest.NewRequest("POST", "/projects/"+uuid.New().String()+"/environments", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("projectId", uuid.New().String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.Create(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestEnvironmentHandler_Get(t *testing.T) {
	envID := uuid.New()
	projectID := uuid.New()

	repo := &mocks.MockEnvironmentRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Environment, error) {
			return &domain.Environment{
				ID:        envID,
				ProjectID: projectID,
				Name:      "Production",
				Key:       "production",
				SDKKey:    "sdk-key",
				ClientKey: "client-key",
				CreatedAt: time.Now(),
			}, nil
		},
	}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewEnvironmentHandler(repo, auditService)

	req := httptest.NewRequest("GET", "/environments/"+envID.String(), nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", envID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.Get(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result domain.Environment
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, envID, result.ID)
}

func TestEnvironmentHandler_Get_NotFound(t *testing.T) {
	repo := &mocks.MockEnvironmentRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Environment, error) {
			return nil, domain.ErrNotFound
		},
	}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewEnvironmentHandler(repo, auditService)

	req := httptest.NewRequest("GET", "/environments/"+uuid.New().String(), nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", uuid.New().String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.Get(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestEnvironmentHandler_Get_InvalidID(t *testing.T) {
	repo := &mocks.MockEnvironmentRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewEnvironmentHandler(repo, auditService)

	req := httptest.NewRequest("GET", "/environments/invalid-uuid", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "invalid-uuid")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.Get(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestEnvironmentHandler_Update(t *testing.T) {
	envID := uuid.New()
	projectID := uuid.New()

	repo := &mocks.MockEnvironmentRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Environment, error) {
			return &domain.Environment{ID: id, ProjectID: projectID, Name: "Before Name"}, nil
		},
		UpdateFunc: func(ctx context.Context, id uuid.UUID, input domain.UpdateEnvironmentInput) (*domain.Environment, error) {
			return &domain.Environment{
				ID:        envID,
				ProjectID: projectID,
				Name:      *input.Name,
				Key:       "production",
				SDKKey:    "sdk-key",
				ClientKey: "client-key",
				CreatedAt: time.Now(),
			}, nil
		},
	}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewEnvironmentHandler(repo, auditService)

	newName := "Updated Production"
	body := domain.UpdateEnvironmentInput{
		Name: &newName,
	}
	bodyJSON, _ := json.Marshal(body)

	req := httptest.NewRequest("PUT", "/environments/"+envID.String(), bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", envID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.Update(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result domain.Environment
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, "Updated Production", result.Name)
}

func TestEnvironmentHandler_Delete(t *testing.T) {
	envID := uuid.New()
	deleteCalled := false

	repo := &mocks.MockEnvironmentRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Environment, error) {
			return &domain.Environment{ID: id, ProjectID: uuid.New(), Name: "To Delete"}, nil
		},
		DeleteFunc: func(ctx context.Context, id uuid.UUID) error {
			assert.Equal(t, envID, id)
			deleteCalled = true
			return nil
		},
	}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewEnvironmentHandler(repo, auditService)

	req := httptest.NewRequest("DELETE", "/environments/"+envID.String(), nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", envID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.Delete(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.True(t, deleteCalled)
}

func TestEnvironmentHandler_Delete_NotFound(t *testing.T) {
	repo := &mocks.MockEnvironmentRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Environment, error) {
			return nil, domain.ErrNotFound
		},
		DeleteFunc: func(ctx context.Context, id uuid.UUID) error {
			return domain.ErrNotFound
		},
	}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewEnvironmentHandler(repo, auditService)

	req := httptest.NewRequest("DELETE", "/environments/"+uuid.New().String(), nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", uuid.New().String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.Delete(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestEnvironmentHandler_RotateSDKKey(t *testing.T) {
	envID := uuid.New()
	projectID := uuid.New()

	repo := &mocks.MockEnvironmentRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Environment, error) {
			return &domain.Environment{ID: id, ProjectID: projectID, Name: "Before Rotate"}, nil
		},
		RotateSDKKeyFunc: func(ctx context.Context, id uuid.UUID) (*domain.Environment, error) {
			return &domain.Environment{
				ID:        envID,
				ProjectID: projectID,
				Name:      "Production",
				Key:       "production",
				SDKKey:    "new-rotated-sdk-key",
				ClientKey: "client-key",
				CreatedAt: time.Now(),
			}, nil
		},
	}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewEnvironmentHandler(repo, auditService)

	req := httptest.NewRequest("POST", "/environments/"+envID.String()+"/rotate-key", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", envID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.RotateSDKKey(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result domain.Environment
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, "new-rotated-sdk-key", result.SDKKey)
}

func TestEnvironmentHandler_RotateSDKKey_InvalidID(t *testing.T) {
	repo := &mocks.MockEnvironmentRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewEnvironmentHandler(repo, auditService)

	req := httptest.NewRequest("POST", "/environments/invalid-uuid/rotate-key", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "invalid-uuid")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.RotateSDKKey(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
