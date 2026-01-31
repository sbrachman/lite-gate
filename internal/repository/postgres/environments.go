package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/litegate/lite-gate/internal/domain"
)

type EnvironmentRepository struct {
	db *DB
}

func NewEnvironmentRepository(db *DB) *EnvironmentRepository {
	return &EnvironmentRepository{db: db}
}

func (r *EnvironmentRepository) Create(ctx context.Context, input domain.CreateEnvironmentInput) (*domain.Environment, error) {
	sdkKey, err := domain.GenerateSDKKey(input.Key)
	if err != nil {
		return nil, err
	}
	clientKey, err := domain.GenerateClientKey(input.Key)
	if err != nil {
		return nil, err
	}

	var env domain.Environment
	err = r.db.Pool.QueryRow(ctx, `
		INSERT INTO environments (project_id, key, name, color, sdk_key, client_key)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, project_id, key, name, color, sdk_key, client_key, created_at
	`, input.ProjectID, input.Key, input.Name, input.Color, sdkKey.Hashed, clientKey.Hashed).Scan(
		&env.ID,
		&env.ProjectID,
		&env.Key,
		&env.Name,
		&env.Color,
		&env.SDKKey,
		&env.ClientKey,
		&env.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	// Set raw keys so they can be shown once to the user
	env.RawSDKKey = sdkKey.Raw
	env.RawClientKey = clientKey.Raw

	return &env, nil
}

func (r *EnvironmentRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Environment, error) {
	var env domain.Environment
	err := r.db.Pool.QueryRow(ctx, `
		SELECT id, project_id, key, name, color, sdk_key, client_key, created_at
		FROM environments
		WHERE id = $1
	`, id).Scan(
		&env.ID,
		&env.ProjectID,
		&env.Key,
		&env.Name,
		&env.Color,
		&env.SDKKey,
		&env.ClientKey,
		&env.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &env, nil
}

func (r *EnvironmentRepository) GetBySDKKey(ctx context.Context, sdkKey string) (*domain.Environment, error) {
	// Hash the incoming key to match against stored hashed keys
	hashedKey := domain.HashSDKKey(sdkKey)

	var env domain.Environment
	err := r.db.Pool.QueryRow(ctx, `
		SELECT id, project_id, key, name, color, sdk_key, client_key, created_at
		FROM environments
		WHERE sdk_key = $1
	`, hashedKey).Scan(
		&env.ID,
		&env.ProjectID,
		&env.Key,
		&env.Name,
		&env.Color,
		&env.SDKKey,
		&env.ClientKey,
		&env.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &env, nil
}

func (r *EnvironmentRepository) GetByClientKey(ctx context.Context, clientKey string) (*domain.Environment, error) {
	// Hash the incoming key to match against stored hashed keys
	hashedKey := domain.HashSDKKey(clientKey)

	var env domain.Environment
	err := r.db.Pool.QueryRow(ctx, `
		SELECT id, project_id, key, name, color, sdk_key, client_key, created_at
		FROM environments
		WHERE client_key = $1
	`, hashedKey).Scan(
		&env.ID,
		&env.ProjectID,
		&env.Key,
		&env.Name,
		&env.Color,
		&env.SDKKey,
		&env.ClientKey,
		&env.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &env, nil
}

func (r *EnvironmentRepository) ListByProject(ctx context.Context, projectID uuid.UUID) ([]domain.Environment, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, project_id, key, name, color, sdk_key, client_key, created_at
		FROM environments
		WHERE project_id = $1
		ORDER BY created_at ASC
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var envs []domain.Environment
	for rows.Next() {
		var env domain.Environment
		if err := rows.Scan(
			&env.ID,
			&env.ProjectID,
			&env.Key,
			&env.Name,
			&env.Color,
			&env.SDKKey,
			&env.ClientKey,
			&env.CreatedAt,
		); err != nil {
			return nil, err
		}
		envs = append(envs, env)
	}

	return envs, rows.Err()
}

func (r *EnvironmentRepository) Update(ctx context.Context, id uuid.UUID, input domain.UpdateEnvironmentInput) (*domain.Environment, error) {
	var env domain.Environment

	query := "UPDATE environments SET id = id"
	args := []interface{}{}
	argNum := 1

	if input.Name != nil {
		query += fmt.Sprintf(", name = $%d", argNum)
		args = append(args, *input.Name)
		argNum++
	}
	if input.Color != nil {
		query += fmt.Sprintf(", color = $%d", argNum)
		args = append(args, *input.Color)
		argNum++
	}

	query += fmt.Sprintf(" WHERE id = $%d RETURNING id, project_id, key, name, color, sdk_key, client_key, created_at", argNum)
	args = append(args, id)

	err := r.db.Pool.QueryRow(ctx, query, args...).Scan(
		&env.ID,
		&env.ProjectID,
		&env.Key,
		&env.Name,
		&env.Color,
		&env.SDKKey,
		&env.ClientKey,
		&env.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &env, nil
}

func (r *EnvironmentRepository) RotateSDKKey(ctx context.Context, id uuid.UUID) (*domain.Environment, error) {
	// First get the environment to get its key
	env, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	newSDKKey, err := domain.GenerateSDKKey(env.Key)
	if err != nil {
		return nil, err
	}
	newClientKey, err := domain.GenerateClientKey(env.Key)
	if err != nil {
		return nil, err
	}

	err = r.db.Pool.QueryRow(ctx, `
		UPDATE environments
		SET sdk_key = $1, client_key = $2
		WHERE id = $3
		RETURNING id, project_id, key, name, color, sdk_key, client_key, created_at
	`, newSDKKey.Hashed, newClientKey.Hashed, id).Scan(
		&env.ID,
		&env.ProjectID,
		&env.Key,
		&env.Name,
		&env.Color,
		&env.SDKKey,
		&env.ClientKey,
		&env.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	// Set raw keys so they can be shown once to the user
	env.RawSDKKey = newSDKKey.Raw
	env.RawClientKey = newClientKey.Raw

	return env, nil
}

func (r *EnvironmentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.db.Pool.Exec(ctx, "DELETE FROM environments WHERE id = $1", id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
