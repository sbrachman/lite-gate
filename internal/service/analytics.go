package service

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/logger"
	"github.com/litegate/lite-gate/internal/repository"
)

// AnalyticsService handles flag evaluation analytics.
type AnalyticsService struct {
	repo       repository.AnalyticsRepository
	buffer     []domain.RecordEvaluationInput
	bufferMu   sync.Mutex
	bufferSize int
	flushTick  *time.Ticker
	done       chan struct{}
}

// AnalyticsOption configures the analytics service.
type AnalyticsOption func(*AnalyticsService)

// WithBufferSize sets the buffer size for batching evaluations.
func WithBufferSize(size int) AnalyticsOption {
	return func(s *AnalyticsService) {
		s.bufferSize = size
	}
}

// WithFlushInterval sets how often to flush the buffer.
func WithFlushInterval(interval time.Duration) AnalyticsOption {
	return func(s *AnalyticsService) {
		if s.flushTick != nil {
			s.flushTick.Stop()
		}
		s.flushTick = time.NewTicker(interval)
	}
}

// NewAnalyticsService creates a new analytics service.
func NewAnalyticsService(repo repository.AnalyticsRepository, opts ...AnalyticsOption) *AnalyticsService {
	s := &AnalyticsService{
		repo:       repo,
		buffer:     make([]domain.RecordEvaluationInput, 0, 100),
		bufferSize: 100,
		flushTick:  time.NewTicker(5 * time.Second),
		done:       make(chan struct{}),
	}

	for _, opt := range opts {
		opt(s)
	}

	// Start background flusher
	go s.backgroundFlush()

	return s
}

// backgroundFlush periodically flushes the buffer.
func (s *AnalyticsService) backgroundFlush() {
	for {
		select {
		case <-s.flushTick.C:
			s.Flush()
		case <-s.done:
			s.flushTick.Stop()
			s.Flush() // Final flush
			return
		}
	}
}

// RecordEvaluation records a flag evaluation event.
// Events are buffered and written in batches for performance.
func (s *AnalyticsService) RecordEvaluation(ctx context.Context, input domain.RecordEvaluationInput) {
	s.bufferMu.Lock()
	s.buffer = append(s.buffer, input)
	shouldFlush := len(s.buffer) >= s.bufferSize
	s.bufferMu.Unlock()

	if shouldFlush {
		go s.Flush()
	}
}

// Flush writes all buffered events to the database.
func (s *AnalyticsService) Flush() {
	s.bufferMu.Lock()
	if len(s.buffer) == 0 {
		s.bufferMu.Unlock()
		return
	}

	toFlush := s.buffer
	s.buffer = make([]domain.RecordEvaluationInput, 0, s.bufferSize)
	s.bufferMu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.repo.RecordEvaluationsBatch(ctx, toFlush); err != nil {
		logger.Error("Failed to flush analytics buffer", "error", err, "count", len(toFlush))
		// Re-add failed events back to buffer (best effort)
		s.bufferMu.Lock()
		s.buffer = append(toFlush, s.buffer...)
		// Cap buffer size to prevent unbounded growth
		if len(s.buffer) > s.bufferSize*10 {
			s.buffer = s.buffer[:s.bufferSize*10]
			logger.Warn("Analytics buffer overflow, dropping oldest events")
		}
		s.bufferMu.Unlock()
	} else {
		logger.Debug("Flushed analytics events", "count", len(toFlush))
	}
}

// Close stops the analytics service and flushes remaining events.
func (s *AnalyticsService) Close() error {
	close(s.done)
	return nil
}

// GetFlagStats returns aggregated statistics for a flag.
func (s *AnalyticsService) GetFlagStats(ctx context.Context, flagID, envID uuid.UUID, startTime, endTime time.Time) (*domain.EvaluationStats, error) {
	return s.repo.GetFlagStats(ctx, flagID, envID, startTime, endTime)
}

// GetProjectSummary returns analytics summary for a project.
func (s *AnalyticsService) GetProjectSummary(ctx context.Context, projectID uuid.UUID, startTime, endTime time.Time) (*domain.AnalyticsSummary, error) {
	return s.repo.GetProjectSummary(ctx, projectID, startTime, endTime)
}

// GetTopFlags returns the most used flags in a project.
func (s *AnalyticsService) GetTopFlags(ctx context.Context, projectID uuid.UUID, startTime, endTime time.Time, limit int) ([]domain.FlagUsage, error) {
	return s.repo.GetTopFlags(ctx, projectID, startTime, endTime, limit)
}

// GetEvaluationTimeSeries returns evaluation counts over time.
func (s *AnalyticsService) GetEvaluationTimeSeries(ctx context.Context, flagID, envID uuid.UUID, startTime, endTime time.Time, granularity domain.PeriodType) ([]domain.TimeSeriesPoint, error) {
	return s.repo.GetEvaluationTimeSeries(ctx, flagID, envID, startTime, endTime, granularity)
}

// ListEvaluations returns recent evaluation events.
func (s *AnalyticsService) ListEvaluations(ctx context.Context, query domain.AnalyticsQuery) ([]domain.EvaluationEvent, error) {
	return s.repo.ListEvaluations(ctx, query)
}

// CleanupOldData deletes evaluation events older than the retention period.
func (s *AnalyticsService) CleanupOldData(ctx context.Context, retentionDays int) (int64, error) {
	before := time.Now().AddDate(0, 0, -retentionDays)
	return s.repo.DeleteOldEvents(ctx, before)
}
