package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/auth"
	"github.com/litegate/lite-gate/internal/config"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/repository/postgres"
	"github.com/litegate/lite-gate/testutil/mocks"
	"github.com/stretchr/testify/assert"
)

func setupTestRouter() (http.Handler, *postgres.Repositories, *auth.JWTManager) {
	repos := &postgres.Repositories{
		Users:         new(mocks.MockUserRepository),
		Projects:      new(mocks.MockProjectRepository),
		Organizations: new(mocks.MockOrganizationRepository),
		Permissions:   new(mocks.MockPermissionRepository),
		Environments:  new(mocks.MockEnvironmentRepository),
		Flags:         new(mocks.MockFlagRepository),
		Rules:         new(mocks.MockRuleRepository),
		Segments:      new(mocks.MockSegmentRepository),
	}

	cfg := &config.Config{
		JWTSecret:   "test-secret",
		FrontendURL: "http://localhost:5173",
	}

	router := NewRouter(cfg, repos)
	jwtManager := auth.NewJWTManager(cfg.JWTSecret, time.Hour)

	return router, repos, jwtManager
}

func TestAPI_MultiTenancy(t *testing.T) {
	router, repos, jwtManager := setupTestRouter()

	user1ID := uuid.New()
	user2ID := uuid.New()
	org1ID := uuid.New()
	project1ID := uuid.New()

	// 1. Setup User and Org mocks
	user1 := &domain.User{ID: user1ID, Email: "user1@test.com"}
	user2 := &domain.User{ID: user2ID, Email: "user2@test.com"}

	repos.Users.(*mocks.MockUserRepository).GetByIDFunc = func(ctx context.Context, id uuid.UUID) (*domain.User, error) {
		if id == user1ID {
			return user1, nil
		}
		if id == user2ID {
			return user2, nil
		}
		return nil, domain.ErrNotFound
	}

	// Note: projectHandler.Get uses projectRepo.GetByID
	p1 := &domain.Project{
		ID:             project1ID,
		OrganizationID: org1ID,
		Name:           "Project 1",
		Key:            "p1",
	}

	repos.Projects.(*mocks.MockProjectRepository).GetByIDFunc = func(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
		if id == project1ID {
			return p1, nil
		}
		return nil, domain.ErrNotFound
	}

	// 2. Setup Permission State
	memberships := map[uuid.UUID][]uuid.UUID{
		project1ID: {user1ID}, // Only user 1 has access initially
	}

	repos.Permissions.(*mocks.MockPermissionRepository).CanAccessProjectFunc = func(ctx context.Context, userID, projectID uuid.UUID) (bool, error) {
		users := memberships[projectID]
		for _, u := range users {
			if u == userID {
				return true, nil
			}
		}
		return false, nil
	}

	// Helper to generate token
	getToken := func(userID uuid.UUID, email string) string {
		token, _ := jwtManager.GenerateToken(userID, email)
		return token
	}

	t.Run("User 1 can access their project", func(t *testing.T) {
		req, _ := http.NewRequest("GET", fmt.Sprintf("/api/v1/projects/%s", project1ID), nil)
		req.Header.Set("Authorization", "Bearer "+getToken(user1ID, user1.Email))

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		var resp domain.Project
		json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.Equal(t, project1ID, resp.ID)
	})

	t.Run("User 2 cannot access User 1 project", func(t *testing.T) {
		req, _ := http.NewRequest("GET", fmt.Sprintf("/api/v1/projects/%s", project1ID), nil)
		req.Header.Set("Authorization", "Bearer "+getToken(user2ID, user2.Email))

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusForbidden, rr.Code)
	})

	t.Run("User 2 can access project after being added (collaboration)", func(t *testing.T) {
		// Simulate adding User 2 to project
		memberships[project1ID] = append(memberships[project1ID], user2ID)

		req, _ := http.NewRequest("GET", fmt.Sprintf("/api/v1/projects/%s", project1ID), nil)
		req.Header.Set("Authorization", "Bearer "+getToken(user2ID, user2.Email))

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	})

	t.Run("Unauthorized access is blocked", func(t *testing.T) {
		req, _ := http.NewRequest("GET", fmt.Sprintf("/api/v1/projects/%s", project1ID), nil)

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusUnauthorized, rr.Code)
	})
}

