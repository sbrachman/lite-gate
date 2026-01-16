package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/litegate/lite-gate/internal/domain"
)

type ProjectRepository struct {
	db *DB
}

func NewProjectRepository(db *DB) *ProjectRepository {
	return &ProjectRepository{db: db}
}

func (r *ProjectRepository) Create(ctx context.Context, input domain.CreateProjectInput) (*domain.Project, error) {
	var project domain.Project
	err := r.db.Pool.QueryRow(ctx, `
		INSERT INTO projects (name, key, organization_id)
		VALUES ($1, $2, $3)
		RETURNING id, organization_id, name, key, created_at, updated_at
	`, input.Name, input.Key, input.OrganizationID).Scan(
		&project.ID,
		&project.OrganizationID,
		&project.Name,
		&project.Key,
		&project.CreatedAt,
		&project.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &project, nil
}

func (r *ProjectRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
	var project domain.Project
	err := r.db.Pool.QueryRow(ctx, `
		SELECT id, organization_id, name, key, created_at, updated_at
		FROM projects
		WHERE id = $1
	`, id).Scan(
		&project.ID,
		&project.OrganizationID,
		&project.Name,
		&project.Key,
		&project.CreatedAt,
		&project.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &project, nil
}

func (r *ProjectRepository) GetByKey(ctx context.Context, key string) (*domain.Project, error) {
	var project domain.Project
	err := r.db.Pool.QueryRow(ctx, `
		SELECT id, organization_id, name, key, created_at, updated_at
		FROM projects
		WHERE key = $1
	`, key).Scan(
		&project.ID,
		&project.OrganizationID,
		&project.Name,
		&project.Key,
		&project.CreatedAt,
		&project.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &project, nil
}

func (r *ProjectRepository) List(ctx context.Context) ([]domain.Project, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, organization_id, name, key, created_at, updated_at
		FROM projects
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	projects := []domain.Project{}
	for rows.Next() {
		var project domain.Project
		if err := rows.Scan(
			&project.ID,
			&project.OrganizationID,
			&project.Name,
			&project.Key,
			&project.CreatedAt,
			&project.UpdatedAt,
		); err != nil {
			return nil, err
		}
		projects = append(projects, project)
	}

	return projects, rows.Err()
}

func (r *ProjectRepository) Update(ctx context.Context, id uuid.UUID, input domain.UpdateProjectInput) (*domain.Project, error) {
	var project domain.Project

	// Build dynamic update query
	query := "UPDATE projects SET updated_at = NOW()"
	args := []interface{}{}
	argNum := 1

	if input.Name != nil {
		query += fmt.Sprintf(", name = $%d", argNum)
		args = append(args, *input.Name)
		argNum++
	}
	if input.Key != nil {
		query += fmt.Sprintf(", key = $%d", argNum)
		args = append(args, *input.Key)
		argNum++
	}

	query += fmt.Sprintf(" WHERE id = $%d RETURNING id, organization_id, name, key, created_at, updated_at", argNum)
	args = append(args, id)

	err := r.db.Pool.QueryRow(ctx, query, args...).Scan(
		&project.ID,
		&project.OrganizationID,
		&project.Name,
		&project.Key,
		&project.CreatedAt,
		&project.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &project, nil
}

func (r *ProjectRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.db.Pool.Exec(ctx, "DELETE FROM projects WHERE id = $1", id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// ListByOrganization lists all projects in an organization
func (r *ProjectRepository) ListByOrganization(ctx context.Context, orgID uuid.UUID) ([]domain.Project, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, organization_id, name, key, created_at, updated_at
		FROM projects
		WHERE organization_id = $1
		ORDER BY created_at DESC
	`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	projects := []domain.Project{}
	for rows.Next() {
		var project domain.Project
		if err := rows.Scan(
			&project.ID,
			&project.OrganizationID,
			&project.Name,
			&project.Key,
			&project.CreatedAt,
			&project.UpdatedAt,
		); err != nil {
			return nil, err
		}
		projects = append(projects, project)
	}
	return projects, rows.Err()
}

// ListByUser lists all projects a user has access to (via org membership or explicit project membership)
func (r *ProjectRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Project, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT DISTINCT p.id, p.organization_id, p.name, p.key, p.created_at, p.updated_at
		FROM projects p
		INNER JOIN organization_members om ON p.organization_id = om.organization_id
		WHERE om.user_id = $1
		   OR EXISTS(SELECT 1 FROM project_members pm
		            WHERE pm.project_id = p.id AND pm.user_id = $1)
		ORDER BY p.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	projects := []domain.Project{}
	for rows.Next() {
		var project domain.Project
		if err := rows.Scan(
			&project.ID,
			&project.OrganizationID,
			&project.Name,
			&project.Key,
			&project.CreatedAt,
			&project.UpdatedAt,
		); err != nil {
			return nil, err
		}
		projects = append(projects, project)
	}
	return projects, rows.Err()
}
