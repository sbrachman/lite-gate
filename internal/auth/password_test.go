package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHashPassword(t *testing.T) {
	t.Run("Hash password successfully", func(t *testing.T) {
		password := "securePassword123!"
		hash, err := HashPassword(password)

		require.NoError(t, err)
		assert.NotEmpty(t, hash)
		assert.NotEqual(t, password, hash)
	})

	t.Run("Same password produces different hashes", func(t *testing.T) {
		password := "samePassword"

		hash1, err := HashPassword(password)
		require.NoError(t, err)

		hash2, err := HashPassword(password)
		require.NoError(t, err)

		// Bcrypt includes random salt, so hashes should differ
		assert.NotEqual(t, hash1, hash2)
	})

	t.Run("Empty password", func(t *testing.T) {
		hash, err := HashPassword("")
		require.NoError(t, err)
		assert.NotEmpty(t, hash)
	})
}

func TestCheckPassword(t *testing.T) {
	password := "testPassword123"
	hash, err := HashPassword(password)
	require.NoError(t, err)

	t.Run("Correct password", func(t *testing.T) {
		result := CheckPassword(password, hash)
		assert.True(t, result)
	})

	t.Run("Wrong password", func(t *testing.T) {
		result := CheckPassword("wrongPassword", hash)
		assert.False(t, result)
	})

	t.Run("Empty password against hash", func(t *testing.T) {
		result := CheckPassword("", hash)
		assert.False(t, result)
	})

	t.Run("Password against invalid hash", func(t *testing.T) {
		result := CheckPassword(password, "not-a-valid-hash")
		assert.False(t, result)
	})

	t.Run("Password against empty hash", func(t *testing.T) {
		result := CheckPassword(password, "")
		assert.False(t, result)
	})
}

func TestPasswordRoundTrip(t *testing.T) {
	testCases := []struct {
		name     string
		password string
	}{
		{"Simple password", "password"},
		{"Complex password", "P@ssw0rd!#$%^&*()"},
		{"Unicode password", "пароль密码🔐"},
		{"Long password", "verylongpasswordthatcontainsmanymanycharacters1234567890"},
		{"Short password", "ab"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			hash, err := HashPassword(tc.password)
			require.NoError(t, err)

			// Correct password should verify
			assert.True(t, CheckPassword(tc.password, hash))

			// Wrong password should not verify
			assert.False(t, CheckPassword(tc.password+"x", hash))
		})
	}
}
