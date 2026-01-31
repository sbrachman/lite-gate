package auth

import (
	"errors"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token has expired")
	ErrRevokedToken = errors.New("token has been revoked")
)

// Claims represents the JWT claims
type Claims struct {
	UserID uuid.UUID `json:"userId"`
	Email  string    `json:"email"`
	jwt.RegisteredClaims
}

// tokenBlacklist tracks revoked tokens until they expire
type tokenBlacklist struct {
	mu      sync.RWMutex
	entries map[string]time.Time // JTI -> expiration time
}

var blacklist = &tokenBlacklist{
	entries: make(map[string]time.Time),
}

// isRevoked checks if a token JTI is in the blacklist
func (b *tokenBlacklist) isRevoked(jti string) bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	_, exists := b.entries[jti]
	return exists
}

// revoke adds a token JTI to the blacklist
func (b *tokenBlacklist) revoke(jti string, expiry time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.entries[jti] = expiry
}

// cleanup removes expired entries from the blacklist
func (b *tokenBlacklist) cleanup() {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	for jti, expiry := range b.entries {
		if now.After(expiry) {
			delete(b.entries, jti)
		}
	}
}

// JWTManager handles JWT operations
type JWTManager struct {
	secret     []byte
	expiration time.Duration
}

// NewJWTManager creates a new JWT manager
func NewJWTManager(secret string, expiration time.Duration) *JWTManager {
	return &JWTManager{
		secret:     []byte(secret),
		expiration: expiration,
	}
}

// GenerateToken creates a new JWT token for a user
func (m *JWTManager) GenerateToken(userID uuid.UUID, email string) (string, error) {
	now := time.Now()
	jti := uuid.New().String() // Unique token ID for revocation support

	claims := Claims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti, // Add JTI for revocation tracking
			ExpiresAt: jwt.NewNumericDate(now.Add(m.expiration)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "litegate",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secret)
}

// ValidateToken validates a JWT token and returns the claims
func (m *JWTManager) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return m.secret, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	// Check if token has been revoked
	if claims.ID != "" && blacklist.isRevoked(claims.ID) {
		return nil, ErrRevokedToken
	}

	return claims, nil
}

// RevokeToken adds a token to the blacklist
func (m *JWTManager) RevokeToken(tokenString string) error {
	claims, err := m.ValidateToken(tokenString)
	if err != nil {
		// If it's already expired, no need to revoke
		if errors.Is(err, ErrExpiredToken) {
			return nil
		}
		return err
	}

	if claims.ID != "" && claims.ExpiresAt != nil {
		blacklist.revoke(claims.ID, claims.ExpiresAt.Time)
	}

	return nil
}

// RevokeAllUserTokens can be implemented by storing issued_at threshold per user
// For now, this is a placeholder that would require database storage
func (m *JWTManager) RevokeAllUserTokens(userID uuid.UUID) {
	// This would typically store a "tokens_revoked_before" timestamp in the database
	// and check it during validation. For now, individual token revocation is supported.
}

// StartBlacklistCleanup starts a goroutine to periodically clean expired entries
func (m *JWTManager) StartBlacklistCleanup(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for range ticker.C {
			blacklist.cleanup()
		}
	}()
}
