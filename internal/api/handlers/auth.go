package handlers

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"strings"
	"time"

	"github.com/litegate/lite-gate/internal/api/middleware"
	"github.com/litegate/lite-gate/internal/api/response"
	"github.com/litegate/lite-gate/internal/auth"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/logger"
	"github.com/litegate/lite-gate/internal/repository"
)

type AuthHandler struct {
	googleProvider *auth.GoogleProvider
	githubProvider *auth.GitHubProvider
	oidcProvider   auth.OAuthProvider
	jwtManager     *auth.JWTManager
	userRepo       repository.UserRepository
	orgRepo        repository.OrganizationRepository
	transactor     repository.Transactor
	frontendURL    string
	isProduction   bool
}

func NewAuthHandler(
	googleProvider *auth.GoogleProvider,
	githubProvider *auth.GitHubProvider,
	oidcProvider auth.OAuthProvider,
	jwtManager *auth.JWTManager,
	userRepo repository.UserRepository,
	orgRepo repository.OrganizationRepository,
	transactor repository.Transactor,
	frontendURL string,
	isProduction bool,
) *AuthHandler {
	return &AuthHandler{
		googleProvider: googleProvider,
		githubProvider: githubProvider,
		oidcProvider:   oidcProvider,
		jwtManager:     jwtManager,
		userRepo:       userRepo,
		orgRepo:        orgRepo,
		transactor:     transactor,
		frontendURL:    frontendURL,
		isProduction:   isProduction,
	}
}

func (h *AuthHandler) GoogleLogin(w http.ResponseWriter, r *http.Request) {
	state := generateState()
	http.SetCookie(w, &http.Cookie{
		Name:     "oauth_state",
		Value:    state,
		Path:     "/",
		MaxAge:   300,
		HttpOnly: true,
		Secure:   h.isProduction,
		SameSite: http.SameSiteStrictMode,
	})
	http.Redirect(w, r, h.googleProvider.GetAuthURL(state), http.StatusTemporaryRedirect)
}

func (h *AuthHandler) GoogleCallback(w http.ResponseWriter, r *http.Request) {
	h.handleCallback(w, r, h.googleProvider)
}

func (h *AuthHandler) GitHubLogin(w http.ResponseWriter, r *http.Request) {
	state := generateState()
	http.SetCookie(w, &http.Cookie{
		Name:     "oauth_state",
		Value:    state,
		Path:     "/",
		MaxAge:   300,
		HttpOnly: true,
		Secure:   h.isProduction,
		SameSite: http.SameSiteStrictMode,
	})
	http.Redirect(w, r, h.githubProvider.GetAuthURL(state), http.StatusTemporaryRedirect)
}

func (h *AuthHandler) GitHubCallback(w http.ResponseWriter, r *http.Request) {
	h.handleCallback(w, r, h.githubProvider)
}

func (h *AuthHandler) OIDCLogin(w http.ResponseWriter, r *http.Request) {
	if h.oidcProvider == nil {
		http.Error(w, "OIDC not configured", http.StatusNotImplemented)
		return
	}
	state := generateState()
	http.SetCookie(w, &http.Cookie{
		Name:     "oauth_state",
		Value:    state,
		Path:     "/",
		MaxAge:   300,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, h.oidcProvider.GetAuthURL(state), http.StatusTemporaryRedirect)
}

func (h *AuthHandler) OIDCCallback(w http.ResponseWriter, r *http.Request) {
	if h.oidcProvider == nil {
		http.Error(w, "OIDC not configured", http.StatusNotImplemented)
		return
	}
	h.handleCallback(w, r, h.oidcProvider)
}

func (h *AuthHandler) handleCallback(w http.ResponseWriter, r *http.Request, provider auth.OAuthProvider) {
	// Verify state
	cookie, err := r.Cookie("oauth_state")
	if err != nil {
		http.Error(w, "Missing state cookie", http.StatusBadRequest)
		return
	}

	if r.URL.Query().Get("state") != cookie.Value {
		http.Error(w, "Invalid state", http.StatusBadRequest)
		return
	}

	// Exchange code for token
	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "Missing code", http.StatusBadRequest)
		return
	}

	token, err := provider.ExchangeCode(r.Context(), code)
	if err != nil {
		http.Error(w, "Failed to exchange code", http.StatusInternalServerError)
		return
	}

	// Get user info from provider
	userInfo, err := provider.GetUserInfo(r.Context(), token)
	if err != nil {
		http.Error(w, "Failed to get user info", http.StatusInternalServerError)
		return
	}

	// Find or create user
	user, err := h.userRepo.GetByProvider(r.Context(), provider.Name(), userInfo.ID)
	if err != nil {
		if err == domain.ErrNotFound {
			// Create new user
			providerName := provider.Name()
			providerID := userInfo.ID
			user, err = h.userRepo.Create(r.Context(), domain.CreateUserInput{
				Email:      userInfo.Email,
				Name:       userInfo.Name,
				AvatarURL:  userInfo.AvatarURL,
				Provider:   &providerName,
				ProviderID: &providerID,
			})
			if err != nil {
				http.Error(w, "Failed to create user", http.StatusInternalServerError)
				return
			}

			// Auto-create personal organization for new OAuth user
			orgSlug := "personal-" + strings.ReplaceAll(user.ID.String(), "-", "")[:16]
			org, err := h.orgRepo.Create(r.Context(), domain.CreateOrganizationInput{
				Name:       user.Name + "'s Organization",
				Slug:       orgSlug,
				IsPersonal: true,
			})
			if err == nil {
				// Add user as owner
				h.orgRepo.AddMember(r.Context(), org.ID, domain.AddOrganizationMemberInput{
					UserID: user.ID,
					Role:   domain.OrgRoleOwner,
				})
			} else {
				logger.Warn("Failed to create personal org for OAuth user", "userID", user.ID, "error", err)
			}
		} else {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
	}

	// Update last login
	h.userRepo.UpdateLastLogin(r.Context(), user.ID)

	// Generate JWT
	jwtToken, err := h.jwtManager.GenerateToken(user.ID, user.Email)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	// Set cookie and redirect to frontend
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    jwtToken,
		Path:     "/",
		MaxAge:   86400 * 7, // 7 days
		HttpOnly: true,
		Secure:   h.isProduction,
		SameSite: http.SameSiteStrictMode,
	})

	// Redirect to frontend with token
	http.Redirect(w, r, h.frontendURL+"?token="+jwtToken, http.StatusTemporaryRedirect)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.isProduction,
		SameSite: http.SameSiteStrictMode,
	})
	response.JSON(w, http.StatusOK, map[string]string{"message": "Logged out"})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, domain.ErrUnauthorized)
		return
	}

	user, err := h.userRepo.GetByID(r.Context(), userID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, user)
}

