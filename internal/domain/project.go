package domain

import (
	"time"

	"github.com/google/uuid"
)

// Project represents a project that contains feature flags
type Project struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organizationId"`
	Name           string    `json:"name"`
	Key            string    `json:"key"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// CreateProjectInput represents input for creating a project
type CreateProjectInput struct {
	Name           string    `json:"name"`
	Key            string    `json:"key"`
	OrganizationID uuid.UUID `json:"organizationId"`
}

// UpdateProjectInput represents input for updating a project
type UpdateProjectInput struct {
	Name *string `json:"name,omitempty"`
	Key  *string `json:"key,omitempty"`
}

// Validate validates the create input
func (c CreateProjectInput) Validate() error {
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
