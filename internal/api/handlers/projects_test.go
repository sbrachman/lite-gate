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
	"github.com/litegate/lite-gate/internal/api/middleware"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/service"
	"github.com/litegate/lite-gate/testutil/mocks"
	"github.com/stretchr/testify/assert"
)

func TestProjectHandler_List(t *testing.T) {
	userID := uuid.New()
	projects := []domain.Project{
		{
			ID:        uuid.New(),
			Name:      "Project One",
			Key:       "project-one",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        uuid.New(),
			Name:      "Project Two",
			Key:       "project-two",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	projectRepo := &mocks.MockProjectRepository{
		ListByUserFunc: func(ctx context.Context, uID uuid.UUID) ([]domain.Project, error) {
			assert.Equal(t, userID, uID)
			return projects, nil
		},
	}
	envRepo := &mocks.MockEnvironmentRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewProjectHandler(projectRepo, envRepo, auditService)

	req := httptest.NewRequest("GET", "/projects", nil)
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID)
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	handler.List(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result []domain.Project
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Len(t, result, 2)
}

func TestProjectHandler_List_Unauthorized(t *testing.T) {
	projectRepo := &mocks.MockProjectRepository{}
	envRepo := &mocks.MockEnvironmentRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewProjectHandler(projectRepo, envRepo, auditService)

	req := httptest.NewRequest("GET", "/projects", nil)
	// No user ID in context

	w := httptest.NewRecorder()
	handler.List(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestProjectHandler_Create(t *testing.T) {
	projectID := uuid.New()
	orgID := uuid.New()

	projectRepo := &mocks.MockProjectRepository{
		CreateFunc: func(ctx context.Context, input domain.CreateProjectInput) (*domain.Project, error) {
			return &domain.Project{
				ID:             projectID,
				OrganizationID: input.OrganizationID,
				Name:           input.Name,
				Key:            input.Key,
				CreatedAt:      time.Now(),
				UpdatedAt:      time.Now(),
			}, nil
		},
	}
	envRepo := &mocks.MockEnvironmentRepository{
		CreateFunc: func(ctx context.Context, input domain.CreateEnvironmentInput) (*domain.Environment, error) {
			return &domain.Environment{
				ID:        uuid.New(),
				ProjectID: input.ProjectID,
				Name:      input.Name,
				Key:       input.Key,
			}, nil
		},
	}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewProjectHandler(projectRepo, envRepo, auditService)

	body := domain.CreateProjectInput{
		OrganizationID: orgID,
		Name:           "New Project",
		Key:            "new-project",
	}
	bodyJSON, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/projects", bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	handler.Create(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var result domain.Project
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, projectID, result.ID)
	assert.Equal(t, "New Project", result.Name)
}

func TestProjectHandler_Create_InvalidJSON(t *testing.T) {
	projectRepo := &mocks.MockProjectRepository{}
	envRepo := &mocks.MockEnvironmentRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewProjectHandler(projectRepo, envRepo, auditService)

	req := httptest.NewRequest("POST", "/projects", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	handler.Create(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestProjectHandler_Get(t *testing.T) {
	projectID := uuid.New()

	projectRepo := &mocks.MockProjectRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
			return &domain.Project{
				ID:        projectID,
				Name:      "Test Project",
				Key:       "test-project",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil
		},
	}
	envRepo := &mocks.MockEnvironmentRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewProjectHandler(projectRepo, envRepo, auditService)

	req := httptest.NewRequest("GET", "/projects/"+projectID.String(), nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", projectID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.Get(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result domain.Project
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, projectID, result.ID)
}

func TestProjectHandler_Get_NotFound(t *testing.T) {
	projectRepo := &mocks.MockProjectRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
			return nil, domain.ErrNotFound
		},
	}
	envRepo := &mocks.MockEnvironmentRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewProjectHandler(projectRepo, envRepo, auditService)

	req := httptest.NewRequest("GET", "/projects/"+uuid.New().String(), nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", uuid.New().String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.Get(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestProjectHandler_Get_InvalidID(t *testing.T) {
	projectRepo := &mocks.MockProjectRepository{}
	envRepo := &mocks.MockEnvironmentRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewProjectHandler(projectRepo, envRepo, auditService)

	req := httptest.NewRequest("GET", "/projects/invalid-uuid", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "invalid-uuid")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.Get(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestProjectHandler_Update(t *testing.T) {
	projectID := uuid.New()

	projectRepo := &mocks.MockProjectRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
			return &domain.Project{ID: id, Name: "Before Name"}, nil
		},
		UpdateFunc: func(ctx context.Context, id uuid.UUID, input domain.UpdateProjectInput) (*domain.Project, error) {
			return &domain.Project{
				ID:        projectID,
				Name:      *input.Name,
				Key:       "test-project",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil
		},
	}
	envRepo := &mocks.MockEnvironmentRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewProjectHandler(projectRepo, envRepo, auditService)

	newName := "Updated Project"
	body := domain.UpdateProjectInput{
		Name: &newName,
	}
	bodyJSON, _ := json.Marshal(body)

	req := httptest.NewRequest("PUT", "/projects/"+projectID.String(), bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", projectID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.Update(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result domain.Project
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, "Updated Project", result.Name)
}

func TestProjectHandler_Delete(t *testing.T) {
	projectID := uuid.New()
	deleteCalled := false

	projectRepo := &mocks.MockProjectRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
			if id == projectID {
				return &domain.Project{ID: id, Name: "To Delete"}, nil
			}
			return nil, domain.ErrNotFound
		},
		DeleteFunc: func(ctx context.Context, id uuid.UUID) error {
			assert.Equal(t, projectID, id)
			deleteCalled = true
			return nil
		},
	}
	envRepo := &mocks.MockEnvironmentRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewProjectHandler(projectRepo, envRepo, auditService)

	req := httptest.NewRequest("DELETE", "/projects/"+projectID.String(), nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", projectID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.Delete(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.True(t, deleteCalled)
}

func TestProjectHandler_Delete_NotFound(t *testing.T) {
	projectRepo := &mocks.MockProjectRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
			return nil, domain.ErrNotFound
		},
		DeleteFunc: func(ctx context.Context, id uuid.UUID) error {
			return domain.ErrNotFound
		},
	}
	envRepo := &mocks.MockEnvironmentRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewProjectHandler(projectRepo, envRepo, auditService)

	req := httptest.NewRequest("DELETE", "/projects/"+uuid.New().String(), nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", uuid.New().String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.Delete(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}
