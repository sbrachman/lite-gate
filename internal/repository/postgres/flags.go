package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/repository"
)

type FlagRepository struct {
	db *DB
}

func NewFlagRepository(db *DB) *FlagRepository {
	return &FlagRepository{db: db}
}

func (r *FlagRepository) WithTransaction(tx repository.DBExecutor) repository.FlagRepository {
	return &FlagRepository{
		db: &DB{
			Pool:     r.db.Pool,
			Executor: tx,
		},
	}
}

func (r *FlagRepository) Create(ctx context.Context, input domain.CreateFlagInput) (*domain.Flag, error) {
	var flag domain.Flag
	var defaultValueBytes []byte

	err := r.db.Transaction(ctx, func(tx repository.DBExecutor) error {
		err := tx.QueryRow(ctx, `
			INSERT INTO flags (project_id, key, name, description, type, default_value, hashing_attribute)
			VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7)
			RETURNING id, project_id, key, name, description, type, default_value, hashing_attribute, created_at, updated_at
		`, input.ProjectID, input.Key, input.Name, input.Description, input.Type, input.DefaultValue, input.HashingAttribute).Scan(
			&flag.ID,
			&flag.ProjectID,
			&flag.Key,
			&flag.Name,
			&flag.Description,
			&flag.Type,
			&defaultValueBytes,
			&flag.HashingAttribute,
			&flag.CreatedAt,
			&flag.UpdatedAt,
		)
		if err != nil {
			return err
		}

		if err := json.Unmarshal(defaultValueBytes, &flag.DefaultValue); err != nil {
			return err
		}

		// Create flag_environments for all environments in the project
		_, err = tx.Exec(ctx, `
			INSERT INTO flag_environments (flag_id, environment_id, enabled)
			SELECT $1, id, false FROM environments WHERE project_id = $2
		`, flag.ID, input.ProjectID)
		return err
	})

	if err != nil {
		return nil, err
	}

	return &flag, nil
}

