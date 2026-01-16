package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
)

// PermissionRepository implements the PermissionRepository interface
type PermissionRepository struct {
	db *DB
}

// NewPermissionRepository creates a new permission repository
func NewPermissionRepository(db *DB) *PermissionRepository {
	return &PermissionRepository{db: db}
}

// GetUserPermissions gets a user's permissions for a specific organization and optionally a project
func (r *PermissionRepository) GetUserPermissions(ctx context.Context, userID, orgID uuid.UUID, projectID *uuid.UUID) (*domain.UserPermissions, error) {
	perms := &domain.UserPermissions{
		UserID:         userID,
		OrganizationID: orgID,
	}

	// Get organization role
	var orgRole domain.OrganizationRole
	err := r.db.Pool.QueryRow(ctx, `
		SELECT role FROM organization_members
		WHERE organization_id = $1 AND user_id = $2
	`, orgID, userID).Scan(&orgRole)

	if err == nil {
		perms.OrgRole = &orgRole
	}

	// Get project role if projectID provided
	if projectID != nil {
		perms.ProjectID = projectID

		var projRole domain.ProjectRole
		err := r.db.Pool.QueryRow(ctx, `
			SELECT role FROM project_members
			WHERE project_id = $1 AND user_id = $2
		`, *projectID, userID).Scan(&projRole)

		if err == nil {
			perms.ProjectRole = &projRole
		}
	}

	return perms, nil
}

// CanAccessOrganization checks if a user can access an organization
func (r *PermissionRepository) CanAccessOrganization(ctx context.Context, userID, orgID uuid.UUID) (bool, error) {
	var exists bool
	err := r.db.Pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM organization_members
			WHERE organization_id = $1 AND user_id = $2
		)
	`, orgID, userID).Scan(&exists)

	return exists, err
}

// CanAccessProject checks if a user can access a project
// Users can access a project if:
// 1. They are an admin or owner of the organization, OR
// 2. They have explicit project membership
func (r *PermissionRepository) CanAccessProject(ctx context.Context, userID, projectID uuid.UUID) (bool, error) {
	var exists bool
	err := r.db.Pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM projects p
			INNER JOIN organization_members om ON p.organization_id = om.organization_id
			WHERE p.id = $1 AND om.user_id = $2
			AND (om.role IN ('owner', 'admin')
				 OR EXISTS(SELECT 1 FROM project_members pm
							WHERE pm.project_id = p.id AND pm.user_id = $2))
		)
	`, projectID, userID).Scan(&exists)

	return exists, err
}
