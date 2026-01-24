package handlers

import (
	"bytes"
	"context"
	"encoding/json"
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

func TestAuthHandler_Register(t *testing.T) {
	mockUserRepo := &mocks.MockUserRepository{}
	mockOrgRepo := &mocks.MockOrganizationRepository{}
	jwtManager := auth.NewJWTManager("secret", time.Hour)

	h := NewAuthHandler(nil, nil, nil, jwtManager, mockUserRepo, mockOrgRepo, &mocks.MockTransactor{}, "http://localhost:3000", false)

	t.Run("Success", func(t *testing.T) {
		input := domain.RegisterInput{
			Email:    "new@example.com",
			Name:     "New User",
			Password: "Password123!", // Must meet complexity requirements
		}

		mockUserRepo.GetByEmailFunc = func(ctx context.Context, email string) (*domain.User, error) {
			return nil, domain.ErrNotFound
		}
		mockUserRepo.CreateWithPasswordFunc = func(ctx context.Context, email, name, passwordHash string) (*domain.User, error) {
			return &domain.User{
				ID:    uuid.New(),
				Email: email,
				Name:  name,
			}, nil
		}
		mockOrgRepo.CreateFunc = func(ctx context.Context, input domain.CreateOrganizationInput) (*domain.Organization, error) {
			return &domain.Organization{ID: uuid.New()}, nil
		}
		mockOrgRepo.AddMemberFunc = func(ctx context.Context, orgID uuid.UUID, input domain.AddOrganizationMemberInput) (*domain.OrganizationMember, error) {
			return &domain.OrganizationMember{}, nil
		}

		body, _ := json.Marshal(input)
		req, _ := http.NewRequest("POST", "/auth/register", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		h.Register(rr, req)

		assert.Equal(t, http.StatusCreated, rr.Code)
		var resp map[string]interface{}
		json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.Contains(t, resp, "token")
		assert.Contains(t, resp, "user")
	})

	t.Run("Email Already Exists", func(t *testing.T) {
		input := domain.RegisterInput{
			Email:    "existing@example.com",
			Name:     "Existing User",
			Password: "Password123!", // Must meet complexity requirements
		}

		mockUserRepo.GetByEmailFunc = func(ctx context.Context, email string) (*domain.User, error) {
			return &domain.User{ID: uuid.New()}, nil
		}

		body, _ := json.Marshal(input)
		req, _ := http.NewRequest("POST", "/auth/register", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		h.Register(rr, req)

		// Handler returns custom error response with internal code, mapping to HTTP status
		// Here specifically domain.ErrEmailAlreadyExists -> 409
		assert.Equal(t, http.StatusConflict, rr.Code)
	})
}

func TestAuthHandler_Login(t *testing.T) {
	mockUserRepo := &mocks.MockUserRepository{}
	mockOrgRepo := &mocks.MockOrganizationRepository{}
	jwtManager := auth.NewJWTManager("secret", time.Hour)

	h := NewAuthHandler(nil, nil, nil, jwtManager, mockUserRepo, mockOrgRepo, nil, "http://localhost:3000", false)

	// Pre-hash a password
	password := "Password123!"
	hashed, _ := auth.HashPassword(password)

	t.Run("Success", func(t *testing.T) {
		input := domain.LoginInput{
			Email:    "user@example.com",
			Password: password,
		}

		userID := uuid.New()
		user := &domain.User{
			ID:           userID,
			Email:        input.Email,
			PasswordHash: &hashed,
		}

		mockUserRepo.GetByEmailWithPasswordFunc = func(ctx context.Context, email string) (*domain.User, error) {
			return user, nil
		}
		mockUserRepo.UpdateLastLoginFunc = func(ctx context.Context, id uuid.UUID) error {
			return nil
		}

		body, _ := json.Marshal(input)
		req, _ := http.NewRequest("POST", "/auth/login", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		h.Login(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		var resp map[string]interface{}
		json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.Contains(t, resp, "token")
	})

	t.Run("Invalid Password", func(t *testing.T) {
		input := domain.LoginInput{
			Email:    "user@example.com",
			Password: "wrongpassword",
		}

		userID := uuid.New()
		user := &domain.User{
			ID:           userID,
			Email:        input.Email,
			PasswordHash: &hashed,
		}

		mockUserRepo.GetByEmailWithPasswordFunc = func(ctx context.Context, email string) (*domain.User, error) {
			return user, nil
		}

		body, _ := json.Marshal(input)
		req, _ := http.NewRequest("POST", "/auth/login", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		h.Login(rr, req)

		assert.Equal(t, http.StatusUnauthorized, rr.Code)
	})

	t.Run("User Not Found", func(t *testing.T) {
		input := domain.LoginInput{
			Email:    "missing@example.com",
			Password: "password",
		}

		mockUserRepo.GetByEmailWithPasswordFunc = func(ctx context.Context, email string) (*domain.User, error) {
			return nil, domain.ErrNotFound
		}

		body, _ := json.Marshal(input)
		req, _ := http.NewRequest("POST", "/auth/login", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		h.Login(rr, req)

		assert.Equal(t, http.StatusUnauthorized, rr.Code)
	})
}
