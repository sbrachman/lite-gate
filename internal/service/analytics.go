package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/logger"
	"github.com/litegate/lite-gate/internal/repository"
)

// AnalyticsService handles flag evaluation analytics.
type AnalyticsService struct {
	repo     repository.AnalyticsRepository
	flagRepo repository.FlagRepository
}

// NewAnalyticsService creates a new analytics service.
func NewAnalyticsService(repo repository.AnalyticsRepository) *AnalyticsService {
	return &AnalyticsService{
		repo: repo,
	}
}

// NewAnalyticsServiceWithFlagRepo creates an analytics service with flag repository for SDK event resolution.
func NewAnalyticsServiceWithFlagRepo(repo repository.AnalyticsRepository, flagRepo repository.FlagRepository) *AnalyticsService {
	return &AnalyticsService{
		repo:     repo,
		flagRepo: flagRepo,
	}
}

// RecordEvaluation records a flag evaluation by upserting a summary.
func (s *AnalyticsService) RecordEvaluation(ctx context.Context, input domain.RecordEvaluationInput) {
	variationStr := fmt.Sprintf("%v", input.VariationValue)
	err := s.repo.UpsertSummary(ctx, input.FlagID, input.EnvironmentID, time.Now().Truncate(time.Hour), domain.PeriodHour, 1, variationStr, string(input.Reason))
	if err != nil {
		logger.Error("Failed to record evaluation", "error", err, "flagID", input.FlagID)
	}
}

// ReceiveEvents processes batched evaluation events from SDKs.
func (s *AnalyticsService) ReceiveEvents(ctx context.Context, envID, projectID uuid.UUID, batch domain.SDKEventBatch) error {
	if s.flagRepo == nil {
		return fmt.Errorf("flag repository not configured")
	}
	type aggKey struct {
		f string
		t time.Time
	}
	type stats struct {
		v, r map[string]int64
		u    map[string]struct{}
		n    int64
	}
	aggs := make(map[aggKey]*stats)
	for _, e := range batch.Events {
		k := aggKey{e.FlagKey, e.Timestamp.Truncate(time.Hour)}
		st, ok := aggs[k]
		if !ok {
			st = &stats{
				v: make(map[string]int64),
				r: make(map[string]int64),
				u: make(map[string]struct{}),
			}
			aggs[k] = st
		}
		st.v[e.Variation]++
		st.r[e.Reason]++
		if e.UserKey != "" {
			st.u[e.UserKey] = struct{}{}
		}
		st.n++
	}
	var rows []domain.SummaryRow
	for k, st := range aggs {
		f, err := s.flagRepo.GetByKey(ctx, projectID, k.f)
		if err != nil {
			logger.Warn("Skipping analytics for unknown flag", "flagKey", k.f, "projectId", projectID, "error", err)
			continue
		}
		rows = append(rows, domain.SummaryRow{
			FlagID:           f.ID,
			EnvironmentID:    envID,
			PeriodStart:      k.t,
			PeriodType:       domain.PeriodHour,
			TotalEvaluations: st.n,
			UniqueUsers:      int64(len(st.u)),
			VariationCounts:  st.v,
			ReasonCounts:     st.r,
		})
	}
	if len(rows) > 0 {
		return s.repo.BatchUpsertSummaries(ctx, rows)
	}
	return nil
}

func (s *AnalyticsService) GetFlagStats(ctx context.Context, flagID, envID uuid.UUID, startTime, endTime time.Time) (*domain.EvaluationStats, error) {
	return s.repo.GetFlagStats(ctx, flagID, envID, startTime, endTime)
}

func (s *AnalyticsService) GetProjectSummary(ctx context.Context, projectID uuid.UUID, envID *uuid.UUID, startTime, endTime time.Time) (*domain.AnalyticsSummary, error) {
	return s.repo.GetProjectSummary(ctx, projectID, envID, startTime, endTime)
}

func (s *AnalyticsService) GetEvaluationTimeSeries(ctx context.Context, flagID, envID uuid.UUID, startTime, endTime time.Time, granularity domain.PeriodType) ([]domain.TimeSeriesPoint, error) {
	return s.repo.GetEvaluationTimeSeries(ctx, flagID, envID, startTime, endTime, granularity)
}

func (s *AnalyticsService) GetTopFlags(ctx context.Context, projectID uuid.UUID, envID *uuid.UUID, startTime, endTime time.Time, limit int) ([]domain.FlagUsage, error) {
	return s.repo.GetTopFlags(ctx, projectID, envID, startTime, endTime, limit)
}

// CleanupOldData deletes summaries older than the retention period.
// It first aggregates hourly data older than 7 days into daily summaries,
// then deletes summaries older than the retention period.
func (s *AnalyticsService) CleanupOldData(ctx context.Context, retentionDays int) (int64, error) {
	before := time.Now().AddDate(0, 0, -retentionDays)

	// First, aggregate hourly data older than 7 days into daily.
	// This must succeed before we can safely delete old data, otherwise
	// we risk losing hourly data that hasn't been rolled up yet.
	sevenDaysAgo := time.Now().AddDate(0, 0, -7)
	if err := s.repo.AggregateHourlyToDaily(ctx, sevenDaysAgo); err != nil {
		logger.Error("Failed to aggregate hourly data to daily before cleanup", "error", err)
		return 0, fmt.Errorf("aggregation failed, cleanup aborted to prevent data loss: %w", err)
	}

	return s.repo.DeleteOldSummaries(ctx, before)
}

// Close is a no-op for compatibility.
func (s *AnalyticsService) Close() error {
	return nil
}
