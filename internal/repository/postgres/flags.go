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
)

type FlagRepository struct {
	db *DB
}

func NewFlagRepository(db *DB) *FlagRepository {
	return &FlagRepository{db: db}
}

func (r *FlagRepository) Create(ctx context.Context, input domain.CreateFlagInput) (*domain.Flag, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var flag domain.Flag
	var defaultValueBytes []byte

	err = tx.QueryRow(ctx, `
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
		return nil, err
	}

	if err := json.Unmarshal(defaultValueBytes, &flag.DefaultValue); err != nil {
		return nil, err
	}

	// Create variations
	for _, v := range input.Variations {
		var variation domain.Variation
		var valueBytes []byte
		err = tx.QueryRow(ctx, `
			INSERT INTO flag_variations (flag_id, name, value)
			VALUES ($1, $2, $3::jsonb)
			RETURNING id, name, value
		`, flag.ID, v.Name, v.Value).Scan(&variation.ID, &variation.Name, &valueBytes)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(valueBytes, &variation.Value); err != nil {
			return nil, err
		}
		flag.Variations = append(flag.Variations, variation)
	}

	// Create flag_environments for all environments in the project
	_, err = tx.Exec(ctx, `
		INSERT INTO flag_environments (flag_id, environment_id, enabled)
		SELECT $1, id, false FROM environments WHERE project_id = $2
	`, flag.ID, input.ProjectID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &flag, nil
}

func (r *FlagRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Flag, error) {
	var flag domain.Flag
	var defaultValueBytes []byte

	err := r.db.Pool.QueryRow(ctx, `
		SELECT id, project_id, key, name, description, type, default_value, hashing_attribute, created_at, updated_at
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
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	if err := json.Unmarshal(defaultValueBytes, &flag.DefaultValue); err != nil {
		return nil, err
	}

	// Get variations
	variations, err := r.GetVariations(ctx, flag.ID)
	if err != nil {
		return nil, err
	}
	flag.Variations = variations

	return &flag, nil
}

func (r *FlagRepository) GetByKey(ctx context.Context, projectID uuid.UUID, key string) (*domain.Flag, error) {
	var flag domain.Flag
	var defaultValueBytes []byte

	err := r.db.Pool.QueryRow(ctx, `
		SELECT id, project_id, key, name, description, type, default_value, hashing_attribute, created_at, updated_at
		FROM flags
		WHERE project_id = $1 AND key = $2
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
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	if err := json.Unmarshal(defaultValueBytes, &flag.DefaultValue); err != nil {
		return nil, err
	}

	variations, err := r.GetVariations(ctx, flag.ID)
	if err != nil {
		return nil, err
	}
	flag.Variations = variations

	return &flag, nil
}

func (r *FlagRepository) ListByProject(ctx context.Context, projectID uuid.UUID) ([]domain.Flag, error) {
	// Single query with LEFT JOIN to get flags and variations together
	rows, err := r.db.Pool.Query(ctx, `
		SELECT
			f.id, f.project_id, f.key, f.name, f.description, f.type, f.default_value, f.hashing_attribute, f.created_at, f.updated_at,
			v.id, v.name, v.value
		FROM flags f
		LEFT JOIN flag_variations v ON f.id = v.flag_id
		WHERE f.project_id = $1
		ORDER BY f.created_at DESC, v.created_at ASC
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	flagMap := make(map[uuid.UUID]*domain.Flag)
	var flagOrder []uuid.UUID

	for rows.Next() {
		var flagID, projectID uuid.UUID
		var key, name, description string
		var flagType domain.FlagType
		var defaultValueBytes []byte
		var hashingAttribute string
		var createdAt, updatedAt time.Time
		var varID *uuid.UUID
		var varName *string
		var varValueBytes []byte

		if err := rows.Scan(
			&flagID, &projectID, &key, &name, &description, &flagType, &defaultValueBytes, &hashingAttribute, &createdAt, &updatedAt,
			&varID, &varName, &varValueBytes,
		); err != nil {
			return nil, err
		}

		flag, exists := flagMap[flagID]
		if !exists {
			var defaultValue interface{}
			if err := json.Unmarshal(defaultValueBytes, &defaultValue); err != nil {
				return nil, err
			}
			flag = &domain.Flag{
				ID:               flagID,
				ProjectID:        projectID,
				Key:              key,
				Name:             name,
				Description:      description,
				Type:             flagType,
				DefaultValue:     defaultValue,
				HashingAttribute: hashingAttribute,
				CreatedAt:        createdAt,
				UpdatedAt:        updatedAt,
				Variations:       []domain.Variation{},
			}
			flagMap[flagID] = flag
			flagOrder = append(flagOrder, flagID)
		}

		// Add variation if present
		if varID != nil && varName != nil {
			var varValue interface{}
			if err := json.Unmarshal(varValueBytes, &varValue); err != nil {
				return nil, err
			}
			flag.Variations = append(flag.Variations, domain.Variation{
				ID:    *varID,
				Name:  *varName,
				Value: varValue,
			})
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Build result slice in original order
	flags := make([]domain.Flag, 0, len(flagOrder))
	for _, id := range flagOrder {
		flags = append(flags, *flagMap[id])
	}

	return flags, nil
}

func (r *FlagRepository) ListByProjectPaginated(ctx context.Context, projectID uuid.UUID, pagination domain.PaginationInput) (domain.PaginatedResult[domain.Flag], error) {
	pagination.Validate()

	// Get total count
	var totalCount int
	err := r.db.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM flags WHERE project_id = $1`, projectID).Scan(&totalCount)
	if err != nil {
		return domain.PaginatedResult[domain.Flag]{}, err
	}

	// Get paginated flags with variations
	rows, err := r.db.Pool.Query(ctx, `
		SELECT
			f.id, f.project_id, f.key, f.name, f.description, f.type, f.default_value, f.hashing_attribute, f.created_at, f.updated_at,
			v.id, v.name, v.value
		FROM (
			SELECT * FROM flags WHERE project_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3
		) f
		LEFT JOIN flag_variations v ON f.id = v.flag_id
		ORDER BY f.created_at DESC, v.created_at ASC
	`, projectID, pagination.Limit(), pagination.Offset())
	if err != nil {
		return domain.PaginatedResult[domain.Flag]{}, err
	}
	defer rows.Close()

	flagMap := make(map[uuid.UUID]*domain.Flag)
	var flagOrder []uuid.UUID

	for rows.Next() {
		var flagID, projID uuid.UUID
		var key, name, description string
		var flagType domain.FlagType
		var defaultValueBytes []byte
		var hashingAttribute string
		var createdAt, updatedAt time.Time
		var varID *uuid.UUID
		var varName *string
		var varValueBytes []byte

		if err := rows.Scan(
			&flagID, &projID, &key, &name, &description, &flagType, &defaultValueBytes, &hashingAttribute, &createdAt, &updatedAt,
			&varID, &varName, &varValueBytes,
		); err != nil {
			return domain.PaginatedResult[domain.Flag]{}, err
		}

		flag, exists := flagMap[flagID]
		if !exists {
			var defaultValue interface{}
			if err := json.Unmarshal(defaultValueBytes, &defaultValue); err != nil {
				return domain.PaginatedResult[domain.Flag]{}, err
			}
			flag = &domain.Flag{
				ID:               flagID,
				ProjectID:        projID,
				Key:              key,
				Name:             name,
				Description:      description,
				Type:             flagType,
				DefaultValue:     defaultValue,
				HashingAttribute: hashingAttribute,
				CreatedAt:        createdAt,
				UpdatedAt:        updatedAt,
				Variations:       []domain.Variation{},
			}
			flagMap[flagID] = flag
			flagOrder = append(flagOrder, flagID)
		}

		if varID != nil && varName != nil {
			var varValue interface{}
			if err := json.Unmarshal(varValueBytes, &varValue); err != nil {
				return domain.PaginatedResult[domain.Flag]{}, err
			}
			flag.Variations = append(flag.Variations, domain.Variation{
				ID:    *varID,
				Name:  *varName,
				Value: varValue,
			})
		}
	}

	if err := rows.Err(); err != nil {
		return domain.PaginatedResult[domain.Flag]{}, err
	}

	flags := make([]domain.Flag, 0, len(flagOrder))
	for _, id := range flagOrder {
		flags = append(flags, *flagMap[id])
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

	query += fmt.Sprintf(" WHERE id = $%d", argNum)
	args = append(args, id)

	_, err := r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	return r.GetByID(ctx, id)
}

func (r *FlagRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.db.Pool.Exec(ctx, "DELETE FROM flags WHERE id = $1", id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *FlagRepository) GetFlagEnvironment(ctx context.Context, flagID, envID uuid.UUID) (*domain.FlagEnvironment, error) {
	var fe domain.FlagEnvironment
	err := r.db.Pool.QueryRow(ctx, `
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
	_, err := r.db.Pool.Exec(ctx, `
		UPDATE flag_environments
		SET enabled = $1
		WHERE flag_id = $2 AND environment_id = $3
	`, enabled, flagID, envID)
	return err
}

func (r *FlagRepository) SetRolloutPercentage(ctx context.Context, flagID, envID uuid.UUID, percentage *int) error {
	_, err := r.db.Pool.Exec(ctx, `
		UPDATE flag_environments
		SET rollout_percentage = $1
		WHERE flag_id = $2 AND environment_id = $3
	`, percentage, flagID, envID)
	return err
}

func (r *FlagRepository) GetVariations(ctx context.Context, flagID uuid.UUID) ([]domain.Variation, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, name, value
		FROM flag_variations
		WHERE flag_id = $1
		ORDER BY created_at ASC
	`, flagID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var variations []domain.Variation
	for rows.Next() {
		var v domain.Variation
		var valueBytes []byte
		if err := rows.Scan(&v.ID, &v.Name, &valueBytes); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(valueBytes, &v.Value); err != nil {
			return nil, err
		}
		variations = append(variations, v)
	}

	return variations, rows.Err()
}

func (r *FlagRepository) ListByEnvironment(ctx context.Context, envID uuid.UUID) ([]domain.FlagWithEnvironment, error) {
	// Single query with LEFT JOIN to get flags, environment settings, and variations together
	rows, err := r.db.Pool.Query(ctx, `
		SELECT
			f.id, f.project_id, f.key, f.name, f.description, f.type, f.default_value, f.hashing_attribute, f.created_at, f.updated_at,
			fe.id, fe.enabled, fe.rollout_percentage,
			v.id, v.name, v.value
		FROM flags f
		JOIN flag_environments fe ON f.id = fe.flag_id
		JOIN environments e ON fe.environment_id = e.id
		LEFT JOIN flag_variations v ON f.id = v.flag_id
		WHERE e.id = $1
		ORDER BY f.created_at DESC, v.created_at ASC
	`, envID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	flagMap := make(map[uuid.UUID]*domain.FlagWithEnvironment)
	var flagOrder []uuid.UUID

	for rows.Next() {
		var flagID, projectID uuid.UUID
		var key, name, description string
		var flagType domain.FlagType
		var defaultValueBytes []byte
		var hashingAttribute string
		var createdAt, updatedAt time.Time
		var feID uuid.UUID
		var enabled bool
		var rolloutPercentage *int
		var varID *uuid.UUID
		var varName *string
		var varValueBytes []byte

		if err := rows.Scan(
			&flagID, &projectID, &key, &name, &description, &flagType, &defaultValueBytes, &hashingAttribute, &createdAt, &updatedAt,
			&feID, &enabled, &rolloutPercentage,
			&varID, &varName, &varValueBytes,
		); err != nil {
			return nil, err
		}

		flag, exists := flagMap[flagID]
		if !exists {
			var defaultValue interface{}
			if err := json.Unmarshal(defaultValueBytes, &defaultValue); err != nil {
				return nil, err
			}
			flag = &domain.FlagWithEnvironment{
				Flag: domain.Flag{
					ID:               flagID,
					ProjectID:        projectID,
					Key:              key,
					Name:             name,
					Description:      description,
					Type:             flagType,
					DefaultValue:     defaultValue,
					HashingAttribute: hashingAttribute,
					CreatedAt:        createdAt,
					UpdatedAt:        updatedAt,
					Variations:       []domain.Variation{},
				},
				Environments: map[string]domain.FlagEnvironment{
					envID.String(): {
						ID:                feID,
						FlagID:            flagID,
						EnvironmentID:     envID,
						Enabled:           enabled,
						RolloutPercentage: rolloutPercentage,
					},
				},
			}
			flagMap[flagID] = flag
			flagOrder = append(flagOrder, flagID)
		}

		// Add variation if present
		if varID != nil && varName != nil {
			var varValue interface{}
			if err := json.Unmarshal(varValueBytes, &varValue); err != nil {
				return nil, err
			}
			flag.Variations = append(flag.Variations, domain.Variation{
				ID:    *varID,
				Name:  *varName,
				Value: varValue,
			})
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Build result slice in original order
	flags := make([]domain.FlagWithEnvironment, 0, len(flagOrder))
	for _, id := range flagOrder {
		flags = append(flags, *flagMap[id])
	}

	return flags, nil
}