func (r *FlagRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Flag, error) {
	var flag domain.Flag
	var defaultValueBytes []byte
	var deletedAt *time.Time

	err := r.db.Executor.QueryRow(ctx, `
		SELECT id, project_id, key, name, description, type, default_value, hashing_attribute, created_at, updated_at, deleted_at
		FROM flags
		WHERE id = $1
	`, id).Scan(
		&flag.ID,
		&flag.ProjectID,
		&flag.Key,
		&flag.Name,
		&flag.Description,
		&flag.Type,
		&defaultValueBytes,
		&flag.HashingAttribute,
		&flag.CreatedAt,
		&flag.UpdatedAt,
		&deletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	flag.DeletedAt = deletedAt

	if err := json.Unmarshal(defaultValueBytes, &flag.DefaultValue); err != nil {
		return nil, err
	}

	return &flag, nil
}

func (r *FlagRepository) GetByKey(ctx context.Context, projectID uuid.UUID, key string) (*domain.Flag, error) {
	var flag domain.Flag
	var defaultValueBytes []byte
	var deletedAt *time.Time

	err := r.db.Executor.QueryRow(ctx, `
		SELECT id, project_id, key, name, description, type, default_value, hashing_attribute, created_at, updated_at, deleted_at
		FROM flags
		WHERE project_id = $1 AND key = $2 AND deleted_at IS NULL
	`, projectID, key).Scan(
		&flag.ID,
		&flag.ProjectID,
		&flag.Key,
		&flag.Name,
		&flag.Description,
		&flag.Type,
		&defaultValueBytes,
		&flag.HashingAttribute,
		&flag.CreatedAt,
		&flag.UpdatedAt,
		&deletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	flag.DeletedAt = deletedAt

	if err := json.Unmarshal(defaultValueBytes, &flag.DefaultValue); err != nil {
		return nil, err
	}

	return &flag, nil
}

func (r *FlagRepository) ListByProject(ctx context.Context, projectID uuid.UUID) ([]domain.Flag, error) {
	// By default, list only non-deleted
	return r.ListByProjectWithFilter(ctx, projectID, false)
}

func (r *FlagRepository) ListByProjectWithFilter(ctx context.Context, projectID uuid.UUID, includeDeleted bool) ([]domain.Flag, error) {
	query := `
		SELECT id, project_id, key, name, description, type, default_value, hashing_attribute, created_at, updated_at, deleted_at
		FROM flags
		WHERE project_id = $1
	`
	if !includeDeleted {
		query += " AND deleted_at IS NULL"
	}
	query += " ORDER BY created_at DESC"

	rows, err := r.db.Executor.Query(ctx, query, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var flags []domain.Flag
	for rows.Next() {
		var flag domain.Flag
		var defaultValueBytes []byte
		var deletedAt *time.Time

		if err := rows.Scan(
			&flag.ID, &flag.ProjectID, &flag.Key, &flag.Name, &flag.Description,
			&flag.Type, &defaultValueBytes, &flag.HashingAttribute, &flag.CreatedAt, &flag.UpdatedAt,
			&deletedAt,
		); err != nil {
			return nil, err
		}
		flag.DeletedAt = deletedAt

		if err := json.Unmarshal(defaultValueBytes, &flag.DefaultValue); err != nil {
			return nil, err
		}

		flags = append(flags, flag)
	}

	return flags, rows.Err()
}

func (r *FlagRepository) ListByProjectPaginated(ctx context.Context, projectID uuid.UUID, pagination domain.PaginationInput, includeDeleted bool) (domain.PaginatedResult[domain.Flag], error) {
	pagination.Validate()

	// Get total count
	var totalCount int
	countQuery := `SELECT COUNT(*) FROM flags WHERE project_id = $1`
	if !includeDeleted {
		countQuery += " AND deleted_at IS NULL"
	}
	err := r.db.Executor.QueryRow(ctx, countQuery, projectID).Scan(&totalCount)
	if err != nil {
		return domain.PaginatedResult[domain.Flag]{}, err
	}

	// Get paginated flags
	query := `
		SELECT id, project_id, key, name, description, type, default_value, hashing_attribute, created_at, updated_at, deleted_at
		FROM flags
		WHERE project_id = $1
	`
	if !includeDeleted {
		query += " AND deleted_at IS NULL"
	}
	query += `
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Executor.Query(ctx, query, projectID, pagination.Limit(), pagination.Offset())
	if err != nil {
		return domain.PaginatedResult[domain.Flag]{}, err
	}
	defer rows.Close()

	var flags []domain.Flag
	for rows.Next() {
		var flag domain.Flag
		var defaultValueBytes []byte
		var deletedAt *time.Time

		if err := rows.Scan(
			&flag.ID, &flag.ProjectID, &flag.Key, &flag.Name, &flag.Description,
			&flag.Type, &defaultValueBytes, &flag.HashingAttribute, &flag.CreatedAt, &flag.UpdatedAt,
			&deletedAt,
		); err != nil {
			return domain.PaginatedResult[domain.Flag]{}, err
		}
		flag.DeletedAt = deletedAt

		if err := json.Unmarshal(defaultValueBytes, &flag.DefaultValue); err != nil {
			return domain.PaginatedResult[domain.Flag]{}, err
		}

		flags = append(flags, flag)
	}

	if err := rows.Err(); err != nil {
		return domain.PaginatedResult[domain.Flag]{}, err
	}

	return domain.NewPaginatedResult(flags, pagination.Page, pagination.PageSize, totalCount), nil
}

func (r *FlagRepository) Update(ctx context.Context, id uuid.UUID, input domain.UpdateFlagInput) (*domain.Flag, error) {
	query := "UPDATE flags SET updated_at = NOW()"
	args := []interface{}{}
	argNum := 1

	if input.Name != nil {
		query += fmt.Sprintf(", name = $%d", argNum)
		args = append(args, *input.Name)
		argNum++
	}
	if input.Description != nil {
		query += fmt.Sprintf(", description = $%d", argNum)
		args = append(args, *input.Description)
		argNum++
	}
	if input.HashingAttribute != nil {
		query += fmt.Sprintf(", hashing_attribute = $%d", argNum)
		args = append(args, *input.HashingAttribute)
		argNum++
	}
	if input.DefaultValue != nil {
		query += fmt.Sprintf(", default_value = $%d", argNum)
		args = append(args, *input.DefaultValue)
		argNum++
	}

	query += fmt.Sprintf(" WHERE id = $%d", argNum)
	args = append(args, id)

	_, err := r.db.Executor.Exec(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	return r.GetByID(ctx, id)
}

func (r *FlagRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.db.Executor.Exec(ctx, "UPDATE flags SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL", id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *FlagRepository) Restore(ctx context.Context, id uuid.UUID) error {
	// First check if it exists and is deleted
	var projectID uuid.UUID
	var key string
	err := r.db.Executor.QueryRow(ctx, "SELECT project_id, key FROM flags WHERE id = $1 AND deleted_at IS NOT NULL", id).Scan(&projectID, &key)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		return err
	}

	// Check for conflict with active flags
	var count int
	err = r.db.Executor.QueryRow(ctx, "SELECT COUNT(*) FROM flags WHERE project_id = $1 AND key = $2 AND deleted_at IS NULL", projectID, key).Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("cannot restore flag: validation failed: key %q is already in use by an active flag", key)
	}

	_, err = r.db.Executor.Exec(ctx, "UPDATE flags SET deleted_at = NULL WHERE id = $1", id)
	return err
}

func (r *FlagRepository) GetFlagEnvironment(ctx context.Context, flagID, envID uuid.UUID) (*domain.FlagEnvironment, error) {
	var fe domain.FlagEnvironment
	err := r.db.Executor.QueryRow(ctx, `
		SELECT id, flag_id, environment_id, enabled, rollout_percentage
		FROM flag_environments
		WHERE flag_id = $1 AND environment_id = $2
	`, flagID, envID).Scan(&fe.ID, &fe.FlagID, &fe.EnvironmentID, &fe.Enabled, &fe.RolloutPercentage)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &fe, nil
}

func (r *FlagRepository) SetFlagEnabled(ctx context.Context, flagID, envID uuid.UUID, enabled bool) error {
	_, err := r.db.Executor.Exec(ctx, `
		UPDATE flag_environments
		SET enabled = $1
		WHERE flag_id = $2 AND environment_id = $3
	`, enabled, flagID, envID)
	return err
}

func (r *FlagRepository) SetRolloutPercentage(ctx context.Context, flagID, envID uuid.UUID, percentage *int) error {
	_, err := r.db.Executor.Exec(ctx, `
		UPDATE flag_environments
		SET rollout_percentage = $1
		WHERE flag_id = $2 AND environment_id = $3
	`, percentage, flagID, envID)
	return err
}

func (r *FlagRepository) ListByEnvironment(ctx context.Context, envID uuid.UUID) ([]domain.FlagWithEnvironment, error) {
	rows, err := r.db.Executor.Query(ctx, `
		SELECT
			f.id, f.project_id, f.key, f.name, f.description, f.type, f.default_value, f.hashing_attribute, f.created_at, f.updated_at,
			fe.id, fe.enabled, fe.rollout_percentage
		FROM flags f
		JOIN flag_environments fe ON f.id = fe.flag_id
		WHERE fe.environment_id = $1
		ORDER BY f.created_at DESC
	`, envID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var flags []domain.FlagWithEnvironment
	for rows.Next() {
		var flag domain.Flag
		var defaultValueBytes []byte
		var feID uuid.UUID
		var enabled bool
		var rolloutPercentage *int

		if err := rows.Scan(
			&flag.ID, &flag.ProjectID, &flag.Key, &flag.Name, &flag.Description,
			&flag.Type, &defaultValueBytes, &flag.HashingAttribute, &flag.CreatedAt, &flag.UpdatedAt,
			&feID, &enabled, &rolloutPercentage,
		); err != nil {
			return nil, err
		}

		if err := json.Unmarshal(defaultValueBytes, &flag.DefaultValue); err != nil {
			return nil, err
		}

		flags = append(flags, domain.FlagWithEnvironment{
			Flag: flag,
			Environments: map[string]domain.FlagEnvironment{
				envID.String(): {
					ID:                feID,
					FlagID:            flag.ID,
					EnvironmentID:     envID,
					Enabled:           enabled,
					RolloutPercentage: rolloutPercentage,
				},
			},
		})
	}

	return flags, rows.Err()
}

func (r *FlagRepository) GetFlagsWithRules(ctx context.Context, envID uuid.UUID) ([]domain.FlagWithRules, error) {
	query := `
		SELECT 
			f.id, f.project_id, f.key, f.name, f.description, f.type, f.default_value, f.hashing_attribute, f.created_at, f.updated_at,
			fe.id, fe.enabled, fe.rollout_percentage,
			COALESCE(
				(
					SELECT jsonb_agg(jsonb_build_object(
						'id', r.id,
						'flagId', r.flag_id,
						'environmentId', r.environment_id,
						'priority', r.priority,
						'name', r.name,
						'condition', r.condition,
						'serveValue', r.serve_value,
						'createdAt', r.created_at
					) ORDER BY r.priority ASC)
					FROM rules r
					WHERE r.flag_id = f.id AND r.environment_id = fe.environment_id
				),
				'[]'::jsonb
			) as rules
		FROM flags f
		JOIN flag_environments fe ON f.id = fe.flag_id
		WHERE fe.environment_id = $1 AND f.deleted_at IS NULL
		ORDER BY f.created_at DESC
	`

	rows, err := r.db.Executor.Query(ctx, query, envID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []domain.FlagWithRules
	for rows.Next() {
		var f domain.FlagWithRules
		var defaultValueBytes []byte
		var rulesBytes []byte

		if err := rows.Scan(
			&f.ID, &f.ProjectID, &f.Key, &f.Name, &f.Description,
			&f.Type, &defaultValueBytes, &f.HashingAttribute, &f.CreatedAt, &f.UpdatedAt,
			&f.FlagEnvironmentID, &f.Enabled, &f.RolloutPercentage, &rulesBytes,
		); err != nil {
			return nil, err
		}
		f.EnvironmentID = envID

		if err := json.Unmarshal(defaultValueBytes, &f.DefaultValue); err != nil {
			return nil, err
		}

		if len(rulesBytes) > 0 {
			if err := json.Unmarshal(rulesBytes, &f.Rules); err != nil {
				return nil, err
			}
		}

		results = append(results, f)
	}

	return results, rows.Err()
}
