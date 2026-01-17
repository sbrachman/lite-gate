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

func TestOrganizationHandler_List(t *testing.T) {
	userID := uuid.New()
	orgs := []domain.Organization{
		{
			ID:        uuid.New(),
			Name:      "Org One",
			Slug:      "org-one",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        uuid.New(),
			Name:      "Org Two",
			Slug:      "org-two",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	orgRepo := &mocks.MockOrganizationRepository{
		ListByUserFunc: func(ctx context.Context, uID uuid.UUID) ([]domain.Organization, error) {
			assert.Equal(t, userID, uID)
			return orgs, nil
		},
	}
	permRepo := &mocks.MockPermissionRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewOrganizationHandler(orgRepo, permRepo, auditService)

	req := httptest.NewRequest("GET", "/organizations", nil)
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID)
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	handler.List(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result []domain.Organization
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Len(t, result, 2)
}

func TestOrganizationHandler_Create(t *testing.T) {
	userID := uuid.New()
	orgID := uuid.New()

	orgRepo := &mocks.MockOrganizationRepository{
		CreateFunc: func(ctx context.Context, input domain.CreateOrganizationInput) (*domain.Organization, error) {
			return &domain.Organization{
				ID:        orgID,
				Name:      input.Name,
				Slug:      input.Slug,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil
		},
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Organization, error) {
			return &domain.Organization{ID: id, Name: "Test Org"}, nil
		},
		AddMemberFunc: func(ctx context.Context, oID uuid.UUID, input domain.AddOrganizationMemberInput) (*domain.OrganizationMember, error) {
			return &domain.OrganizationMember{
				OrganizationID: oID,
				UserID:         input.UserID,
				Role:           input.Role,
			}, nil
		},
	}
	permRepo := &mocks.MockPermissionRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewOrganizationHandler(orgRepo, permRepo, auditService)

	body := domain.CreateOrganizationInput{
		Name: "New Org",
		Slug: "new-org",
	}
	bodyJSON, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/organizations", bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID)
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	handler.Create(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var result domain.Organization
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, orgID, result.ID)
	assert.Equal(t, "New Org", result.Name)
}

func TestOrganizationHandler_Create_InvalidJSON(t *testing.T) {
	orgRepo := &mocks.MockOrganizationRepository{}
	permRepo := &mocks.MockPermissionRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewOrganizationHandler(orgRepo, permRepo, auditService)

	req := httptest.NewRequest("POST", "/organizations", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	handler.Create(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestOrganizationHandler_Get(t *testing.T) {
	orgID := uuid.New()

	orgRepo := &mocks.MockOrganizationRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Organization, error) {
			return &domain.Organization{
				ID:        orgID,
				Name:      "Test Org",
				Slug:      "test-org",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil
		},
	}
	permRepo := &mocks.MockPermissionRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewOrganizationHandler(orgRepo, permRepo, auditService)

	req := httptest.NewRequest("GET", "/organizations/"+orgID.String(), nil)
	ctx := context.WithValue(req.Context(), middleware.OrgIDKey, orgID)
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	handler.Get(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result domain.Organization
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, orgID, result.ID)
}

func TestOrganizationHandler_Update(t *testing.T) {
	orgID := uuid.New()

	orgRepo := &mocks.MockOrganizationRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Organization, error) {
			return &domain.Organization{ID: id, Name: "Test Org"}, nil
		},
		UpdateFunc: func(ctx context.Context, id uuid.UUID, input domain.UpdateOrganizationInput) (*domain.Organization, error) {
			return &domain.Organization{
				ID:        orgID,
				Name:      *input.Name,
				Slug:      "test-org",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil
		},
	}
	permRepo := &mocks.MockPermissionRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewOrganizationHandler(orgRepo, permRepo, auditService)

	newName := "Updated Org"
	body := domain.UpdateOrganizationInput{
		Name: &newName,
	}
	bodyJSON, _ := json.Marshal(body)

	req := httptest.NewRequest("PUT", "/organizations/"+orgID.String(), bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	ctx := context.WithValue(req.Context(), middleware.OrgIDKey, orgID)
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	handler.Update(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result domain.Organization
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, "Updated Org", result.Name)
}

func TestOrganizationHandler_Delete(t *testing.T) {
	orgID := uuid.New()
	deleteCalled := false

	orgRepo := &mocks.MockOrganizationRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Organization, error) {
			return &domain.Organization{ID: id, Name: "Test Org"}, nil
		},
		DeleteFunc: func(ctx context.Context, id uuid.UUID) error {
			assert.Equal(t, orgID, id)
			deleteCalled = true
			return nil
		},
	}
	permRepo := &mocks.MockPermissionRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewOrganizationHandler(orgRepo, permRepo, auditService)

	req := httptest.NewRequest("DELETE", "/organizations/"+orgID.String(), nil)
	ctx := context.WithValue(req.Context(), middleware.OrgIDKey, orgID)
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	handler.Delete(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.True(t, deleteCalled)
}

func TestOrganizationHandler_ListMembers(t *testing.T) {
	orgID := uuid.New()
	members := []domain.OrganizationMember{
		{
			OrganizationID: orgID,
			UserID:         uuid.New(),
			Role:           domain.OrgRoleOwner,
		},
		{
			OrganizationID: orgID,
			UserID:         uuid.New(),
			Role:           domain.OrgRoleMember,
		},
	}

	orgRepo := &mocks.MockOrganizationRepository{
		ListMembersFunc: func(ctx context.Context, oID uuid.UUID) ([]domain.OrganizationMember, error) {
			assert.Equal(t, orgID, oID)
			return members, nil
		},
	}
	permRepo := &mocks.MockPermissionRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewOrganizationHandler(orgRepo, permRepo, auditService)

	req := httptest.NewRequest("GET", "/organizations/"+orgID.String()+"/members", nil)
	ctx := context.WithValue(req.Context(), middleware.OrgIDKey, orgID)
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	handler.ListMembers(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result []domain.OrganizationMember
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Len(t, result, 2)
}

func TestOrganizationHandler_AddMember(t *testing.T) {
	orgID := uuid.New()
	userID := uuid.New()

	orgRepo := &mocks.MockOrganizationRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Organization, error) {
			return &domain.Organization{ID: id, Name: "Test Org"}, nil
		},
		AddMemberFunc: func(ctx context.Context, oID uuid.UUID, input domain.AddOrganizationMemberInput) (*domain.OrganizationMember, error) {
			return &domain.OrganizationMember{
				OrganizationID: oID,
				UserID:         input.UserID,
				Role:           input.Role,
			}, nil
		},
	}
	permRepo := &mocks.MockPermissionRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewOrganizationHandler(orgRepo, permRepo, auditService)

	body := domain.AddOrganizationMemberInput{
		UserID: userID,
		Role:   domain.OrgRoleMember,
	}
	bodyJSON, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/organizations/"+orgID.String()+"/members", bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	ctx := context.WithValue(req.Context(), middleware.OrgIDKey, orgID)
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	handler.AddMember(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestOrganizationHandler_UpdateMemberRole(t *testing.T) {
	orgID := uuid.New()
	memberID := uuid.New()

	orgRepo := &mocks.MockOrganizationRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Organization, error) {
			return &domain.Organization{ID: id, Name: "Test Org"}, nil
		},
		ListMembersFunc: func(ctx context.Context, oID uuid.UUID) ([]domain.OrganizationMember, error) {
			return []domain.OrganizationMember{{UserID: memberID, Role: domain.OrgRoleMember}}, nil
		},
		UpdateMemberRoleFunc: func(ctx context.Context, oID, mID uuid.UUID, role domain.OrganizationRole) error {
			assert.Equal(t, orgID, oID)
			assert.Equal(t, memberID, mID)
			return nil
		},
	}
	permRepo := &mocks.MockPermissionRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewOrganizationHandler(orgRepo, permRepo, auditService)

	body := struct {
		Role domain.OrganizationRole `json:"role"`
	}{Role: domain.OrgRoleAdmin}
	bodyJSON, _ := json.Marshal(body)

	req := httptest.NewRequest("PUT", "/organizations/"+orgID.String()+"/members/"+memberID.String(), bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	ctx := context.WithValue(req.Context(), middleware.OrgIDKey, orgID)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("memberId", memberID.String())
	ctx = context.WithValue(ctx, chi.RouteCtxKey, rctx)
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	handler.UpdateMemberRole(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestOrganizationHandler_UpdateMemberRole_InvalidMemberID(t *testing.T) {
	orgID := uuid.New()

	orgRepo := &mocks.MockOrganizationRepository{}
	permRepo := &mocks.MockPermissionRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewOrganizationHandler(orgRepo, permRepo, auditService)

	req := httptest.NewRequest("PUT", "/organizations/"+orgID.String()+"/members/invalid-uuid", nil)
	ctx := context.WithValue(req.Context(), middleware.OrgIDKey, orgID)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("memberId", "invalid-uuid")
	ctx = context.WithValue(ctx, chi.RouteCtxKey, rctx)
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	handler.UpdateMemberRole(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestOrganizationHandler_RemoveMember(t *testing.T) {
	orgID := uuid.New()
	memberID := uuid.New()
	removeCalled := false

	orgRepo := &mocks.MockOrganizationRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Organization, error) {
			return &domain.Organization{ID: id, Name: "Test Org"}, nil
		},
		RemoveMemberFunc: func(ctx context.Context, oID, mID uuid.UUID) error {
			assert.Equal(t, orgID, oID)
			assert.Equal(t, memberID, mID)
			removeCalled = true
			return nil
		},
	}
	permRepo := &mocks.MockPermissionRepository{}
	mockAuditRepo := &mocks.MockAuditLogRepository{}
	auditService := service.NewAuditService(mockAuditRepo)
	handler := NewOrganizationHandler(orgRepo, permRepo, auditService)

	req := httptest.NewRequest("DELETE", "/organizations/"+orgID.String()+"/members/"+memberID.String(), nil)
	ctx := context.WithValue(req.Context(), middleware.OrgIDKey, orgID)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("memberId", memberID.String())
	ctx = context.WithValue(ctx, chi.RouteCtxKey, rctx)
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	handler.RemoveMember(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.True(t, removeCalled)
}
