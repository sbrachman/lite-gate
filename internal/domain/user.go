package domain

import (
	"errors"
	"regexp"
	"time"

	"github.com/google/uuid"
)

// User represents an authenticated user (for management)
type User struct {
	ID           uuid.UUID  `json:"id"`
	Email        string     `json:"email"`
	Name         string     `json:"name"`
	AvatarURL    string     `json:"avatarUrl"`
	Provider     *string    `json:"provider,omitempty"` // "google", "github", "email"
	ProviderID   *string    `json:"-"`
	PasswordHash *string    `json:"-"` // Only used for email/password auth, never exposed in JSON
	CreatedAt    time.Time  `json:"createdAt"`
	LastLoginAt  *time.Time `json:"lastLoginAt,omitempty"`
}

// CreateUserInput represents input for creating a user
type CreateUserInput struct {
	Email      string
	Name       string
	AvatarURL  string
	Provider   *string
	ProviderID *string
}

// UpdateUserInput represents input for updating a user
type UpdateUserInput struct {
	Name      *string `json:"name,omitempty"`
	AvatarURL *string `json:"avatarUrl,omitempty"`
}

// RegisterInput represents input for email/password registration
type RegisterInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

// LoginInput represents input for email/password login
type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Validate validates registration input
func (r RegisterInput) Validate() error {
	if r.Email == "" {
		return errors.New("email is required")
	}
	if !isValidEmail(r.Email) {
		return errors.New("invalid email format")
	}
	if r.Password == "" {
		return errors.New("password is required")
	}
	if len(r.Password) < 8 {
		return errors.New("password must be at least 8 characters")
	}
	if r.Name == "" {
		return errors.New("name is required")
	}
	return nil
}

// isValidEmail validates email format using a simple regex
func isValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}
