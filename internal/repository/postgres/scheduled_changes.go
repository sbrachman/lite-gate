package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/litegate/lite-gate/internal/domain"
)

// ScheduledChangeRepository implements repository.ScheduledChangeRepository
type ScheduledChangeRepository struct {
	db *DB
}

// NewScheduledChangeRepository creates a new scheduled change repository
func NewScheduledChangeRepository(db *DB) *ScheduledChangeRepository {
	return &ScheduledChangeRepository{db: db}
}

// Create creates a new scheduled change
func (r *ScheduledChangeRepository) Create(ctx context.Context, input domain.CreateScheduledChangeInput) (*domain.ScheduledChange, error) {
	var changeValueJSON []byte
	var err error
	if input.ChangeValue != nil {
		changeValueJSON, err = json.Marshal(input.ChangeValue)
		if err != nil {
			return nil, err
		}
	}

	query := `
		INSERT INTO scheduled_changes (flag_id, environment_id, change_type, change_value, scheduled_at, created_by)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, flag_id, environment_id, change_type, change_value, scheduled_at, executed_at, status, created_by, created_at, error_message
	`

	var sc domain.ScheduledChange
	err = r.db.Pool.QueryRow(ctx, query,
		input.FlagID,
		input.EnvironmentID,
		input.ChangeType,
		changeValueJSON,
		input.ScheduledAt,
		input.CreatedBy,
	).Scan(
		&sc.ID,
		&sc.FlagID,
		&sc.EnvironmentID,
		&sc.ChangeType,
		&sc.ChangeValue,
		&sc.ScheduledAt,
		&sc.ExecutedAt,
		&sc.Status,
		&sc.CreatedBy,
		&sc.CreatedAt,
		&sc.ErrorMessage,
	)
	if err != nil {
		return nil, err
	}

	return &sc, nil
}

// GetByID retrieves a scheduled change by ID
func (r *ScheduledChangeRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.ScheduledChange, error) {
	query := `
		SELECT sc.id, sc.flag_id, sc.environment_id, sc.change_type, sc.change_value,
		       sc.scheduled_at, sc.executed_at, sc.status, sc.created_by, sc.created_at, sc.error_message,
		       u.id, u.email, u.name,
		       f.key, f.name,
		       e.name
		FROM scheduled_changes sc
		LEFT JOIN users u ON sc.created_by = u.id
		LEFT JOIN flags f ON sc.flag_id = f.id
		LEFT JOIN environments e ON sc.environment_id = e.id
		WHERE sc.id = $1
	`

	var sc domain.ScheduledChange
	var userID *uuid.UUID
	var userEmail, userName *string
	var flagKey, flagName, envName *string

	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&sc.ID,
		&sc.FlagID,
		&sc.EnvironmentID,
		&sc.ChangeType,
		&sc.ChangeValue,
		&sc.ScheduledAt,
		&sc.ExecutedAt,
		&sc.Status,
		&sc.CreatedBy,
		&sc.CreatedAt,
		&sc.ErrorMessage,
		&userID,
		&userEmail,
		&userName,
		&flagKey,
		&flagName,
		&envName,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	if userID != nil {
		sc.User = &domain.User{
			ID:    *userID,
			Email: *userEmail,
			Name:  *userName,
		}
	}
	if flagKey != nil {
		sc.Flag = &domain.Flag{
			ID:   sc.FlagID,
			Key:  *flagKey,
			Name: *flagName,
		}
	}
	if envName != nil {
		sc.Environment = &domain.Environment{
			ID:   sc.EnvironmentID,
			Name: *envName,
		}
	}

	return &sc, nil
}

// ListByFlag returns scheduled changes for a flag
func (r *ScheduledChangeRepository) ListByFlag(ctx context.Context, flagID uuid.UUID, limit int) ([]domain.ScheduledChange, error) {
	query := `
		SELECT sc.id, sc.flag_id, sc.environment_id, sc.change_type, sc.change_value,
		       sc.scheduled_at, sc.executed_at, sc.status, sc.created_by, sc.created_at, sc.error_message,
		       u.id, u.email, u.name,
		       e.name
		FROM scheduled_changes sc
		LEFT JOIN users u ON sc.created_by = u.id
		LEFT JOIN environments e ON sc.environment_id = e.id
		WHERE sc.flag_id = $1
		ORDER BY sc.scheduled_at DESC
		LIMIT $2
	`

	rows, err := r.db.Pool.Query(ctx, query, flagID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var changes []domain.ScheduledChange
	for rows.Next() {
		var sc domain.ScheduledChange
		var userID *uuid.UUID
		var userEmail, userName *string
		var envName *string

		err := rows.Scan(
			&sc.ID,
			&sc.FlagID,
			&sc.EnvironmentID,
			&sc.ChangeType,
			&sc.ChangeValue,
			&sc.ScheduledAt,
			&sc.ExecutedAt,
			&sc.Status,
			&sc.CreatedBy,
			&sc.CreatedAt,
			&sc.ErrorMessage,
			&userID,
			&userEmail,
			&userName,
			&envName,
		)
		if err != nil {
			return nil, err
		}

		if userID != nil {
			sc.User = &domain.User{
				ID:    *userID,
				Email: *userEmail,
				Name:  *userName,
			}
		}
		if envName != nil {
			sc.Environment = &domain.Environment{
				ID:   sc.EnvironmentID,
				Name: *envName,
			}
		}

		changes = append(changes, sc)
	}

	return changes, nil
}

// ListPending returns all pending scheduled changes that are due
func (r *ScheduledChangeRepository) ListPending(ctx context.Context, before time.Time) ([]domain.ScheduledChange, error) {
	query := `
		SELECT id, flag_id, environment_id, change_type, change_value,
		       scheduled_at, executed_at, status, created_by, created_at, error_message
		FROM scheduled_changes
		WHERE status = 'pending' AND scheduled_at <= $1
		ORDER BY scheduled_at ASC
	`

	rows, err := r.db.Pool.Query(ctx, query, before)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var changes []domain.ScheduledChange
	for rows.Next() {
		var sc domain.ScheduledChange
		err := rows.Scan(
			&sc.ID,
			&sc.FlagID,
			&sc.EnvironmentID,
			&sc.ChangeType,
			&sc.ChangeValue,
			&sc.ScheduledAt,
			&sc.ExecutedAt,
			&sc.Status,
			&sc.CreatedBy,
			&sc.CreatedAt,
			&sc.ErrorMessage,
		)
		if err != nil {
			return nil, err
		}
		changes = append(changes, sc)
	}

	return changes, nil
}

// Cancel cancels a scheduled change
func (r *ScheduledChangeRepository) Cancel(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE scheduled_changes
		SET status = 'cancelled'
		WHERE id = $1 AND status = 'pending'
	`
	result, err := r.db.Pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// MarkExecuted marks a scheduled change as executed
func (r *ScheduledChangeRepository) MarkExecuted(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE scheduled_changes
		SET status = 'executed', executed_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Pool.Exec(ctx, query, id)
	return err
}

// MarkFailed marks a scheduled change as failed
func (r *ScheduledChangeRepository) MarkFailed(ctx context.Context, id uuid.UUID, errorMsg string) error {
	query := `
		UPDATE scheduled_changes
		SET status = 'failed', error_message = $2
		WHERE id = $1
	`
	_, err := r.db.Pool.Exec(ctx, query, id, errorMsg)
	return err
}
