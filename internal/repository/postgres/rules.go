package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/litegate/lite-gate/internal/domain"
)

type RuleRepository struct {
	db *DB
}

func NewRuleRepository(db *DB) *RuleRepository {
	return &RuleRepository{db: db}
}

func (r *RuleRepository) Create(ctx context.Context, input domain.CreateRuleInput) (*domain.Rule, error) {
	// Get next priority
	var maxPriority int
	err := r.db.Pool.QueryRow(ctx, `
		SELECT COALESCE(MAX(priority), -1) + 1
		FROM rules
		WHERE flag_id = $1 AND environment_id = $2
	`, input.FlagID, input.EnvironmentID).Scan(&maxPriority)
	if err != nil {
		return nil, err
	}

	// Encode ServeValue to JSON for JSONB column
	var serveValueJSON []byte
	if input.ServeValue != nil {
		serveValueJSON, err = json.Marshal(input.ServeValue)
		if err != nil {
			return nil, fmt.Errorf("failed to encode serve_value: %w", err)
		}
	}

	var rule domain.Rule
	err = r.db.Pool.QueryRow(ctx, `
		INSERT INTO rules (flag_id, environment_id, priority, name, condition, serve_value, variation_id, rollout_percentage)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, flag_id, environment_id, priority, name, condition, serve_value, variation_id, rollout_percentage, created_at
	`, input.FlagID, input.EnvironmentID, maxPriority, input.Name, input.Condition, serveValueJSON, input.VariationID, input.RolloutPercent).Scan(
		&rule.ID,
		&rule.FlagID,
		&rule.EnvironmentID,
		&rule.Priority,
		&rule.Name,
		&rule.Condition,
		&rule.ServeValue,
		&rule.VariationID,
		&rule.RolloutPercent,
		&rule.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	// Add segment associations
	if len(input.SegmentIDs) > 0 {
		for _, segmentID := range input.SegmentIDs {
			_, err = r.db.Pool.Exec(ctx, `
				INSERT INTO rule_segments (rule_id, segment_id)
				VALUES ($1, $2)
			`, rule.ID, segmentID)
			if err != nil {
				return nil, err
			}
		}
		rule.SegmentIDs = input.SegmentIDs
	}

	return &rule, nil
}

func (r *RuleRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Rule, error) {
	var rule domain.Rule
	err := r.db.Pool.QueryRow(ctx, `
		SELECT id, flag_id, environment_id, priority, name, condition, serve_value, variation_id, rollout_percentage, created_at
		FROM rules
		WHERE id = $1
	`, id).Scan(
		&rule.ID,
		&rule.FlagID,
		&rule.EnvironmentID,
		&rule.Priority,
		&rule.Name,
		&rule.Condition,
		&rule.ServeValue,
		&rule.VariationID,
		&rule.RolloutPercent,
		&rule.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	// Get segment associations
	segmentIDs, err := r.getSegmentIDs(ctx, rule.ID)
	if err != nil {
		return nil, err
	}
	rule.SegmentIDs = segmentIDs

	return &rule, nil
}

func (r *RuleRepository) ListByFlagAndEnv(ctx context.Context, flagID, envID uuid.UUID) ([]domain.Rule, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, flag_id, environment_id, priority, name, condition, serve_value, variation_id, rollout_percentage, created_at
		FROM rules
		WHERE flag_id = $1 AND environment_id = $2
		ORDER BY priority ASC
	`, flagID, envID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rules []domain.Rule
	for rows.Next() {
		var rule domain.Rule
		if err := rows.Scan(
			&rule.ID,
			&rule.FlagID,
			&rule.EnvironmentID,
			&rule.Priority,
			&rule.Name,
			&rule.Condition,
			&rule.ServeValue,
			&rule.VariationID,
			&rule.RolloutPercent,
			&rule.CreatedAt,
		); err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}

	// Get segment IDs for each rule
	for i := range rules {
		segmentIDs, err := r.getSegmentIDs(ctx, rules[i].ID)
		if err != nil {
			return nil, err
		}
		rules[i].SegmentIDs = segmentIDs
	}

	return rules, rows.Err()
}

func (r *RuleRepository) Update(ctx context.Context, id uuid.UUID, input domain.UpdateRuleInput) (*domain.Rule, error) {
	query := "UPDATE rules SET id = id"
	args := []interface{}{}
	argNum := 1

	if input.Name != nil {
		query += fmt.Sprintf(", name = $%d", argNum)
		args = append(args, *input.Name)
		argNum++
	}
	if input.Condition != nil {
		query += fmt.Sprintf(", condition = $%d", argNum)
		args = append(args, *input.Condition)
		argNum++
	}
	if input.ServeValue != nil {
		serveValueJSON, err := json.Marshal(input.ServeValue)
		if err != nil {
			return nil, fmt.Errorf("failed to encode serve_value: %w", err)
		}
		query += fmt.Sprintf(", serve_value = $%d", argNum)
		args = append(args, serveValueJSON)
		argNum++
	}
	if input.VariationID != nil {
		query += fmt.Sprintf(", variation_id = $%d", argNum)
		args = append(args, *input.VariationID)
		argNum++
	}
	if input.RolloutPercent != nil {
		query += fmt.Sprintf(", rollout_percentage = $%d", argNum)
		args = append(args, *input.RolloutPercent)
		argNum++
	}

	query += fmt.Sprintf(" WHERE id = $%d", argNum)
	args = append(args, id)

	_, err := r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	// Update segment associations if provided
	if input.SegmentIDs != nil {
		// Delete existing associations
		_, err = r.db.Pool.Exec(ctx, "DELETE FROM rule_segments WHERE rule_id = $1", id)
		if err != nil {
			return nil, err
		}

		// Add new associations
		for _, segmentID := range input.SegmentIDs {
			_, err = r.db.Pool.Exec(ctx, `
				INSERT INTO rule_segments (rule_id, segment_id)
				VALUES ($1, $2)
			`, id, segmentID)
			if err != nil {
				return nil, err
			}
		}
	}

	return r.GetByID(ctx, id)
}

func (r *RuleRepository) Reorder(ctx context.Context, flagID, envID uuid.UUID, ruleIDs []uuid.UUID) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// First pass: Set all priorities to negative temporary values to avoid unique constraint violations
	// This is necessary because swapping priorities (e.g., 0↔1) would otherwise violate the unique constraint
	for i, ruleID := range ruleIDs {
		_, err = tx.Exec(ctx, `
			UPDATE rules
			SET priority = $1
			WHERE id = $2 AND flag_id = $3 AND environment_id = $4
		`, -(i + 1), ruleID, flagID, envID) // Use negative values: -1, -2, -3, etc.
		if err != nil {
			return err
		}
	}

	// Second pass: Set final positive priorities
	for i, ruleID := range ruleIDs {
		_, err = tx.Exec(ctx, `
			UPDATE rules
			SET priority = $1
			WHERE id = $2 AND flag_id = $3 AND environment_id = $4
		`, i, ruleID, flagID, envID)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *RuleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.db.Pool.Exec(ctx, "DELETE FROM rules WHERE id = $1", id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *RuleRepository) getSegmentIDs(ctx context.Context, ruleID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT segment_id FROM rule_segments WHERE rule_id = $1
	`, ruleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var segmentIDs []uuid.UUID
	for rows.Next() {
		var segmentID uuid.UUID
		if err := rows.Scan(&segmentID); err != nil {
			return nil, err
		}
		segmentIDs = append(segmentIDs, segmentID)
	}

	return segmentIDs, rows.Err()
}
