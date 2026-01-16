package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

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
