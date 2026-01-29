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

// UpsertSummary upserts an aggregated summary.
func (r *AnalyticsRepository) UpsertSummary(ctx context.Context, flagID, envID uuid.UUID, periodStart time.Time, periodType domain.PeriodType, evaluations int64, variation string, reason string) error {
	variationJSON, err := json.Marshal(map[string]int64{variation: evaluations})
	if err != nil {
		return err
	}
	reasonJSON, err := json.Marshal(map[string]int64{reason: evaluations})
	if err != nil {
		return err
	}

	_, err = r.db.Pool.Exec(ctx, `
		INSERT INTO evaluation_summaries (
			flag_id, environment_id, period_start, period_type,
			total_evaluations, unique_users, variation_counts, reason_counts
		) VALUES (
			$1, $2, $3, $4, $5, 0, $6::jsonb, $7::jsonb
		)
		ON CONFLICT (flag_id, environment_id, period_start, period_type)
		DO UPDATE SET
			total_evaluations = evaluation_summaries.total_evaluations + EXCLUDED.total_evaluations,
			variation_counts = (
				SELECT jsonb_object_agg(key, COALESCE((evaluation_summaries.variation_counts->>key)::bigint, 0) + COALESCE((EXCLUDED.variation_counts->>key)::bigint, 0))
				FROM jsonb_object_keys(evaluation_summaries.variation_counts || EXCLUDED.variation_counts) AS key
			),
			reason_counts = (
				SELECT jsonb_object_agg(key, COALESCE((evaluation_summaries.reason_counts->>key)::bigint, 0) + COALESCE((EXCLUDED.reason_counts->>key)::bigint, 0))
				FROM jsonb_object_keys(evaluation_summaries.reason_counts || EXCLUDED.reason_counts) AS key
			),
			updated_at = NOW()
	`, flagID, envID, periodStart.Truncate(time.Hour), string(periodType), evaluations, variationJSON, reasonJSON)

	return err
}

// GetFlagStats returns aggregated statistics for a flag in an environment.
func (r *AnalyticsRepository) GetFlagStats(ctx context.Context, flagID, envID uuid.UUID, startTime, endTime time.Time) (*domain.EvaluationStats, error) {
	var stats domain.EvaluationStats
	stats.FlagID = flagID
	stats.EnvironmentID = envID
	stats.PeriodStart = startTime

	err := r.db.Pool.QueryRow(ctx, `
		SELECT
			COALESCE(SUM(total_evaluations), 0) as total_evaluations,
			COALESCE(SUM(unique_users), 0) as unique_users
		FROM evaluation_summaries
		WHERE flag_id = $1 AND environment_id = $2
		  AND period_start >= $3 AND period_start < $4
	`, flagID, envID, startTime, endTime).Scan(&stats.TotalEvaluations, &stats.UniqueUsers)
	if err != nil {
		return nil, err
	}

	// Aggregate variation counts
	rows, err := r.db.Pool.Query(ctx, `
		SELECT key, SUM(value::bigint) as total
		FROM evaluation_summaries,
		     jsonb_each_text(variation_counts)
		WHERE flag_id = $1 AND environment_id = $2
		  AND period_start >= $3 AND period_start < $4
		GROUP BY key
	`, flagID, envID, startTime, endTime)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats.VariationCounts = make(map[string]int64)
	for rows.Next() {
		var key string
		var count int64
		if err := rows.Scan(&key, &count); err != nil {
			return nil, err
		}
		stats.VariationCounts[key] = count
	}

	// Aggregate reason counts
	rows2, err := r.db.Pool.Query(ctx, `
		SELECT key, SUM(value::bigint) as total
		FROM evaluation_summaries,
		     jsonb_each_text(reason_counts)
		WHERE flag_id = $1 AND environment_id = $2
		  AND period_start >= $3 AND period_start < $4
		GROUP BY key
	`, flagID, envID, startTime, endTime)
	if err != nil {
		return nil, err
	}
	defer rows2.Close()

	stats.ReasonCounts = make(map[string]int64)
	for rows2.Next() {
		var key string
		var count int64
		if err := rows2.Scan(&key, &count); err != nil {
			return nil, err
		}
		stats.ReasonCounts[key] = count
	}

	return &stats, nil
}