func TestAPI_FlagIsolation(t *testing.T) {
	router, repos, jwtManager := setupTestRouter()

	user1ID := uuid.New()
	user2ID := uuid.New()
	project1ID := uuid.New()
	flag1ID := uuid.New()

	getToken := func(userID uuid.UUID, email string) string {
		token, _ := jwtManager.GenerateToken(userID, "test@test.com")
		return token
	}

	// Setup: Flag belongs to Project 1
	flag1 := &domain.Flag{
		ID:        flag1ID,
		ProjectID: project1ID,
		Key:       "flag-1",
	}

	repos.Flags.(*mocks.MockFlagRepository).GetByIDFunc = func(ctx context.Context, id uuid.UUID) (*domain.Flag, error) {
		if id == flag1ID {
			return flag1, nil
		}
		return nil, domain.ErrNotFound
	}

	// Permission: User 1 has access to Project 1, User 2 doesn't
	repos.Permissions.(*mocks.MockPermissionRepository).CanAccessProjectFunc = func(ctx context.Context, userID, projectID uuid.UUID) (bool, error) {
		if projectID == project1ID && userID == user1ID {
			return true, nil
		}
		return false, nil
	}

	t.Run("User 1 can access their flag", func(t *testing.T) {
		req, _ := http.NewRequest("GET", fmt.Sprintf("/api/v1/flags/%s", flag1ID), nil)
		req.Header.Set("Authorization", "Bearer "+getToken(user1ID, "user1@test.com"))

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	})

	t.Run("User 2 cannot access User 1 flag", func(t *testing.T) {
		req, _ := http.NewRequest("GET", fmt.Sprintf("/api/v1/flags/%s", flag1ID), nil)
		req.Header.Set("Authorization", "Bearer "+getToken(user2ID, "user2@test.com"))

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusForbidden, rr.Code)
	})
}

func TestAPI_EnvironmentIsolation(t *testing.T) {
	router, repos, jwtManager := setupTestRouter()

	user1ID := uuid.New()
	user2ID := uuid.New()
	project1ID := uuid.New()
	env1ID := uuid.New()

	getToken := func(userID uuid.UUID) string {
		token, _ := jwtManager.GenerateToken(userID, "test@test.com")
		return token
	}

	env1 := &domain.Environment{
		ID:        env1ID,
		ProjectID: project1ID,
		Name:      "Prod",
	}

	repos.Environments.(*mocks.MockEnvironmentRepository).GetByIDFunc = func(ctx context.Context, id uuid.UUID) (*domain.Environment, error) {
		if id == env1ID {
			return env1, nil
		}
		return nil, domain.ErrNotFound
	}

	repos.Permissions.(*mocks.MockPermissionRepository).CanAccessProjectFunc = func(ctx context.Context, userID, projectID uuid.UUID) (bool, error) {
		if projectID == project1ID && userID == user1ID {
			return true, nil
		}
		return false, nil
	}

	t.Run("User 1 can access their environment", func(t *testing.T) {
		req, _ := http.NewRequest("GET", fmt.Sprintf("/api/v1/environments/%s", env1ID), nil)
		req.Header.Set("Authorization", "Bearer "+getToken(user1ID))

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	})

	t.Run("User 2 cannot access User 1 environment", func(t *testing.T) {
		req, _ := http.NewRequest("GET", fmt.Sprintf("/api/v1/environments/%s", env1ID), nil)
		req.Header.Set("Authorization", "Bearer "+getToken(user2ID))

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusForbidden, rr.Code)
	})
}

func TestAPI_SegmentIsolation(t *testing.T) {
	router, repos, jwtManager := setupTestRouter()

	user1ID := uuid.New()
	user2ID := uuid.New()
	project1ID := uuid.New()
	segment1ID := uuid.New()

	getToken := func(userID uuid.UUID) string {
		token, _ := jwtManager.GenerateToken(userID, "test@test.com")
		return token
	}

	segment1 := &domain.Segment{
		ID:        segment1ID,
		ProjectID: project1ID,
		Name:      "Beta Users",
	}

	repos.Segments.(*mocks.MockSegmentRepository).GetByIDFunc = func(ctx context.Context, id uuid.UUID) (*domain.Segment, error) {
		if id == segment1ID {
			return segment1, nil
		}
		return nil, domain.ErrNotFound
	}

	repos.Permissions.(*mocks.MockPermissionRepository).CanAccessProjectFunc = func(ctx context.Context, userID, projectID uuid.UUID) (bool, error) {
		if projectID == project1ID && userID == user1ID {
			return true, nil
		}
		return false, nil
	}

	t.Run("User 1 can access their segment", func(t *testing.T) {
		req, _ := http.NewRequest("GET", fmt.Sprintf("/api/v1/segments/%s", segment1ID), nil)
		req.Header.Set("Authorization", "Bearer "+getToken(user1ID))

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	})

	t.Run("User 2 cannot access User 1 segment", func(t *testing.T) {
		req, _ := http.NewRequest("GET", fmt.Sprintf("/api/v1/segments/%s", segment1ID), nil)
		req.Header.Set("Authorization", "Bearer "+getToken(user2ID))

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusForbidden, rr.Code)
	})
}
