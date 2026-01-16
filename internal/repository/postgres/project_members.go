package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/litegate/lite-gate/internal/domain"
)

// ProjectMemberRepository implements the ProjectMemberRepository interface
type ProjectMemberRepository struct {
	db *DB
}

// NewProjectMemberRepository creates a new project member repository
func NewProjectMemberRepository(db *DB) *ProjectMemberRepository {
	return &ProjectMemberRepository{db: db}
}

// AddMember adds a member to a project
func (r *ProjectMemberRepository) AddMember(ctx context.Context, projectID uuid.UUID, input domain.AddProjectMemberInput) (*domain.ProjectMember, error) {
	var member domain.ProjectMember
	err := r.db.Pool.QueryRow(ctx, `
		INSERT INTO project_members (project_id, user_id, role)
		VALUES ($1, $2, $3)
		RETURNING id, project_id, user_id, role, created_at
	`, projectID, input.UserID, input.Role).Scan(
		&member.ID, &member.ProjectID, &member.UserID, &member.Role, &member.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &member, nil
}

// GetMember gets a member from a project
func (r *ProjectMemberRepository) GetMember(ctx context.Context, projectID, userID uuid.UUID) (*domain.ProjectMember, error) {
	var member domain.ProjectMember
	err := r.db.Pool.QueryRow(ctx, `
		SELECT id, project_id, user_id, role, created_at
		FROM project_members
		WHERE project_id = $1 AND user_id = $2
	`, projectID, userID).Scan(&member.ID, &member.ProjectID, &member.UserID, &member.Role, &member.CreatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &member, nil
}

// ListMembers lists all members of a project
func (r *ProjectMemberRepository) ListMembers(ctx context.Context, projectID uuid.UUID) ([]domain.ProjectMember, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT pm.id, pm.project_id, pm.user_id, pm.role, pm.created_at,
		       u.id, u.email, u.name, u.avatar_url, u.provider, u.created_at, u.last_login_at
		FROM project_members pm
		INNER JOIN users u ON pm.user_id = u.id
		WHERE pm.project_id = $1
		ORDER BY pm.created_at ASC
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []domain.ProjectMember
	for rows.Next() {
		var member domain.ProjectMember
		var user domain.User
		if err := rows.Scan(
			&member.ID, &member.ProjectID, &member.UserID, &member.Role, &member.CreatedAt,
			&user.ID, &user.Email, &user.Name, &user.AvatarURL, &user.Provider, &user.CreatedAt, &user.LastLoginAt,
		); err != nil {
			return nil, err
		}
		member.User = &user
		members = append(members, member)
	}
	return members, rows.Err()
}

// UpdateMemberRole updates a member's role in a project
func (r *ProjectMemberRepository) UpdateMemberRole(ctx context.Context, projectID, userID uuid.UUID, role domain.ProjectRole) error {
	result, err := r.db.Pool.Exec(ctx, `
		UPDATE project_members
		SET role = $1
		WHERE project_id = $2 AND user_id = $3
	`, role, projectID, userID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// RemoveMember removes a member from a project
func (r *ProjectMemberRepository) RemoveMember(ctx context.Context, projectID, userID uuid.UUID) error {
	result, err := r.db.Pool.Exec(ctx, `
		DELETE FROM project_members
		WHERE project_id = $1 AND user_id = $2
	`, projectID, userID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// GetUserRole gets a user's role in a project
func (r *ProjectMemberRepository) GetUserRole(ctx context.Context, projectID, userID uuid.UUID) (*domain.ProjectRole, error) {
	var role domain.ProjectRole
	err := r.db.Pool.QueryRow(ctx, `
		SELECT role FROM project_members
		WHERE project_id = $1 AND user_id = $2
	`, projectID, userID).Scan(&role)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // Not a member
		}
		return nil, err
	}
	return &role, nil
}