// GetBatchFlagStats returns aggregated statistics for multiple flags.
func (r *AnalyticsRepository) GetBatchFlagStats(ctx context.Context, flagIDs []uuid.UUID, envID uuid.UUID, startTime, endTime time.Time) (map[uuid.UUID]*domain.EvaluationStats, error) {
	if len(flagIDs) == 0 {
		return make(map[uuid.UUID]*domain.EvaluationStats), nil
	}

	result := make(map[uuid.UUID]*domain.EvaluationStats, len(flagIDs))
	for _, fid := range flagIDs {
		result[fid] = &domain.EvaluationStats{
			FlagID:          fid,
			EnvironmentID:   envID,
			PeriodStart:     startTime,
			VariationCounts: make(map[string]int64),
			ReasonCounts:    make(map[string]int64),
		}
	}

	// Get totals
	rows, err := r.db.Pool.Query(ctx, `
		SELECT
			flag_id,
			COALESCE(SUM(total_evaluations), 0) as total_evaluations,
			COALESCE(SUM(unique_users), 0) as unique_users
		FROM evaluation_summaries
		WHERE flag_id = ANY($1) AND environment_id = $2
		  AND period_start >= $3 AND period_start < $4
		GROUP BY flag_id
	`, flagIDs, envID, startTime, endTime)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var flagID uuid.UUID
		var total, unique int64
		if err := rows.Scan(&flagID, &total, &unique); err != nil {
			return nil, err
		}
		if stats, ok := result[flagID]; ok {
			stats.TotalEvaluations = total
			stats.UniqueUsers = unique
		}
	}

	// Get variation counts
	rows2, err := r.db.Pool.Query(ctx, `
		SELECT flag_id, key, SUM(value::bigint) as total
		FROM evaluation_summaries,
		     jsonb_each_text(variation_counts)
		WHERE flag_id = ANY($1) AND environment_id = $2
		  AND period_start >= $3 AND period_start < $4
		GROUP BY flag_id, key
	`, flagIDs, envID, startTime, endTime)
	if err != nil {
		return nil, err
	}
	defer rows2.Close()

	for rows2.Next() {
		var flagID uuid.UUID
		var key string
		var count int64
		if err := rows2.Scan(&flagID, &key, &count); err != nil {
			return nil, err
		}
		if stats, ok := result[flagID]; ok {
			stats.VariationCounts[key] = count
		}
	}

	return result, nil
}

// GetProjectSummary returns a summary of analytics for a project.
func (r *AnalyticsRepository) GetProjectSummary(ctx context.Context, projectID uuid.UUID, envID *uuid.UUID, startTime, endTime time.Time) (*domain.AnalyticsSummary, error) {
	var summary domain.AnalyticsSummary

	var err error
	if envID != nil {
		err = r.db.Pool.QueryRow(ctx, `
			SELECT
				COALESCE(SUM(s.total_evaluations), 0) as total_evaluations,
				COALESCE(SUM(s.unique_users), 0) as unique_users,
				COUNT(DISTINCT s.flag_id) as active_flags
			FROM evaluation_summaries s
			JOIN environments env ON s.environment_id = env.id
			WHERE env.project_id = $1 AND s.environment_id = $2
			  AND s.period_start >= $3 AND s.period_start < $4
		`, projectID, *envID, startTime, endTime).Scan(&summary.TotalEvaluations, &summary.UniqueUsers, &summary.ActiveFlags)
	} else {
		err = r.db.Pool.QueryRow(ctx, `
			SELECT
				COALESCE(SUM(s.total_evaluations), 0) as total_evaluations,
				COALESCE(SUM(s.unique_users), 0) as unique_users,
				COUNT(DISTINCT s.flag_id) as active_flags
			FROM evaluation_summaries s
			JOIN environments env ON s.environment_id = env.id
			WHERE env.project_id = $1
			  AND s.period_start >= $2 AND s.period_start < $3
		`, projectID, startTime, endTime).Scan(&summary.TotalEvaluations, &summary.UniqueUsers, &summary.ActiveFlags)
	}
	if err != nil {
		return nil, err
	}

	topFlags, err := r.GetTopFlags(ctx, projectID, envID, startTime, endTime, 10)
	if err != nil {
		return nil, err
	}
	summary.TopFlags = topFlags

	return &summary, nil
}

