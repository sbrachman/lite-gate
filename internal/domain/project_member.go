package domain

import (
	"time"

	"github.com/google/uuid"
)

// ProjectRole represents a user's role in a project
type ProjectRole string

const (
	ProjectRoleAdmin  ProjectRole = "admin"
	ProjectRoleEditor ProjectRole = "editor"
	ProjectRoleViewer ProjectRole = "viewer"
)

// ProjectMember represents a user's explicit membership in a project with a specific role
type ProjectMember struct {
	ID        uuid.UUID   `json:"id"`
	ProjectID uuid.UUID   `json:"projectId"`
	UserID    uuid.UUID   `json:"userId"`
	Role      ProjectRole `json:"role"`
	CreatedAt time.Time   `json:"createdAt"`

	// Joined fields (optional, populated when fetching with joins)
	User    *User    `json:"user,omitempty"`
	Project *Project `json:"project,omitempty"`
}

// AddProjectMemberInput represents the input for adding a member to a project
type AddProjectMemberInput struct {
	UserID uuid.UUID   `json:"userId"`
	Role   ProjectRole `json:"role"`
}
