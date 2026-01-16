package domain

import "github.com/google/uuid"

// Permission represents an action a user can perform
type Permission string

const (
	// Organization permissions
	PermOrgView          Permission = "org:view"
	PermOrgEdit          Permission = "org:edit"
	PermOrgDelete        Permission = "org:delete"
	PermOrgManageMembers Permission = "org:manage_members"

	// Project permissions
	PermProjectView          Permission = "project:view"
	PermProjectEdit          Permission = "project:edit"
	PermProjectDelete        Permission = "project:delete"
	PermProjectManageMembers Permission = "project:manage_members"

	// Flag permissions
	PermFlagView   Permission = "flag:view"
	PermFlagEdit   Permission = "flag:edit"
	PermFlagDelete Permission = "flag:delete"
	PermFlagToggle Permission = "flag:toggle"
)

// UserPermissions contains all permissions for a user in a specific context
type UserPermissions struct {
	UserID         uuid.UUID
	OrganizationID uuid.UUID
	OrgRole        *OrganizationRole
	ProjectID      *uuid.UUID
	ProjectRole    *ProjectRole
}

// HasPermission checks if user has a specific permission
// Org owners/admins have all permissions
// Project roles provide granular control
func (up *UserPermissions) HasPermission(perm Permission) bool {
	// Organization owners/admins have all permissions
	if up.OrgRole != nil {
		if *up.OrgRole == OrgRoleOwner || *up.OrgRole == OrgRoleAdmin {
			return true
		}
	}

	// Check project-specific permissions
	if up.ProjectRole != nil {
		switch perm {
		case PermProjectView, PermFlagView:
			// All project members can view
			return true
		case PermProjectEdit, PermFlagEdit, PermFlagToggle:
			// Editor and Admin can edit
			return *up.ProjectRole == ProjectRoleAdmin || *up.ProjectRole == ProjectRoleEditor
		case PermProjectDelete, PermFlagDelete, PermProjectManageMembers:
			// Only Admin can delete or manage members
			return *up.ProjectRole == ProjectRoleAdmin
		}
	}

	// Organization members can view org
	if up.OrgRole != nil && perm == PermOrgView {
		return true
	}

	return false
}

// CanAccessOrganization checks if user is a member of the organization
func (up *UserPermissions) CanAccessOrganization() bool {
	return up.OrgRole != nil
}

// CanAccessProject checks if user can access a project
// Organization admins/owners can access all projects in their org
// Otherwise requires explicit project membership
func (up *UserPermissions) CanAccessProject() bool {
	// Org admins/owners can access all projects
	if up.OrgRole != nil && (*up.OrgRole == OrgRoleOwner || *up.OrgRole == OrgRoleAdmin) {
		return true
	}
	// Explicit project membership
	return up.ProjectRole != nil
}

// IsOrgAdmin checks if user has admin or owner role in organization
func (up *UserPermissions) IsOrgAdmin() bool {
	return up.OrgRole != nil && (*up.OrgRole == OrgRoleOwner || *up.OrgRole == OrgRoleAdmin)
}

// IsProjectAdmin checks if user has admin role in project
func (up *UserPermissions) IsProjectAdmin() bool {
	return up.ProjectRole != nil && *up.ProjectRole == ProjectRoleAdmin
}
