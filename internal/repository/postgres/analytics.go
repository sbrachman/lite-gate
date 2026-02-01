package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/repository"
)

// AnalyticsRepository implements the analytics repository using PostgreSQL.
type AnalyticsRepository struct {
	db *DB
}

// NewAnalyticsRepository creates a new analytics repository.
func NewAnalyticsRepository(db *DB) *AnalyticsRepository {
	return &AnalyticsRepository{db: db}
}

func (r *AnalyticsRepository) UpsertSummary(ctx context.Context, flagID, envID uuid.UUID, periodStart time.Time, periodType domain.PeriodType, evaluations int64, variation, reason string) error {
	return r.BatchUpsertSummaries(ctx, []domain.SummaryRow{{FlagID: flagID, EnvironmentID: envID, PeriodStart: periodStart, PeriodType: periodType, TotalEvaluations: evaluations, VariationCounts: map[string]int64{variation: evaluations}, ReasonCounts: map[string]int64{reason: evaluations}}})
}

func (r *AnalyticsRepository) BatchUpsertSummaries(ctx context.Context, rows []domain.SummaryRow) error {
	if len(rows) == 0 {
		return nil
	}
	const q = `INSERT INTO evaluation_summaries (flag_id, environment_id, period_start, period_type, total_evaluations, unique_users, variation_counts, reason_counts) 
	           VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, $8::jsonb) ON CONFLICT (flag_id, environment_id, period_start, period_type) 
	           DO UPDATE SET total_evaluations = evaluation_summaries.total_evaluations + EXCLUDED.total_evaluations,
	           unique_users = evaluation_summaries.unique_users + EXCLUDED.unique_users,
	           variation_counts = (SELECT jsonb_object_agg(k, COALESCE((evaluation_summaries.variation_counts->>k)::bigint, 0) + COALESCE((EXCLUDED.variation_counts->>k)::bigint, 0)) FROM jsonb_object_keys(evaluation_summaries.variation_counts || EXCLUDED.variation_counts) AS k),
	           reason_counts = (SELECT jsonb_object_agg(k, COALESCE((evaluation_summaries.reason_counts->>k)::bigint, 0) + COALESCE((EXCLUDED.reason_counts->>k)::bigint, 0)) FROM jsonb_object_keys(evaluation_summaries.reason_counts || EXCLUDED.reason_counts) AS k), updated_at = NOW()`
	return r.db.Transaction(ctx, func(tx repository.DBExecutor) error {
		for _, row := range rows {
			vJ, _ := json.Marshal(row.VariationCounts)
			rJ, _ := json.Marshal(row.ReasonCounts)
			if _, err := tx.Exec(ctx, q, row.FlagID, row.EnvironmentID, row.PeriodStart.Truncate(time.Hour), string(row.PeriodType), row.TotalEvaluations, row.UniqueUsers, vJ, rJ); err != nil {
				return err
			}
		}
		return nil
	})
}

