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
func (s *AnalyticsService) ReceiveEvents(ctx context.Context, envID uuid.UUID, projectID uuid.UUID, batch domain.SDKEventBatch) error {
	if s.flagRepo == nil {
		return fmt.Errorf("flag repository not configured")
	}

	// Aggregate events by flag+variation+reason+hour
	type aggregateKey struct {
		flagKey     string
		variation   string
		reason      string
		periodStart time.Time
	}
	aggregates := make(map[aggregateKey]int64)

	for _, event := range batch.Events {
		periodStart := event.Timestamp.Truncate(time.Hour)
		key := aggregateKey{
			flagKey:     event.FlagKey,
			variation:   event.Variation,
			reason:      event.Reason,
			periodStart: periodStart,
		}
		aggregates[key]++
	}

	// Upsert aggregated summaries
	for key, count := range aggregates {
		flag, err := s.flagRepo.GetByKey(ctx, projectID, key.flagKey)
		if err != nil {
			logger.Warn("Failed to resolve flag key in analytics events", "flagKey", key.flagKey, "error", err)
			continue
		}

		if err := s.repo.UpsertSummary(ctx, flag.ID, envID, key.periodStart, domain.PeriodHour, count, key.variation, key.reason); err != nil {
			logger.Error("Failed to upsert analytics from events", "flagKey", key.flagKey, "error", err)
			return err
		}
	}

	return nil
}

// GetFlagStats returns aggregated statistics for a flag.
func (s *AnalyticsService) GetFlagStats(ctx context.Context, flagID, envID uuid.UUID, startTime, endTime time.Time) (*domain.EvaluationStats, error) {
	return s.repo.GetFlagStats(ctx, flagID, envID, startTime, endTime)
}

// GetBatchFlagStats returns aggregated statistics for multiple flags.
func (s *AnalyticsService) GetBatchFlagStats(ctx context.Context, flagIDs []uuid.UUID, envID uuid.UUID, startTime, endTime time.Time) (map[uuid.UUID]*domain.EvaluationStats, error) {
	return s.repo.GetBatchFlagStats(ctx, flagIDs, envID, startTime, endTime)
}

// GetProjectSummary returns analytics summary for a project.
func (s *AnalyticsService) GetProjectSummary(ctx context.Context, projectID uuid.UUID, envID *uuid.UUID, startTime, endTime time.Time) (*domain.AnalyticsSummary, error) {
	return s.repo.GetProjectSummary(ctx, projectID, envID, startTime, endTime)
}

// GetTopFlags returns the most used flags in a project.
func (s *AnalyticsService) GetTopFlags(ctx context.Context, projectID uuid.UUID, envID *uuid.UUID, startTime, endTime time.Time, limit int) ([]domain.FlagUsage, error) {
	return s.repo.GetTopFlags(ctx, projectID, envID, startTime, endTime, limit)
}

// GetEvaluationTimeSeries returns evaluation counts over time.
func (s *AnalyticsService) GetEvaluationTimeSeries(ctx context.Context, flagID, envID uuid.UUID, startTime, endTime time.Time, granularity domain.PeriodType) ([]domain.TimeSeriesPoint, error) {
	return s.repo.GetEvaluationTimeSeries(ctx, flagID, envID, startTime, endTime, granularity)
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
