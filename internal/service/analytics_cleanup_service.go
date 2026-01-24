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

// CleanupOldEvents deletes evaluation events older than the retention period
func (s *AnalyticsCleanupService) CleanupOldEvents(ctx context.Context) (int64, error) {
	if s.retentionDays <= 0 {
		return 0, nil
	}

	before := time.Now().AddDate(0, 0, -s.retentionDays)
	count, err := s.analyticsRepo.DeleteOldEvents(ctx, before)
	if err != nil {
		logger.ErrorContext(ctx, "Failed to cleanup old analytics events", "error", err)
		return 0, err
	}

	if count > 0 {
		logger.InfoContext(ctx, "Cleaned up old analytics events", "count", count, "retentionDays", s.retentionDays)
	}

	return count, nil
}

// StartBackgroundCleanup starts a background goroutine to periodically clean up old events
func (s *AnalyticsCleanupService) StartBackgroundCleanup(ctx context.Context, interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		// Run initially on start
		if _, err := s.CleanupOldEvents(ctx); err != nil {
			logger.ErrorContext(ctx, "Initial analytics cleanup failed", "error", err)
		}

		for {
			select {
			case <-ctx.Done():
				logger.InfoContext(ctx, "Analytics cleanup background processor stopped")
				return
			case <-ticker.C:
				if _, err := s.CleanupOldEvents(ctx); err != nil {
					logger.ErrorContext(ctx, "Periodic analytics cleanup failed", "error", err)
				}
			}
		}
	}()

	logger.InfoContext(ctx, "Analytics cleanup background processor started", "retentionDays", s.retentionDays, "interval", interval)
}
