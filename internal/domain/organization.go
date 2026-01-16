package domain

import (
	"errors"
	"regexp"
	"time"

	"github.com/google/uuid"
)

// OrganizationRole represents a user's role in an organization
type OrganizationRole string

const (
	OrgRoleOwner  OrganizationRole = "owner"
	OrgRoleAdmin  OrganizationRole = "admin"
	OrgRoleMember OrganizationRole = "member"
)

// Organization represents a top-level tenant entity
type Organization struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	Slug       string    `json:"slug"`
	IsPersonal bool      `json:"isPersonal"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// OrganizationMember represents a user's membership in an organization with a specific role
type OrganizationMember struct {
	ID             uuid.UUID        `json:"id"`
	OrganizationID uuid.UUID        `json:"organizationId"`
	UserID         uuid.UUID        `json:"userId"`
	Role           OrganizationRole `json:"role"`
	CreatedAt      time.Time        `json:"createdAt"`

	// Joined fields (optional, populated when fetching with joins)
	User         *User         `json:"user,omitempty"`
	Organization *Organization `json:"organization,omitempty"`
}

// CreateOrganizationInput represents the input for creating an organization
type CreateOrganizationInput struct {
	Name       string `json:"name"`
	Slug       string `json:"slug"`
	IsPersonal bool   `json:"isPersonal"`
}

// UpdateOrganizationInput represents the input for updating an organization
type UpdateOrganizationInput struct {
	Name *string `json:"name,omitempty"`
	Slug *string `json:"slug,omitempty"`
}

// AddOrganizationMemberInput represents the input for adding a member to an organization
type AddOrganizationMemberInput struct {
	UserID uuid.UUID        `json:"userId"`
	Role   OrganizationRole `json:"role"`
}

// Validate validates create organization input
func (c CreateOrganizationInput) Validate() error {
	if c.Name == "" {
		return errors.New("organization name is required")
	}
	if len(c.Name) > 255 {
		return errors.New("organization name must be 255 characters or less")
	}
	if c.Slug == "" {
		return errors.New("organization slug is required")
	}
	if !isValidSlug(c.Slug) {
		return errors.New("organization slug must contain only lowercase letters, numbers, and hyphens")
	}
	if len(c.Slug) > 100 {
		return errors.New("organization slug must be 100 characters or less")
	}
	return nil
}

// isValidSlug validates that a slug contains only valid characters
func isValidSlug(slug string) bool {
	slugRegex := regexp.MustCompile(`^[a-z0-9-]+$`)
	return slugRegex.MatchString(slug)
}
