package service

import (
	"context"
	"time"

	"github.com/litegate/lite-gate/internal/logger"
	"github.com/litegate/lite-gate/internal/repository"
)

// AnalyticsCleanupService handles background pruning of old analytics data
type AnalyticsCleanupService struct {
	analyticsRepo repository.AnalyticsRepository
	retentionDays int
}

// NewAnalyticsCleanupService creates a new analytics cleanup service
func NewAnalyticsCleanupService(
	analyticsRepo repository.AnalyticsRepository,
	retentionDays int,
) *AnalyticsCleanupService {
	return &AnalyticsCleanupService{
		analyticsRepo: analyticsRepo,
		retentionDays: retentionDays,
	}
}

// CleanupOldSummaries deletes evaluation summaries older than the retention period.
// It first aggregates hourly data older than 7 days into daily summaries.
// If aggregation fails, cleanup is aborted to prevent data loss.
func (s *AnalyticsCleanupService) CleanupOldSummaries(ctx context.Context) (int64, error) {
	if s.retentionDays <= 0 {
		return 0, nil
	}

	// First, aggregate hourly data older than 7 days into daily.
	// This must succeed before we can safely delete old data.
	sevenDaysAgo := time.Now().AddDate(0, 0, -7)
	if err := s.analyticsRepo.AggregateHourlyToDaily(ctx, sevenDaysAgo); err != nil {
		logger.ErrorContext(ctx, "Failed to aggregate hourly to daily stats, aborting cleanup to prevent data loss", "error", err)
		return 0, err
	}

	// Then delete summaries older than retention period
	before := time.Now().AddDate(0, 0, -s.retentionDays)
	count, err := s.analyticsRepo.DeleteOldSummaries(ctx, before)
	if err != nil {
		logger.ErrorContext(ctx, "Failed to cleanup old analytics summaries", "error", err)
		return 0, err
	}

	if count > 0 {
		logger.InfoContext(ctx, "Cleaned up old analytics summaries", "count", count, "retentionDays", s.retentionDays)
	}

	return count, nil
}

// StartBackgroundCleanup starts a background goroutine to periodically clean up old data
func (s *AnalyticsCleanupService) StartBackgroundCleanup(ctx context.Context, interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		// Run initially on start
		if _, err := s.CleanupOldSummaries(ctx); err != nil {
			logger.ErrorContext(ctx, "Initial analytics cleanup failed", "error", err)
		}

		for {
			select {
			case <-ctx.Done():
				logger.InfoContext(ctx, "Analytics cleanup background processor stopped")
				return
			case <-ticker.C:
				if _, err := s.CleanupOldSummaries(ctx); err != nil {
					logger.ErrorContext(ctx, "Periodic analytics cleanup failed", "error", err)
				}
			}
		}
	}()

	logger.InfoContext(ctx, "Analytics cleanup background processor started", "retentionDays", s.retentionDays, "interval", interval)
}
