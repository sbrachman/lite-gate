package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/litegate/lite-gate/internal/domain"
)

type SegmentRepository struct {
	db *DB
}

func NewSegmentRepository(db *DB) *SegmentRepository {
	return &SegmentRepository{db: db}
}

func (r *SegmentRepository) Create(ctx context.Context, input domain.CreateSegmentInput) (*domain.Segment, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var segment domain.Segment
	err = tx.QueryRow(ctx, `
		INSERT INTO segments (project_id, key, name, description)
		VALUES ($1, $2, $3, $4)
		RETURNING id, project_id, key, name, description, created_at, updated_at
	`, input.ProjectID, input.Key, input.Name, input.Description).Scan(
		&segment.ID,
		&segment.ProjectID,
		&segment.Key,
		&segment.Name,
		&segment.Description,
		&segment.CreatedAt,
		&segment.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	// Create segment rules
	for i, rule := range input.Rules {
		var sr domain.SegmentRule
		err = tx.QueryRow(ctx, `
			INSERT INTO segment_rules (segment_id, condition, priority)
			VALUES ($1, $2, $3)
			RETURNING id, segment_id, condition, priority
		`, segment.ID, rule.Condition, i).Scan(
			&sr.ID,
			&sr.SegmentID,
			&sr.Condition,
			&sr.Priority,
		)
		if err != nil {
			return nil, err
		}
		segment.Rules = append(segment.Rules, sr)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &segment, nil
}

func (r *SegmentRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Segment, error) {
	var segment domain.Segment
	err := r.db.Pool.QueryRow(ctx, `
		SELECT id, project_id, key, name, description, created_at, updated_at
		FROM segments
		WHERE id = $1
	`, id).Scan(
		&segment.ID,
		&segment.ProjectID,
		&segment.Key,
		&segment.Name,
		&segment.Description,
		&segment.CreatedAt,
		&segment.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	// Get segment rules
	rules, err := r.getSegmentRules(ctx, segment.ID)
	if err != nil {
		return nil, err
	}
	segment.Rules = rules

	return &segment, nil
}

func (r *SegmentRepository) GetByKey(ctx context.Context, projectID uuid.UUID, key string) (*domain.Segment, error) {
	var segment domain.Segment
	err := r.db.Pool.QueryRow(ctx, `
		SELECT id, project_id, key, name, description, created_at, updated_at
		FROM segments
		WHERE project_id = $1 AND key = $2
	`, projectID, key).Scan(
		&segment.ID,
		&segment.ProjectID,
		&segment.Key,
		&segment.Name,
		&segment.Description,
		&segment.CreatedAt,
		&segment.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	rules, err := r.getSegmentRules(ctx, segment.ID)
	if err != nil {
		return nil, err
	}
	segment.Rules = rules

	return &segment, nil
}

func (r *SegmentRepository) ListByProject(ctx context.Context, projectID uuid.UUID) ([]domain.Segment, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, project_id, key, name, description, created_at, updated_at
		FROM segments
		WHERE project_id = $1
		ORDER BY created_at DESC
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var segments []domain.Segment
	for rows.Next() {
		var segment domain.Segment
		if err := rows.Scan(
			&segment.ID,
			&segment.ProjectID,
			&segment.Key,
			&segment.Name,
			&segment.Description,
			&segment.CreatedAt,
			&segment.UpdatedAt,
		); err != nil {
			return nil, err
		}
		segments = append(segments, segment)
	}

	// Get rules for each segment
	for i := range segments {
		rules, err := r.getSegmentRules(ctx, segments[i].ID)
		if err != nil {
			return nil, err
		}
		segments[i].Rules = rules
	}

	return segments, rows.Err()
}

func (r *SegmentRepository) Update(ctx context.Context, id uuid.UUID, input domain.UpdateSegmentInput) (*domain.Segment, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	query := "UPDATE segments SET updated_at = NOW()"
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

	query += fmt.Sprintf(" WHERE id = $%d", argNum)
	args = append(args, id)

	_, err = tx.Exec(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	// Update rules if provided
	if input.Rules != nil {
		// Delete existing rules
		_, err = tx.Exec(ctx, "DELETE FROM segment_rules WHERE segment_id = $1", id)
		if err != nil {
			return nil, err
		}

		// Add new rules
		for i, rule := range input.Rules {
			_, err = tx.Exec(ctx, `
				INSERT INTO segment_rules (segment_id, condition, priority)
				VALUES ($1, $2, $3)
			`, id, rule.Condition, i)
			if err != nil {
				return nil, err
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return r.GetByID(ctx, id)
}

func (r *SegmentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.db.Pool.Exec(ctx, "DELETE FROM segments WHERE id = $1", id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *SegmentRepository) GetByIDs(ctx context.Context, ids []uuid.UUID) ([]domain.Segment, error) {
	if len(ids) == 0 {
		return []domain.Segment{}, nil
	}

	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, project_id, key, name, description, created_at, updated_at
		FROM segments
		WHERE id = ANY($1)
	`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var segments []domain.Segment
	for rows.Next() {
		var segment domain.Segment
		if err := rows.Scan(
			&segment.ID,
			&segment.ProjectID,
			&segment.Key,
			&segment.Name,
			&segment.Description,
			&segment.CreatedAt,
			&segment.UpdatedAt,
		); err != nil {
			return nil, err
		}
		segments = append(segments, segment)
	}

	for i := range segments {
		rules, err := r.getSegmentRules(ctx, segments[i].ID)
		if err != nil {
			return nil, err
		}
		segments[i].Rules = rules
	}

	return segments, rows.Err()
}

func (r *SegmentRepository) getSegmentRules(ctx context.Context, segmentID uuid.UUID) ([]domain.SegmentRule, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, segment_id, condition, priority
		FROM segment_rules
		WHERE segment_id = $1
		ORDER BY priority ASC
	`, segmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rules []domain.SegmentRule
	for rows.Next() {
		var rule domain.SegmentRule
		if err := rows.Scan(&rule.ID, &rule.SegmentID, &rule.Condition, &rule.Priority); err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}

	return rules, rows.Err()
}
