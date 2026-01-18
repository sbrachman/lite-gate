package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/auth"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/repository"
)

type contextKey string

const (
	UserIDKey    contextKey = "userID"
	UserEmailKey contextKey = "userEmail"
	EnvIDKey     contextKey = "envID"
	OrgIDKey     contextKey = "orgID"
	ProjectIDKey contextKey = "projectID"
	KeyTypeKey   contextKey = "keyType"
)

type KeyType string

const (
	KeyTypeServer KeyType = "server"
	KeyTypeClient KeyType = "client"
)

// AuthMiddleware handles JWT authentication for management API
func AuthMiddleware(jwtManager *auth.JWTManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				// Check for cookie as fallback
				cookie, err := r.Cookie("token")
				if err != nil {
					http.Error(w, "Unauthorized", http.StatusUnauthorized)
					return
				}
				authHeader = "Bearer " + cookie.Value
			}

			if !strings.HasPrefix(authHeader, "Bearer ") {
				http.Error(w, "Invalid authorization header", http.StatusUnauthorized)
				return
			}

			token := strings.TrimPrefix(authHeader, "Bearer ")
			claims, err := jwtManager.ValidateToken(token)
			if err != nil {
				http.Error(w, "Invalid token", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
			ctx = context.WithValue(ctx, UserEmailKey, claims.Email)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// SDKAuthMiddleware handles SDK key authentication
func SDKAuthMiddleware(envRepo repository.EnvironmentRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.Header.Get("X-SDK-Key")
			if key == "" {
				key = strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			}

			if key == "" {
				http.Error(w, "SDK or Client key required", http.StatusUnauthorized)
				return
			}

			var env *domain.Environment
			var keyType KeyType
			var err error

			if strings.HasPrefix(key, "sdk_") {
				env, err = envRepo.GetBySDKKey(r.Context(), key)
				keyType = KeyTypeServer
			} else if strings.HasPrefix(key, "pk_") {
				env, err = envRepo.GetByClientKey(r.Context(), key)
				keyType = KeyTypeClient
			} else {
				// Fallback: try both, but this is legacy behavior
				env, err = envRepo.GetBySDKKey(r.Context(), key)
				if err == nil {
					keyType = KeyTypeServer
				} else {
					env, err = envRepo.GetByClientKey(r.Context(), key)
					keyType = KeyTypeClient
				}
			}

			if err != nil {
				http.Error(w, "Invalid key", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), EnvIDKey, env.ID)
			ctx = context.WithValue(ctx, KeyTypeKey, keyType)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetKeyType extracts the key type from context
func GetKeyType(ctx context.Context) (KeyType, bool) {
	kt, ok := ctx.Value(KeyTypeKey).(KeyType)
	return kt, ok
}

// GetUserID extracts the user ID from context
func GetUserID(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(UserIDKey).(uuid.UUID)
	return id, ok
}

// GetEnvID extracts the environment ID from context
func GetEnvID(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(EnvIDKey).(uuid.UUID)
	return id, ok
}

// WithEnvID adds environment ID to context (useful for testing)
func WithEnvID(ctx context.Context, envID uuid.UUID) context.Context {
	return context.WithValue(ctx, EnvIDKey, envID)
}

// GetOrgID extracts the organization ID from context
func GetOrgID(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(OrgIDKey).(uuid.UUID)
	return id, ok
}

// GetProjectID extracts the project ID from context
func GetProjectID(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(ProjectIDKey).(uuid.UUID)
	return id, ok
}

// RequireOrganizationAccess middleware checks if user has access to an organization
func RequireOrganizationAccess(permRepo repository.PermissionRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, ok := GetUserID(r.Context())
			if !ok {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			// Extract org ID from URL parameter
			orgIDStr := chi.URLParam(r, "orgId")
			if orgIDStr == "" {
				orgIDStr = chi.URLParam(r, "id")
			}
			if orgIDStr == "" {
				orgIDStr = chi.URLParam(r, "organizationId")
			}
			if orgIDStr == "" {
				http.Error(w, "Organization ID required", http.StatusBadRequest)
				return
			}

			orgID, err := uuid.Parse(orgIDStr)
			if err != nil {
				http.Error(w, "Invalid organization ID", http.StatusBadRequest)
				return
			}

			// Check access
			canAccess, err := permRepo.CanAccessOrganization(r.Context(), userID, orgID)
			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}

			if !canAccess {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}

			// Add org ID to context
			ctx := context.WithValue(r.Context(), OrgIDKey, orgID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireProjectAccess middleware checks if user has access to a project
func RequireProjectAccess(permRepo repository.PermissionRepository, minRole *domain.ProjectRole) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, ok := GetUserID(r.Context())
			if !ok {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			// Extract project ID from URL
			projectIDStr := chi.URLParam(r, "projectId")
			if projectIDStr == "" {
				projectIDStr = chi.URLParam(r, "id")
			}
			if projectIDStr == "" {
				projectIDStr = chi.URLParam(r, "projectId") // redundant but safe
			}
			if projectIDStr == "" {
				http.Error(w, "Project ID required", http.StatusBadRequest)
				return
			}

			projectID, err := uuid.Parse(projectIDStr)
			if err != nil {
				http.Error(w, "Invalid project ID", http.StatusBadRequest)
				return
			}

			// Check access
			canAccess, err := permRepo.CanAccessProject(r.Context(), userID, projectID)
			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}

			if !canAccess {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}

			// If minRole specified, check role
			if minRole != nil {
				perms, err := permRepo.GetUserPermissions(r.Context(), userID, uuid.Nil, &projectID)
				if err != nil {
					http.Error(w, "Internal server error", http.StatusInternalServerError)
					return
				}

				// Check if user has required role
				hasRole := false
				if perms.OrgRole != nil && (*perms.OrgRole == domain.OrgRoleOwner || *perms.OrgRole == domain.OrgRoleAdmin) {
					hasRole = true
				} else if perms.ProjectRole != nil {
					switch *minRole {
					case domain.ProjectRoleViewer:
						hasRole = true
					case domain.ProjectRoleEditor:
						hasRole = *perms.ProjectRole == domain.ProjectRoleEditor || *perms.ProjectRole == domain.ProjectRoleAdmin
					case domain.ProjectRoleAdmin:
						hasRole = *perms.ProjectRole == domain.ProjectRoleAdmin
					}
				}

				if !hasRole {
					http.Error(w, "Insufficient permissions", http.StatusForbidden)
					return
				}
			}

			// Add project ID to context
			ctx := context.WithValue(r.Context(), ProjectIDKey, projectID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireFlagAccess middleware checks if user has access to a project the flag belongs to
func RequireFlagAccess(permRepo repository.PermissionRepository, flagRepo repository.FlagRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, ok := GetUserID(r.Context())
			if !ok {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			flagIDStr := chi.URLParam(r, "id")
			if flagIDStr == "" {
				flagIDStr = chi.URLParam(r, "flagId")
			}
			if flagIDStr == "" {
				http.Error(w, "Flag ID required", http.StatusBadRequest)
				return
			}

			flagID, err := uuid.Parse(flagIDStr)
			if err != nil {
				http.Error(w, "Invalid flag ID", http.StatusBadRequest)
				return
			}

			flag, err := flagRepo.GetByID(r.Context(), flagID)
			if err != nil {
				if err == domain.ErrNotFound {
					http.Error(w, "Flag not found", http.StatusNotFound)
				} else {
					http.Error(w, "Internal server error", http.StatusInternalServerError)
				}
				return
			}

			canAccess, err := permRepo.CanAccessProject(r.Context(), userID, flag.ProjectID)
			if err != nil || !canAccess {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequireEnvironmentAccess middleware checks if user has access to a project the environment belongs to
func RequireEnvironmentAccess(permRepo repository.PermissionRepository, envRepo repository.EnvironmentRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, ok := GetUserID(r.Context())
			if !ok {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			envIDStr := chi.URLParam(r, "id")
			if envIDStr == "" {
				envIDStr = chi.URLParam(r, "envId")
			}
			if envIDStr == "" {
				http.Error(w, "Environment ID required", http.StatusBadRequest)
				return
			}

			envID, err := uuid.Parse(envIDStr)
			if err != nil {
				http.Error(w, "Invalid environment ID", http.StatusBadRequest)
				return
			}

			env, err := envRepo.GetByID(r.Context(), envID)
			if err != nil {
				if err == domain.ErrNotFound {
					http.Error(w, "Environment not found", http.StatusNotFound)
				} else {
					http.Error(w, "Internal server error", http.StatusInternalServerError)
				}
				return
			}

			canAccess, err := permRepo.CanAccessProject(r.Context(), userID, env.ProjectID)
			if err != nil || !canAccess {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequireSegmentAccess middleware checks if user has access to a project the segment belongs to
func RequireSegmentAccess(permRepo repository.PermissionRepository, segmentRepo repository.SegmentRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, ok := GetUserID(r.Context())
			if !ok {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			segmentIDStr := chi.URLParam(r, "id")
			if segmentIDStr == "" {
				segmentIDStr = chi.URLParam(r, "segmentId")
			}
			if segmentIDStr == "" {
				http.Error(w, "Segment ID required", http.StatusBadRequest)
				return
			}

			segmentID, err := uuid.Parse(segmentIDStr)
			if err != nil {
				http.Error(w, "Invalid segment ID", http.StatusBadRequest)
				return
			}

			segment, err := segmentRepo.GetByID(r.Context(), segmentID)
			if err != nil {
				if err == domain.ErrNotFound {
					http.Error(w, "Segment not found", http.StatusNotFound)
				} else {
					http.Error(w, "Internal server error", http.StatusInternalServerError)
				}
				return
			}

			canAccess, err := permRepo.CanAccessProject(r.Context(), userID, segment.ProjectID)
			if err != nil || !canAccess {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
