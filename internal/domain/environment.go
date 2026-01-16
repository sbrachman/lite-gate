package domain

import (
	"crypto/rand"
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
	SDKKey    string    `json:"sdkKey"`
	ClientKey string    `json:"clientKey"`
	CreatedAt time.Time `json:"createdAt"`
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

// GenerateSDKKey generates a new SDK key (Server Secret)
func GenerateSDKKey(envKey string) string {
	bytes := make([]byte, 24)
	_, _ = rand.Read(bytes)
	return "sdk_" + envKey + "_" + hex.EncodeToString(bytes)
}

// GenerateClientKey generates a new client-side publishable key
func GenerateClientKey(envKey string) string {
	bytes := make([]byte, 24)
	_, _ = rand.Read(bytes)
	return "pk_" + envKey + "_" + hex.EncodeToString(bytes)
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