// GetFlagStats returns aggregated statistics for a flag in an environment.
func (r *AnalyticsRepository) GetFlagStats(ctx context.Context, flagID, envID uuid.UUID, startTime, endTime time.Time) (*domain.EvaluationStats, error) {
	var stats domain.EvaluationStats
	stats.FlagID, stats.EnvironmentID, stats.PeriodStart = flagID, envID, startTime
	var varJSON, reasonJSON []byte

	err := r.db.Pool.QueryRow(ctx, `
		SELECT 
			COALESCE(SUM(total_evaluations), 0), COALESCE(SUM(unique_users), 0),
			(SELECT jsonb_object_agg(k, v) FROM (SELECT k, SUM(v::bigint) v FROM evaluation_summaries, jsonb_each_text(variation_counts) as t(k,v) WHERE flag_id=$1 AND environment_id=$2 AND period_start>=$3 AND period_start<$4 GROUP BY k) t),
			(SELECT jsonb_object_agg(k, v) FROM (SELECT k, SUM(v::bigint) v FROM evaluation_summaries, jsonb_each_text(reason_counts) as t(k,v) WHERE flag_id=$1 AND environment_id=$2 AND period_start>=$3 AND period_start<$4 GROUP BY k) t)
		FROM evaluation_summaries WHERE flag_id=$1 AND environment_id=$2 AND period_start>=$3 AND period_start<$4
	`, flagID, envID, startTime, endTime).Scan(&stats.TotalEvaluations, &stats.UniqueUsers, &varJSON, &reasonJSON)
	if err != nil {
		return nil, err
	}

	if varJSON != nil {
		json.Unmarshal(varJSON, &stats.VariationCounts)
	}
	if reasonJSON != nil {
		json.Unmarshal(reasonJSON, &stats.ReasonCounts)
	}
	if stats.VariationCounts == nil {
		stats.VariationCounts = make(map[string]int64)
	}
	if stats.ReasonCounts == nil {
		stats.ReasonCounts = make(map[string]int64)
	}
	return &stats, nil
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

	topFlags, err := r.GetTopFlags(ctx, projectID, envID, startTime, endTime, 50)
	if err != nil {
		return nil, err
	}
	summary.TopFlags = topFlags

	// Get overall evaluations over time for the project
	var tsQuery string
	var tsArgs []interface{}
	if envID != nil {
		tsQuery = `
			SELECT date_trunc('hour', period_start) as bucket, SUM(total_evaluations)
			FROM evaluation_summaries s
			JOIN environments env ON s.environment_id = env.id
			WHERE env.project_id = $1 AND s.environment_id = $2
			  AND s.period_start >= $3 AND s.period_start < $4
			GROUP BY bucket ORDER BY bucket ASC
		`
		tsArgs = []interface{}{projectID, *envID, startTime, endTime}
	} else {
		tsQuery = `
			SELECT date_trunc('hour', period_start) as bucket, SUM(total_evaluations)
			FROM evaluation_summaries s
			JOIN environments env ON s.environment_id = env.id
			WHERE env.project_id = $1
			  AND s.period_start >= $2 AND s.period_start < $3
			GROUP BY bucket ORDER BY bucket ASC
		`
		tsArgs = []interface{}{projectID, startTime, endTime}
	}

	tsRows, err := r.db.Pool.Query(ctx, tsQuery, tsArgs...)
	if err != nil {
		return nil, err
	}
	defer tsRows.Close()

	if summary.EvaluationsOverTime == nil {
		summary.EvaluationsOverTime = make([]domain.TimeSeriesPoint, 0)
	}

	for tsRows.Next() {
		var p domain.TimeSeriesPoint
		if err := tsRows.Scan(&p.Timestamp, &p.Value); err != nil {
			return nil, err
		}
		summary.EvaluationsOverTime = append(summary.EvaluationsOverTime, p)
	}

	return &summary, nil
}

func (r *AnalyticsRepository) GetTopFlags(ctx context.Context, projectID uuid.UUID, envID *uuid.UUID, startTime, endTime time.Time, limit int) ([]domain.FlagUsage, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}

	query := `
		WITH flag_stats AS (
			SELECT 
				f.id, f.key, f.name,
				COALESCE(SUM(s.total_evaluations), 0) as evaluations,
				COALESCE(SUM(s.unique_users), 0) as unique_users
			FROM flags f
			JOIN environments env ON f.project_id = env.project_id
			LEFT JOIN evaluation_summaries s ON f.id = s.flag_id AND s.environment_id = env.id
				AND s.period_start >= $2 AND s.period_start < $3
			WHERE f.project_id = $1 ` + func() string {
		if envID != nil {
			return "AND env.id = $5 "
		}
		return ""
	}() + `
			GROUP BY f.id, f.key, f.name
			ORDER BY evaluations DESC
			LIMIT $4
		)
		SELECT 
			fs.*,
			(
				SELECT jsonb_object_agg(key, total)
				FROM (
					SELECT key, SUM(value::bigint) as total
					FROM evaluation_summaries s2, jsonb_each_text(variation_counts)
					WHERE s2.flag_id = fs.id
						AND s2.period_start >= $2 AND s2.period_start < $3
						` + func() string {
		if envID != nil {
			return "AND s2.environment_id = $5 "
		}
		return ""
	}() + `
					GROUP BY key
				) v
			) as variation_counts
		FROM flag_stats fs`

	args := []interface{}{projectID, startTime, endTime, limit}
	if envID != nil {
		args = append(args, *envID)
	}

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	flags := make([]domain.FlagUsage, 0)
	for rows.Next() {
		var f domain.FlagUsage
		var varJSON []byte
		if err := rows.Scan(&f.FlagID, &f.FlagKey, &f.FlagName, &f.Evaluations, &f.UniqueUsers, &varJSON); err != nil {
			return nil, err
		}
		if varJSON != nil {
			json.Unmarshal(varJSON, &f.VariationCounts)
		}
		if f.VariationCounts == nil {
			f.VariationCounts = make(map[string]int64)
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
