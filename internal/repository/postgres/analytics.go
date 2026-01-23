package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
)

// AnalyticsRepository implements the analytics repository using PostgreSQL.
type AnalyticsRepository struct {
	db *DB
}

// NewAnalyticsRepository creates a new analytics repository.
func NewAnalyticsRepository(db *DB) *AnalyticsRepository {
	return &AnalyticsRepository{db: db}
}

// RecordEvaluation records a single evaluation event.
func (r *AnalyticsRepository) RecordEvaluation(ctx context.Context, input domain.RecordEvaluationInput) error {
	variationJSON, err := json.Marshal(input.VariationValue)
	if err != nil {
		return err
	}

	_, err = r.db.Pool.Exec(ctx, `
		INSERT INTO evaluation_events (
			flag_id, environment_id, user_key, variation_value,
			rule_id, reason, flag_key, environment_key
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, input.FlagID, input.EnvironmentID, input.UserKey, variationJSON,
		input.RuleID, string(input.Reason), input.FlagKey, input.EnvironmentKey)

	return err
}

// RecordEvaluationsBatch records multiple evaluation events in a single transaction.
func (r *AnalyticsRepository) RecordEvaluationsBatch(ctx context.Context, inputs []domain.RecordEvaluationInput) error {
	if len(inputs) == 0 {
		return nil
	}

	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, input := range inputs {
		variationJSON, err := json.Marshal(input.VariationValue)
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO evaluation_events (
				flag_id, environment_id, user_key, variation_value,
				rule_id, reason, flag_key, environment_key
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`, input.FlagID, input.EnvironmentID, input.UserKey, variationJSON,
			input.RuleID, string(input.Reason), input.FlagKey, input.EnvironmentKey)

		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

// ListEvaluations returns evaluation events matching the query.
func (r *AnalyticsRepository) ListEvaluations(ctx context.Context, query domain.AnalyticsQuery) ([]domain.EvaluationEvent, error) {
	limit := query.Limit
	if limit <= 0 || limit > 1000 {
		limit = 100
	}

	args := []interface{}{query.StartTime, query.EndTime, limit}
	whereClause := "WHERE evaluated_at >= $1 AND evaluated_at <= $2"
	argNum := 4

	if query.FlagID != nil {
		whereClause += " AND flag_id = $" + string(rune('0'+argNum))
		args = append(args, *query.FlagID)
		argNum++
	}

	if query.EnvironmentID != nil {
		whereClause += " AND environment_id = $" + string(rune('0'+argNum))
		args = append(args, *query.EnvironmentID)
		argNum++
	}

	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, flag_id, environment_id, user_key, variation_value,
		       rule_id, reason, evaluated_at, flag_key, environment_key
		FROM evaluation_events
		`+whereClause+`
		ORDER BY evaluated_at DESC
		LIMIT $3
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []domain.EvaluationEvent
	for rows.Next() {
		var e domain.EvaluationEvent
		var variationJSON []byte
		var reason string

		err := rows.Scan(
			&e.ID, &e.FlagID, &e.EnvironmentID, &e.UserKey, &variationJSON,
			&e.RuleID, &reason, &e.EvaluatedAt, &e.FlagKey, &e.EnvironmentKey,
		)
		if err != nil {
			return nil, err
		}

		json.Unmarshal(variationJSON, &e.VariationValue)
		e.Reason = domain.EvaluationReason(reason)
		events = append(events, e)
	}

	return events, rows.Err()
}

// GetFlagStats returns aggregated statistics for a flag in an environment.
func (r *AnalyticsRepository) GetFlagStats(ctx context.Context, flagID, envID uuid.UUID, startTime, endTime time.Time) (*domain.EvaluationStats, error) {
	var stats domain.EvaluationStats
	stats.FlagID = flagID
	stats.EnvironmentID = envID
	stats.PeriodStart = startTime

	// Get total evaluations and unique users
	err := r.db.Pool.QueryRow(ctx, `
		SELECT
			COUNT(*) as total_evaluations,
			COUNT(DISTINCT user_key) as unique_users
		FROM evaluation_events
		WHERE flag_id = $1 AND environment_id = $2
		  AND evaluated_at >= $3 AND evaluated_at <= $4
	`, flagID, envID, startTime, endTime).Scan(&stats.TotalEvaluations, &stats.UniqueUsers)
	if err != nil {
		return nil, err
	}

	// Get variation counts
	rows, err := r.db.Pool.Query(ctx, `
		SELECT variation_value::text, COUNT(*) as count
		FROM evaluation_events
		WHERE flag_id = $1 AND environment_id = $2
		  AND evaluated_at >= $3 AND evaluated_at <= $4
		GROUP BY variation_value
	`, flagID, envID, startTime, endTime)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats.VariationCounts = make(map[string]int64)
	for rows.Next() {
		var variation string
		var count int64
		if err := rows.Scan(&variation, &count); err != nil {
			return nil, err
		}
		stats.VariationCounts[variation] = count
	}

	// Get reason counts
	rows2, err := r.db.Pool.Query(ctx, `
		SELECT reason, COUNT(*) as count
		FROM evaluation_events
		WHERE flag_id = $1 AND environment_id = $2
		  AND evaluated_at >= $3 AND evaluated_at <= $4
		GROUP BY reason
	`, flagID, envID, startTime, endTime)
	if err != nil {
		return nil, err
	}
	defer rows2.Close()

	stats.ReasonCounts = make(map[string]int64)
	for rows2.Next() {
		var reason string
		var count int64
		if err := rows2.Scan(&reason, &count); err != nil {
			return nil, err
		}
		stats.ReasonCounts[reason] = count
	}

	return &stats, nil
}

// GetProjectSummary returns a summary of analytics for a project.
func (r *AnalyticsRepository) GetProjectSummary(ctx context.Context, projectID uuid.UUID, startTime, endTime time.Time) (*domain.AnalyticsSummary, error) {
	var summary domain.AnalyticsSummary

	// Get total evaluations and unique users
	err := r.db.Pool.QueryRow(ctx, `
		SELECT
			COUNT(*) as total_evaluations,
			COUNT(DISTINCT user_key) as unique_users,
			COUNT(DISTINCT e.flag_id) as active_flags
		FROM evaluation_events e
		JOIN environments env ON e.environment_id = env.id
		WHERE env.project_id = $1
		  AND e.evaluated_at >= $2 AND e.evaluated_at <= $3
	`, projectID, startTime, endTime).Scan(&summary.TotalEvaluations, &summary.UniqueUsers, &summary.ActiveFlags)
	if err != nil {
		return nil, err
	}

	// Get top flags
	topFlags, err := r.GetTopFlags(ctx, projectID, startTime, endTime, 10)
	if err != nil {
		return nil, err
	}
	summary.TopFlags = topFlags

	return &summary, nil
}

// GetTopFlags returns the most used flags in a project.
func (r *AnalyticsRepository) GetTopFlags(ctx context.Context, projectID uuid.UUID, startTime, endTime time.Time, limit int) ([]domain.FlagUsage, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}

	rows, err := r.db.Pool.Query(ctx, `
		SELECT
			f.id, f.key, f.name,
			COUNT(*) as evaluations,
			COUNT(DISTINCT e.user_key) as unique_users
		FROM evaluation_events e
		JOIN flags f ON e.flag_id = f.id
		JOIN environments env ON e.environment_id = env.id
		WHERE env.project_id = $1
		  AND e.evaluated_at >= $2 AND e.evaluated_at <= $3
		GROUP BY f.id, f.key, f.name
		ORDER BY evaluations DESC
		LIMIT $4
	`, projectID, startTime, endTime, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var flags []domain.FlagUsage
	for rows.Next() {
		var f domain.FlagUsage
		if err := rows.Scan(&f.FlagID, &f.FlagKey, &f.FlagName, &f.Evaluations, &f.UniqueUsers); err != nil {
			return nil, err
		}
		flags = append(flags, f)
	}

	return flags, rows.Err()
}

// GetEvaluationTimeSeries returns evaluation counts over time.
func (r *AnalyticsRepository) GetEvaluationTimeSeries(ctx context.Context, flagID, envID uuid.UUID, startTime, endTime time.Time, granularity domain.PeriodType) ([]domain.TimeSeriesPoint, error) {
	var interval string
	switch granularity {
	case domain.PeriodHour:
		interval = "hour"
	case domain.PeriodDay:
		interval = "day"
	case domain.PeriodWeek:
		interval = "week"
	default:
		interval = "hour"
	}

	rows, err := r.db.Pool.Query(ctx, `
		SELECT
			date_trunc($1, evaluated_at) as bucket,
			COUNT(*) as count
		FROM evaluation_events
		WHERE flag_id = $2 AND environment_id = $3
		  AND evaluated_at >= $4 AND evaluated_at <= $5
		GROUP BY bucket
		ORDER BY bucket ASC
	`, interval, flagID, envID, startTime, endTime)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var points []domain.TimeSeriesPoint
	for rows.Next() {
		var p domain.TimeSeriesPoint
		if err := rows.Scan(&p.Timestamp, &p.Value); err != nil {
			return nil, err
		}
		points = append(points, p)
	}

	return points, rows.Err()
}

// DeleteOldEvents deletes evaluation events older than the specified time.
func (r *AnalyticsRepository) DeleteOldEvents(ctx context.Context, before time.Time) (int64, error) {
	result, err := r.db.Pool.Exec(ctx, `
		DELETE FROM evaluation_events WHERE evaluated_at < $1
	`, before)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}
