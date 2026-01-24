package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/repository"
)

// OrganizationRepository implements the OrganizationRepository interface
type OrganizationRepository struct {
	db *DB
}

// NewOrganizationRepository creates a new organization repository
func NewOrganizationRepository(db *DB) *OrganizationRepository {
	return &OrganizationRepository{db: db}
}

func (r *OrganizationRepository) WithTransaction(tx repository.DBExecutor) repository.OrganizationRepository {
	return &OrganizationRepository{
		db: &DB{
			Pool:     r.db.Pool,
			Executor: tx,
		},
	}
}

// Create creates a new organization
func (r *OrganizationRepository) Create(ctx context.Context, input domain.CreateOrganizationInput) (*domain.Organization, error) {
	var org domain.Organization
	err := r.db.Executor.QueryRow(ctx, `
		INSERT INTO organizations (name, slug, is_personal)
		VALUES ($1, $2, $3)
		RETURNING id, name, slug, is_personal, created_at, updated_at
	`, input.Name, input.Slug, input.IsPersonal).Scan(
		&org.ID, &org.Name, &org.Slug, &org.IsPersonal,
		&org.CreatedAt, &org.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &org, nil
}

// GetByID retrieves an organization by ID
func (r *OrganizationRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Organization, error) {
	var org domain.Organization
	err := r.db.Executor.QueryRow(ctx, `
		SELECT id, name, slug, is_personal, created_at, updated_at
		FROM organizations WHERE id = $1
	`, id).Scan(&org.ID, &org.Name, &org.Slug, &org.IsPersonal, &org.CreatedAt, &org.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &org, nil
}

// GetBySlug retrieves an organization by slug
func (r *OrganizationRepository) GetBySlug(ctx context.Context, slug string) (*domain.Organization, error) {
	var org domain.Organization
	err := r.db.Executor.QueryRow(ctx, `
		SELECT id, name, slug, is_personal, created_at, updated_at
		FROM organizations WHERE slug = $1
	`, slug).Scan(&org.ID, &org.Name, &org.Slug, &org.IsPersonal, &org.CreatedAt, &org.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &org, nil
}

// ListByUser lists all organizations for a user
func (r *OrganizationRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Organization, error) {
	rows, err := r.db.Executor.Query(ctx, `
		SELECT o.id, o.name, o.slug, o.is_personal, o.created_at, o.updated_at
		FROM organizations o
		INNER JOIN organization_members om ON o.id = om.organization_id
		WHERE om.user_id = $1
		ORDER BY o.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orgs []domain.Organization
	for rows.Next() {
		var org domain.Organization
		if err := rows.Scan(&org.ID, &org.Name, &org.Slug, &org.IsPersonal, &org.CreatedAt, &org.UpdatedAt); err != nil {
			return nil, err
		}
		orgs = append(orgs, org)
	}
	return orgs, rows.Err()
}

// Update updates an organization
func (r *OrganizationRepository) Update(ctx context.Context, id uuid.UUID, input domain.UpdateOrganizationInput) (*domain.Organization, error) {
	query := "UPDATE organizations SET updated_at = NOW()"
	args := []interface{}{}
	argNum := 1

	if input.Name != nil {
		query += fmt.Sprintf(", name = $%d", argNum)
		args = append(args, *input.Name)
		argNum++
	}
	if input.Slug != nil {
		query += fmt.Sprintf(", slug = $%d", argNum)
		args = append(args, *input.Slug)
		argNum++
	}

	query += fmt.Sprintf(" WHERE id = $%d RETURNING id, name, slug, is_personal, created_at, updated_at", argNum)
	args = append(args, id)

	var org domain.Organization
	err := r.db.Executor.QueryRow(ctx, query, args...).Scan(
		&org.ID, &org.Name, &org.Slug, &org.IsPersonal, &org.CreatedAt, &org.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &org, nil
}

// Delete deletes an organization
func (r *OrganizationRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.db.Executor.Exec(ctx, "DELETE FROM organizations WHERE id = $1", id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// AddMember adds a member to an organization
func (r *OrganizationRepository) AddMember(ctx context.Context, orgID uuid.UUID, input domain.AddOrganizationMemberInput) (*domain.OrganizationMember, error) {
	var member domain.OrganizationMember
	err := r.db.Executor.QueryRow(ctx, `
		INSERT INTO organization_members (organization_id, user_id, role)
		VALUES ($1, $2, $3)
		RETURNING id, organization_id, user_id, role, created_at
	`, orgID, input.UserID, input.Role).Scan(
		&member.ID, &member.OrganizationID, &member.UserID, &member.Role, &member.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &member, nil
}

// GetMember gets a member from an organization
func (r *OrganizationRepository) GetMember(ctx context.Context, orgID, userID uuid.UUID) (*domain.OrganizationMember, error) {
	var member domain.OrganizationMember
	err := r.db.Executor.QueryRow(ctx, `
		SELECT id, organization_id, user_id, role, created_at
		FROM organization_members
		WHERE organization_id = $1 AND user_id = $2
	`, orgID, userID).Scan(&member.ID, &member.OrganizationID, &member.UserID, &member.Role, &member.CreatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &member, nil
}

// ListMembers lists all members of an organization
func (r *OrganizationRepository) ListMembers(ctx context.Context, orgID uuid.UUID) ([]domain.OrganizationMember, error) {
	rows, err := r.db.Executor.Query(ctx, `
		SELECT om.id, om.organization_id, om.user_id, om.role, om.created_at,
		       u.id, u.email, u.name, u.avatar_url, u.provider, u.created_at, u.last_login_at
		FROM organization_members om
		INNER JOIN users u ON om.user_id = u.id
		WHERE om.organization_id = $1
		ORDER BY om.created_at ASC
	`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []domain.OrganizationMember
	for rows.Next() {
		var member domain.OrganizationMember
		var user domain.User
		if err := rows.Scan(
			&member.ID, &member.OrganizationID, &member.UserID, &member.Role, &member.CreatedAt,
			&user.ID, &user.Email, &user.Name, &user.AvatarURL, &user.Provider, &user.CreatedAt, &user.LastLoginAt,
		); err != nil {
			return nil, err
		}
		member.User = &user
		members = append(members, member)
	}
	return members, rows.Err()
}

// UpdateMemberRole updates a member's role in an organization
func (r *OrganizationRepository) UpdateMemberRole(ctx context.Context, orgID, userID uuid.UUID, role domain.OrganizationRole) error {
	result, err := r.db.Executor.Exec(ctx, `
		UPDATE organization_members
		SET role = $1
		WHERE organization_id = $2 AND user_id = $3
	`, role, orgID, userID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// RemoveMember removes a member from an organization
func (r *OrganizationRepository) RemoveMember(ctx context.Context, orgID, userID uuid.UUID) error {
	// Check if this is the last owner
	var ownerCount int
	err := r.db.Executor.QueryRow(ctx, `
		SELECT COUNT(*) FROM organization_members
		WHERE organization_id = $1 AND role = 'owner'
	`, orgID).Scan(&ownerCount)
	if err != nil {
		return err
	}

	// Check if the user being removed is an owner
	var userRole domain.OrganizationRole
	err = r.db.Executor.QueryRow(ctx, `
		SELECT role FROM organization_members
		WHERE organization_id = $1 AND user_id = $2
	`, orgID, userID).Scan(&userRole)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		return err
	}

	if userRole == domain.OrgRoleOwner && ownerCount <= 1 {
		return domain.ErrCannotRemoveLastOwner
	}

	result, err := r.db.Executor.Exec(ctx, `
		DELETE FROM organization_members
		WHERE organization_id = $1 AND user_id = $2
	`, orgID, userID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// GetUserRole gets a user's role in an organization
func (r *OrganizationRepository) GetUserRole(ctx context.Context, orgID, userID uuid.UUID) (*domain.OrganizationRole, error) {
	var role domain.OrganizationRole
	err := r.db.Executor.QueryRow(ctx, `
		SELECT role FROM organization_members
		WHERE organization_id = $1 AND user_id = $2
	`, orgID, userID).Scan(&role)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // Not a member
		}
		return nil, err
	}
	return &role, nil
}
