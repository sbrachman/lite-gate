package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJWTManager_GenerateAndValidate(t *testing.T) {
	manager := NewJWTManager("test-secret", time.Hour)
	userID := uuid.New()
	email := "user@example.com"

	t.Run("Generate and validate token", func(t *testing.T) {
		token, err := manager.GenerateToken(userID, email)
		require.NoError(t, err)
		assert.NotEmpty(t, token)

		claims, err := manager.ValidateToken(token)
		require.NoError(t, err)
		assert.Equal(t, userID, claims.UserID)
		assert.Equal(t, email, claims.Email)
		assert.Equal(t, "litegate", claims.Issuer)
	})

	t.Run("Multiple tokens for same user are all valid", func(t *testing.T) {
		token1, err := manager.GenerateToken(userID, email)
		require.NoError(t, err)

		token2, err := manager.GenerateToken(userID, email)
		require.NoError(t, err)

		// Both tokens should be valid
		claims1, err := manager.ValidateToken(token1)
		require.NoError(t, err)

		claims2, err := manager.ValidateToken(token2)
		require.NoError(t, err)

		// Both should have same user data
		assert.Equal(t, claims1.UserID, claims2.UserID)
		assert.Equal(t, claims1.Email, claims2.Email)
	})
}

func TestJWTManager_ExpiredToken(t *testing.T) {
	// Create manager with very short expiration
	manager := NewJWTManager("test-secret", time.Millisecond)
	userID := uuid.New()

	token, err := manager.GenerateToken(userID, "user@example.com")
	require.NoError(t, err)

	// Wait for token to expire
	time.Sleep(time.Millisecond * 10)

	claims, err := manager.ValidateToken(token)
	assert.Error(t, err)
	assert.Nil(t, claims)
	assert.ErrorIs(t, err, ErrExpiredToken)
}

func TestJWTManager_InvalidToken(t *testing.T) {
	manager := NewJWTManager("test-secret", time.Hour)

	testCases := []struct {
		name  string
		token string
	}{
		{"Empty token", ""},
		{"Random string", "not-a-valid-token"},
		{"Malformed JWT", "header.payload.signature"},
		{"Valid format but invalid content", "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			claims, err := manager.ValidateToken(tc.token)
			assert.Error(t, err)
			assert.Nil(t, claims)
			assert.ErrorIs(t, err, ErrInvalidToken)
		})
	}
}

func TestJWTManager_WrongSecret(t *testing.T) {
	manager1 := NewJWTManager("secret-1", time.Hour)
	manager2 := NewJWTManager("secret-2", time.Hour)
	userID := uuid.New()

	// Generate token with first manager
	token, err := manager1.GenerateToken(userID, "user@example.com")
	require.NoError(t, err)

	// Try to validate with second manager (different secret)
	claims, err := manager2.ValidateToken(token)
	assert.Error(t, err)
	assert.Nil(t, claims)
	assert.ErrorIs(t, err, ErrInvalidToken)
}

func TestJWTManager_Claims(t *testing.T) {
	manager := NewJWTManager("test-secret", time.Hour*24)
	userID := uuid.New()
	email := "admin@example.com"

	token, err := manager.GenerateToken(userID, email)
	require.NoError(t, err)

	claims, err := manager.ValidateToken(token)
	require.NoError(t, err)

	// Verify all claims
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, email, claims.Email)
	assert.Equal(t, "litegate", claims.Issuer)
	assert.NotNil(t, claims.IssuedAt)
	assert.NotNil(t, claims.ExpiresAt)
	assert.NotNil(t, claims.NotBefore)

	// Expiration should be in the future
	assert.True(t, claims.ExpiresAt.Time.After(time.Now()))
}
