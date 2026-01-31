package domain

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/google/uuid"
)

// Environment represents a deployment environment (production, staging, etc.)
type Environment struct {
	ID        uuid.UUID `json:"id"`
	ProjectID uuid.UUID `json:"projectId"`
	Key       string    `json:"key"`
	Name      string    `json:"name"`
	Color     string    `json:"color"`
	SDKKey    string    `json:"sdkKey"`    // Hashed SDK key (always shown as masked)
	ClientKey string    `json:"clientKey"` // Hashed client key (always shown as masked)
	CreatedAt time.Time `json:"createdAt"`

	// RawSDKKey and RawClientKey are only populated on creation or rotation.
	// They should only be shown to the user once.
	RawSDKKey    string `json:"rawSdkKey,omitempty"`
	RawClientKey string `json:"rawClientKey,omitempty"`
}

// CreateEnvironmentInput represents input for creating an environment
type CreateEnvironmentInput struct {
	ProjectID uuid.UUID `json:"-"`
	Key       string    `json:"key"`
	Name      string    `json:"name"`
	Color     string    `json:"color"`
}

// UpdateEnvironmentInput represents input for updating an environment
type UpdateEnvironmentInput struct {
	Name  *string `json:"name,omitempty"`
	Color *string `json:"color,omitempty"`
}

// Validate validates the create input
func (c CreateEnvironmentInput) Validate() error {
	if c.Name == "" {
		return ErrNameRequired
	}
	if c.Key == "" {
		return ErrKeyRequired
	}
	if !isValidKey(c.Key) {
		return ErrInvalidKey
	}
	return nil
}

// SDKKeyPair represents a raw key and its hash.
// The raw key should only be shown once to the user.
type SDKKeyPair struct {
	Raw    string // The original key (show only once)
	Hashed string // SHA-256 hash of the key (stored in database)
}

// HashSDKKey creates a SHA-256 hash of an SDK key.
// Used for secure storage and lookup of SDK keys.
func HashSDKKey(key string) string {
	hash := sha256.Sum256([]byte(key))
	return hex.EncodeToString(hash[:])
}

// GenerateSDKKey generates a new SDK key (Server Secret).
// Returns both the raw key (to show to user once) and the hash (to store).
func GenerateSDKKey(envKey string) (SDKKeyPair, error) {
	bytes := make([]byte, 24)
	if _, err := rand.Read(bytes); err != nil {
		return SDKKeyPair{}, err
	}
	rawKey := "sdk_" + envKey + "_" + hex.EncodeToString(bytes)
	return SDKKeyPair{
		Raw:    rawKey,
		Hashed: HashSDKKey(rawKey),
	}, nil
}

// GenerateClientKey generates a new client-side publishable key.
// Returns both the raw key (to show to user once) and the hash (to store).
func GenerateClientKey(envKey string) (SDKKeyPair, error) {
	bytes := make([]byte, 24)
	if _, err := rand.Read(bytes); err != nil {
		return SDKKeyPair{}, err
	}
	rawKey := "pk_" + envKey + "_" + hex.EncodeToString(bytes)
	return SDKKeyPair{
		Raw:    rawKey,
		Hashed: HashSDKKey(rawKey),
	}, nil
}

// DefaultEnvironments returns the default environments for a new project
func DefaultEnvironments(projectID uuid.UUID) []CreateEnvironmentInput {
	return []CreateEnvironmentInput{
		{
			ProjectID: projectID,
			Key:       "development",
			Name:      "Development",
			Color:     "#10B981", // green
		},
		{
			ProjectID: projectID,
			Key:       "staging",
			Name:      "Staging",
			Color:     "#F59E0B", // amber
		},
		{
			ProjectID: projectID,
			Key:       "production",
			Name:      "Production",
			Color:     "#EF4444", // red
		},
	}
}
