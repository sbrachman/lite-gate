package handlers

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
	"github.com/stretchr/testify/mock"
	"golang.org/x/oauth2"
)

// MockOAuthProvider is a mock implementation of auth.OAuthProvider
type MockOAuthProvider struct {
	mock.Mock
}

func (m *MockOAuthProvider) GetAuthURL(state string) string {
	args := m.Called(state)
	return args.String(0)
}

func (m *MockOAuthProvider) ExchangeCode(ctx context.Context, code string) (*oauth2.Token, error) {
	args := m.Called(ctx, code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*oauth2.Token), args.Error(1)
}

func (m *MockOAuthProvider) GetUserInfo(ctx context.Context, token *oauth2.Token) (*auth.OAuthUserInfo, error) {
	args := m.Called(ctx, token)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*auth.OAuthUserInfo), args.Error(1)
}

func (m *MockOAuthProvider) Name() string {
	args := m.Called()
	return args.String(0)
}

func TestAuthHandler_OIDCLogin(t *testing.T) {
	mockOIDC := new(MockOAuthProvider)
	jwtManager := auth.NewJWTManager("secret", time.Hour)

	h := NewAuthHandler(nil, nil, mockOIDC, jwtManager, nil, nil, &mocks.MockTransactor{}, "http://localhost:3000", false)

	// Setup expectations
	authURL := "https://idp.com/auth?state=xyz"
	mockOIDC.On("GetAuthURL", mock.AnythingOfType("string")).Return(authURL)

	req, _ := http.NewRequest("GET", "/auth/oidc/login", nil)
	rr := httptest.NewRecorder()

	h.OIDCLogin(rr, req)

	assert.Equal(t, http.StatusTemporaryRedirect, rr.Code)
	assert.Equal(t, authURL, rr.Header().Get("Location"))
	assert.NotEmpty(t, rr.Result().Cookies())

	// Verify "oauth_state" cookie
	foundState := false
	for _, cookie := range rr.Result().Cookies() {
		if cookie.Name == "oauth_state" {
			foundState = true
			break
		}
	}
	assert.True(t, foundState, "should have oauth_state cookie")
}

func TestAuthHandler_OIDCCallback(t *testing.T) {
	mockUserRepo := &mocks.MockUserRepository{}
	mockOrgRepo := &mocks.MockOrganizationRepository{}
	mockOIDC := new(MockOAuthProvider)
	jwtManager := auth.NewJWTManager("secret", time.Hour)

	h := NewAuthHandler(nil, nil, mockOIDC, jwtManager, mockUserRepo, mockOrgRepo, &mocks.MockTransactor{}, "http://localhost:3000", false)

	t.Run("Success - Existing User", func(t *testing.T) {
		// Mock OIDC responses
		token := &oauth2.Token{AccessToken: "access-token"}
		mockOIDC.On("ExchangeCode", mock.Anything, "auth-code").Return(token, nil)

		userInfo := &auth.OAuthUserInfo{
			ID:    "oidc-user-123",
			Email: "test@example.com",
			Name:  "Test User",
		}
		mockOIDC.On("GetUserInfo", mock.Anything, token).Return(userInfo, nil)
		mockOIDC.On("Name").Return("oidc")

		// Mock DB responses
		existingUser := &domain.User{
			ID:    uuid.New(),
			Email: "test@example.com",
		}
		mockUserRepo.GetByProviderFunc = func(ctx context.Context, provider, providerID string) (*domain.User, error) {
			if provider == "oidc" && providerID == "oidc-user-123" {
				return existingUser, nil
			}
			return nil, domain.ErrNotFound
		}
		mockUserRepo.UpdateLastLoginFunc = func(ctx context.Context, id uuid.UUID) error {
			return nil
		}

		req, _ := http.NewRequest("GET", "/auth/oidc/callback?code=auth-code&state=valid-state", nil)
		req.AddCookie(&http.Cookie{Name: "oauth_state", Value: "valid-state"})
		rr := httptest.NewRecorder()

		h.OIDCCallback(rr, req)

		assert.Equal(t, http.StatusTemporaryRedirect, rr.Code)
		assert.Equal(t, "http://localhost:3000/auth/callback", rr.Header().Get("Location"))

		foundToken := false
		for _, cookie := range rr.Result().Cookies() {
			if cookie.Name == "token" {
				foundToken = true
				assert.True(t, cookie.HttpOnly)
				assert.NotEmpty(t, cookie.Value)
				break
			}
		}
		assert.True(t, foundToken, "should have token cookie")
	})

	t.Run("Success - New User", func(t *testing.T) {
		// Placeholder for new user test
		// In a real scenario we'd assert similar things as above but with no existing user in repo
	})
}
