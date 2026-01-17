package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/auth"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/testutil/mocks"
	"github.com/stretchr/testify/assert"
)

func TestAuthMiddleware(t *testing.T) {
	jwtSecret := "test-secret"
	jwtManager := auth.NewJWTManager(jwtSecret, time.Hour)
	userID := uuid.New()
	email := "test@example.com"
	token, _ := jwtManager.GenerateToken(userID, email)

	tests := []struct {
		name           string
		authHeader     string
		cookie         *http.Cookie
		expectedStatus int
		verifyContext  bool
	}{
		{
			name:           "Valid Bearer Token",
			authHeader:     "Bearer " + token,
			expectedStatus: http.StatusOK,
			verifyContext:  true,
		},
		{
			name:           "Valid Cookie",
			cookie:         &http.Cookie{Name: "token", Value: token},
			expectedStatus: http.StatusOK,
			verifyContext:  true,
		},
		{
			name:           "Missing Token",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Invalid Header Format",
			authHeader:     "Basic " + token,
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Invalid Token",
			authHeader:     "Bearer invalid-token",
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}
			if tt.cookie != nil {
				req.AddCookie(tt.cookie)
			}

			rr := httptest.NewRecorder()
			handler := AuthMiddleware(jwtManager)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				if tt.verifyContext {
					id, ok := GetUserID(r.Context())
					assert.True(t, ok)
					assert.Equal(t, userID, id)

					e, ok := r.Context().Value(UserEmailKey).(string)
					assert.True(t, ok)
					assert.Equal(t, email, e)
				}
			}))

			handler.ServeHTTP(rr, req)
			assert.Equal(t, tt.expectedStatus, rr.Code)
		})
	}
}

func TestSDKAuthMiddleware(t *testing.T) {
	mockEnvRepo := &mocks.MockEnvironmentRepository{}

	sdkKey := "sdk_valid_key"
	clientKey := "pk_valid_key"
	envID := uuid.New()

	mockEnvRepo.GetBySDKKeyFunc = func(ctx context.Context, key string) (*domain.Environment, error) {
		if key == sdkKey {
			return &domain.Environment{ID: envID}, nil
		}
		return nil, domain.ErrNotFound
	}
	mockEnvRepo.GetByClientKeyFunc = func(ctx context.Context, key string) (*domain.Environment, error) {
		if key == clientKey {
			return &domain.Environment{ID: envID}, nil
		}
		return nil, domain.ErrNotFound
	}

	tests := []struct {
		name           string
		headerKey      string
		headerVal      string
		expectedStatus int
		expectedType   KeyType
	}{
		{
			name:           "Valid SDK Key Header",
			headerKey:      "X-SDK-Key",
			headerVal:      sdkKey,
			expectedStatus: http.StatusOK,
			expectedType:   KeyTypeServer,
		},
		{
			name:           "Valid Client Key Header",
			headerKey:      "X-SDK-Key",
			headerVal:      clientKey,
			expectedStatus: http.StatusOK,
			expectedType:   KeyTypeClient,
		},
		{
			name:           "Valid Auth Header Fallback",
			headerKey:      "Authorization",
			headerVal:      "Bearer " + sdkKey,
			expectedStatus: http.StatusOK,
			expectedType:   KeyTypeServer,
		},
		{
			name:           "Invalid Key",
			headerKey:      "X-SDK-Key",
			headerVal:      "invalid",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Missing Key",
			headerKey:      "",
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/", nil)
			if tt.headerKey != "" {
				req.Header.Set(tt.headerKey, tt.headerVal)
			}

			rr := httptest.NewRecorder()
			handler := SDKAuthMiddleware(mockEnvRepo)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				id, ok := GetEnvID(r.Context())
				assert.True(t, ok)
				assert.Equal(t, envID, id)

				kt, ok := GetKeyType(r.Context())
				assert.True(t, ok)
				assert.Equal(t, tt.expectedType, kt)
			}))

			handler.ServeHTTP(rr, req)
			assert.Equal(t, tt.expectedStatus, rr.Code)
		})
	}
}
func TestRequireOrganizationAccess(t *testing.T) {
	mockPermRepo := &mocks.MockPermissionRepository{}
	userID := uuid.New()
	orgID := uuid.New()

	mockPermRepo.CanAccessOrganizationFunc = func(ctx context.Context, uID, oID uuid.UUID) (bool, error) {
		return uID == userID && oID == orgID, nil
	}

	tests := []struct {
		name           string
		userID         *uuid.UUID
		orgIDParam     string
		expectedStatus int
	}{
		{
			name:           "Authorized Access",
			userID:         &userID,
			orgIDParam:     orgID.String(),
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Forbidden Access",
			userID:         &userID,
			orgIDParam:     uuid.New().String(),
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "Unauthorized (No User)",
			userID:         nil,
			orgIDParam:     orgID.String(),
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Invalid Org ID",
			userID:         &userID,
			orgIDParam:     "invalid-uuid",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/orgs/"+tt.orgIDParam, nil)
			if tt.userID != nil {
				req = req.WithContext(context.WithValue(req.Context(), UserIDKey, *tt.userID))
			}

			// Mock chi URL param
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("orgId", tt.orgIDParam)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			rr := httptest.NewRecorder()
			handler := RequireOrganizationAccess(mockPermRepo)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				id, ok := GetOrgID(r.Context())
				assert.True(t, ok)
				assert.Equal(t, orgID, id)
			}))

			handler.ServeHTTP(rr, req)
			// Handle the case where 400 is expected for invalid UUID
			if tt.orgIDParam == "invalid-uuid" {
				assert.Equal(t, http.StatusBadRequest, rr.Code)
			} else {
				assert.Equal(t, tt.expectedStatus, rr.Code)
			}
		})
	}
}