func generateState() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}

// RefreshToken refreshes the JWT token
func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, domain.ErrUnauthorized)
		return
	}

	user, err := h.userRepo.GetByID(r.Context(), userID)
	if err != nil {
		response.Error(w, err)
		return
	}

	jwtToken, err := h.jwtManager.GenerateToken(user.ID, user.Email)
	if err != nil {
		response.Error(w, err)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    jwtToken,
		Path:     "/",
		MaxAge:   86400 * 7,
		HttpOnly: true,
		Secure:   h.isProduction,
		SameSite: http.SameSiteStrictMode,
		Expires:  time.Now().Add(7 * 24 * time.Hour),
	})

	response.JSON(w, http.StatusOK, map[string]string{"token": jwtToken})
}

// Register handles email/password registration
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var input domain.RegisterInput
	if err := response.DecodeJSON(r, &input); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	if err := input.Validate(); err != nil {
		response.Error(w, err)
		return
	}

	// Check if email already exists
	existingUser, err := h.userRepo.GetByEmail(r.Context(), input.Email)
	if err != nil && err != domain.ErrNotFound {
		response.Error(w, err)
		return
	}
	if existingUser != nil {
		response.Error(w, domain.ErrEmailAlreadyExists)
		return
	}

	// Hash password
	passwordHash, err := auth.HashPassword(input.Password)
	if err != nil {
		response.Error(w, err)
		return
	}

	var user *domain.User
	var token string

	err = h.transactor.Transaction(r.Context(), func(tx repository.DBExecutor) error {
		txUserRepo := h.userRepo.WithTransaction(tx)
		txOrgRepo := h.orgRepo.WithTransaction(tx)

		// Create user
		var createErr error
		user, createErr = txUserRepo.CreateWithPassword(r.Context(), input.Email, input.Name, passwordHash)
		if createErr != nil {
			return createErr
		}

		// Auto-create personal organization
		orgSlug := "personal-" + strings.ReplaceAll(user.ID.String(), "-", "")[:16]
		org, createErr := txOrgRepo.Create(r.Context(), domain.CreateOrganizationInput{
			Name:       input.Name + "'s Organization",
			Slug:       orgSlug,
			IsPersonal: true,
		})
		if createErr != nil {
			logger.Error("Failed to create personal org for user", "userID", user.ID, "error", createErr)
			return createErr
		}

		// Add user as owner
		_, createErr = txOrgRepo.AddMember(r.Context(), org.ID, domain.AddOrganizationMemberInput{
			UserID: user.ID,
			Role:   domain.OrgRoleOwner,
		})
		if createErr != nil {
			logger.Error("Failed to add user as org owner", "error", createErr)
			return createErr
		}

		// Generate JWT (inside TX is fine, but usually done after.
		// Here token generation doesn't touch DB so it's safe)
		var tokenErr error
		token, tokenErr = h.jwtManager.GenerateToken(user.ID, user.Email)
		if tokenErr != nil {
			return tokenErr
		}

		return nil
	})

	if err != nil {
		response.Error(w, err)
		return
	}

	// Set cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    token,
		Path:     "/",
		MaxAge:   86400 * 7,
		HttpOnly: true,
		Secure:   h.isProduction,
		SameSite: http.SameSiteStrictMode,
	})

	response.JSON(w, http.StatusCreated, map[string]interface{}{
		"token": token,
		"user":  user,
	})
}

// Login handles email/password login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input domain.LoginInput
	if err := response.DecodeJSON(r, &input); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	// Get user with password
	user, err := h.userRepo.GetByEmailWithPassword(r.Context(), input.Email)
	if err != nil {
		if err == domain.ErrNotFound {
			response.Error(w, domain.ErrInvalidCredentials)
			return
		}
		response.Error(w, err)
		return
	}

	// Check if user has password (might be OAuth-only)
	if user.PasswordHash == nil {
		response.Error(w, domain.ErrInvalidCredentials)
		return
	}

	// Verify password
	if !auth.CheckPassword(input.Password, *user.PasswordHash) {
		response.Error(w, domain.ErrInvalidCredentials)
		return
	}

	// Update last login
	h.userRepo.UpdateLastLogin(r.Context(), user.ID)

	// Generate JWT
	token, err := h.jwtManager.GenerateToken(user.ID, user.Email)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Set cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    token,
		Path:     "/",
		MaxAge:   86400 * 7,
		HttpOnly: true,
		Secure:   h.isProduction,
		SameSite: http.SameSiteStrictMode,
	})

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"token": token,
		"user":  user,
	})
}