// GetTopFlags returns the most used flags in a project.
func (r *AnalyticsRepository) GetTopFlags(ctx context.Context, projectID uuid.UUID, envID *uuid.UUID, startTime, endTime time.Time, limit int) ([]domain.FlagUsage, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}

	var query string
	var args []interface{}

	if envID != nil {
		query = `
			SELECT
				f.id, f.key, f.name,
				COALESCE(SUM(s.total_evaluations), 0) as evaluations,
				COALESCE(SUM(s.unique_users), 0) as unique_users
			FROM flags f
			JOIN environments env ON f.project_id = env.project_id
			LEFT JOIN evaluation_summaries s ON f.id = s.flag_id AND s.environment_id = env.id
			  AND s.period_start >= $3 AND s.period_start < $4
			WHERE env.project_id = $1 AND env.id = $2
			GROUP BY f.id, f.key, f.name
			ORDER BY evaluations DESC
			LIMIT $5
		`
		args = []interface{}{projectID, *envID, startTime, endTime, limit}
	} else {
		query = `
			SELECT
				f.id, f.key, f.name,
				COALESCE(SUM(s.total_evaluations), 0) as evaluations,
				COALESCE(SUM(s.unique_users), 0) as unique_users
			FROM flags f
			JOIN environments env ON f.project_id = env.project_id
			LEFT JOIN evaluation_summaries s ON f.id = s.flag_id AND s.environment_id = env.id
			  AND s.period_start >= $2 AND s.period_start < $3
			WHERE env.project_id = $1
			GROUP BY f.id, f.key, f.name
			ORDER BY evaluations DESC
			LIMIT $4
		`
		args = []interface{}{projectID, startTime, endTime, limit}
	}

	rows, err := r.db.Pool.Query(ctx, query, args...)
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
			date_trunc($1, period_start) as bucket,
			SUM(total_evaluations) as count
		FROM evaluation_summaries
		WHERE flag_id = $2 AND environment_id = $3
		  AND period_start >= $4 AND period_start < $5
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

// DeleteOldSummaries deletes summaries older than the specified time.
func (r *AnalyticsRepository) DeleteOldSummaries(ctx context.Context, before time.Time) (int64, error) {
	result, err := r.db.Pool.Exec(ctx, `
		DELETE FROM evaluation_summaries WHERE period_start < $1
	`, before)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

// AggregateHourlyToDaily rolls up hourly summaries into daily summaries.
// Note: unique_users is set to 0 for daily aggregates because summing hourly
// unique users would overcount (the same user can appear in multiple hours).
// Accurate daily unique user counts would require storing user keys or using
// probabilistic data structures like HyperLogLog.
func (r *AnalyticsRepository) AggregateHourlyToDaily(ctx context.Context, before time.Time) error {
	_, err := r.db.Pool.Exec(ctx, `
		INSERT INTO evaluation_summaries (
			flag_id, environment_id, period_start, period_type,
			total_evaluations, unique_users, variation_counts, reason_counts
		)
		SELECT
			flag_id, environment_id,
			date_trunc('day', period_start) as day_start,
			'day' as period_type,
			SUM(total_evaluations),
			0, -- unique_users cannot be accurately aggregated from hourly data
			(
				SELECT jsonb_object_agg(key, total)
				FROM (
					SELECT key, SUM(value::bigint) as total
					FROM evaluation_summaries s2,
					     jsonb_each_text(s2.variation_counts)
					WHERE s2.flag_id = s.flag_id
					  AND s2.environment_id = s.environment_id
					  AND date_trunc('day', s2.period_start) = date_trunc('day', s.period_start)
					  AND s2.period_type = 'hour'
					GROUP BY key
				) agg
			),
			(
				SELECT jsonb_object_agg(key, total)
				FROM (
					SELECT key, SUM(value::bigint) as total
					FROM evaluation_summaries s2,
					     jsonb_each_text(s2.reason_counts)
					WHERE s2.flag_id = s.flag_id
					  AND s2.environment_id = s.environment_id
					  AND date_trunc('day', s2.period_start) = date_trunc('day', s.period_start)
					  AND s2.period_type = 'hour'
					GROUP BY key
				) agg
			)
		FROM evaluation_summaries s
		WHERE period_type = 'hour' AND period_start < $1
		GROUP BY flag_id, environment_id, date_trunc('day', period_start)
		ON CONFLICT (flag_id, environment_id, period_start, period_type) DO NOTHING
	`, before)
	if err != nil {
		return err
	}

	// Delete the hourly summaries that were rolled up
	_, err = r.db.Pool.Exec(ctx, `
		DELETE FROM evaluation_summaries
		WHERE period_type = 'hour' AND period_start < $1
	`, before)

	return err
}