func TestRequireProjectAccess(t *testing.T) {
	mockPermRepo := &mocks.MockPermissionRepository{}
	userID := uuid.New()
	projectID := uuid.New()

	mockPermRepo.CanAccessProjectFunc = func(ctx context.Context, uID, pID uuid.UUID) (bool, error) {
		return uID == userID && pID == projectID, nil
	}

	tests := []struct {
		name           string
		userID         *uuid.UUID
		projectIDParam string
		expectedStatus int
	}{
		{
			name:           "Authorized Access",
			userID:         &userID,
			projectIDParam: projectID.String(),
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Forbidden Access",
			userID:         &userID,
			projectIDParam: uuid.New().String(),
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "Unauthorized (No User)",
			userID:         nil,
			projectIDParam: projectID.String(),
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/projects/"+tt.projectIDParam, nil)
			if tt.userID != nil {
				req = req.WithContext(context.WithValue(req.Context(), UserIDKey, *tt.userID))
			}

			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("projectId", tt.projectIDParam)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			rr := httptest.NewRecorder()
			handler := RequireProjectAccess(mockPermRepo, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				id, ok := GetProjectID(r.Context())
				assert.True(t, ok)
				assert.Equal(t, projectID, id)
			}))

			handler.ServeHTTP(rr, req)
			assert.Equal(t, tt.expectedStatus, rr.Code)
		})
	}
}
func TestRequireFlagAccess(t *testing.T) {
	mockPermRepo := &mocks.MockPermissionRepository{}
	mockFlagRepo := &mocks.MockFlagRepository{}
	userID := uuid.New()
	flagID := uuid.New()
	projectID := uuid.New()

	mockFlagRepo.GetByIDFunc = func(ctx context.Context, id uuid.UUID) (*domain.Flag, error) {
		if id == flagID {
			return &domain.Flag{ID: flagID, ProjectID: projectID}, nil
		}
		return nil, domain.ErrNotFound
	}
	mockPermRepo.CanAccessProjectFunc = func(ctx context.Context, uID, pID uuid.UUID) (bool, error) {
		return uID == userID && pID == projectID, nil
	}

	tests := []struct {
		name           string
		userID         *uuid.UUID
		flagIDParam    string
		expectedStatus int
	}{
		{
			name:           "Authorized Access",
			userID:         &userID,
			flagIDParam:    flagID.String(),
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Flag Not Found",
			userID:         &userID,
			flagIDParam:    uuid.New().String(),
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/flags/"+tt.flagIDParam, nil)
			if tt.userID != nil {
				req = req.WithContext(context.WithValue(req.Context(), UserIDKey, *tt.userID))
			}

			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("id", tt.flagIDParam)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			rr := httptest.NewRecorder()
			handler := RequireFlagAccess(mockPermRepo, mockFlagRepo)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))

			handler.ServeHTTP(rr, req)
			assert.Equal(t, tt.expectedStatus, rr.Code)
		})
	}
}

func TestRequireEnvironmentAccess(t *testing.T) {
	mockPermRepo := &mocks.MockPermissionRepository{}
	mockEnvRepo := &mocks.MockEnvironmentRepository{}
	userID := uuid.New()
	envID := uuid.New()
	projectID := uuid.New()

	mockEnvRepo.GetByIDFunc = func(ctx context.Context, id uuid.UUID) (*domain.Environment, error) {
		if id == envID {
			return &domain.Environment{ID: envID, ProjectID: projectID}, nil
		}
		return nil, domain.ErrNotFound
	}
	mockPermRepo.CanAccessProjectFunc = func(ctx context.Context, uID, pID uuid.UUID) (bool, error) {
		return uID == userID && pID == projectID, nil
	}

	req, _ := http.NewRequest("GET", "/envs/"+envID.String(), nil)
	req = req.WithContext(context.WithValue(req.Context(), UserIDKey, userID))
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", envID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	rr := httptest.NewRecorder()
	handler := RequireEnvironmentAccess(mockPermRepo, mockEnvRepo)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	handler.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusOK, rr.Code)
}

func TestRequireSegmentAccess(t *testing.T) {
	mockPermRepo := &mocks.MockPermissionRepository{}
	mockSegmentRepo := &mocks.MockSegmentRepository{}
	userID := uuid.New()
	segmentID := uuid.New()
	projectID := uuid.New()

	mockSegmentRepo.GetByIDFunc = func(ctx context.Context, id uuid.UUID) (*domain.Segment, error) {
		if id == segmentID {
			return &domain.Segment{ID: segmentID, ProjectID: projectID}, nil
		}
		return nil, domain.ErrNotFound
	}
	mockPermRepo.CanAccessProjectFunc = func(ctx context.Context, uID, pID uuid.UUID) (bool, error) {
		return uID == userID && pID == projectID, nil
	}

	req, _ := http.NewRequest("GET", "/segments/"+segmentID.String(), nil)
	req = req.WithContext(context.WithValue(req.Context(), UserIDKey, userID))
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", segmentID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	rr := httptest.NewRecorder()
	handler := RequireSegmentAccess(mockPermRepo, mockSegmentRepo)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	handler.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusOK, rr.Code)
}
