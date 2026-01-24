package service

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockAnalyticsRepository for testing
type MockAnalyticsRepository struct {
	mu                    sync.Mutex
	recordedBatches       [][]domain.RecordEvaluationInput
	flagStats             *domain.EvaluationStats
	projectSummary        *domain.AnalyticsSummary
	topFlags              []domain.FlagUsage
	timeSeries            []domain.TimeSeriesPoint
	evaluations           []domain.EvaluationEvent
	deletedCount          int64
	recordBatchErr        error
	getFlagStatsErr       error
	getProjectSummaryErr  error
	getTopFlagsErr        error
	getTimeSeriesErr      error
	listEvaluationsErr    error
	deleteOldEventsErr    error
}

func (m *MockAnalyticsRepository) RecordEvaluation(ctx context.Context, input domain.RecordEvaluationInput) error {
	return m.RecordEvaluationsBatch(ctx, []domain.RecordEvaluationInput{input})
}

func (m *MockAnalyticsRepository) RecordEvaluationsBatch(ctx context.Context, inputs []domain.RecordEvaluationInput) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.recordBatchErr != nil {
		return m.recordBatchErr
	}
	m.recordedBatches = append(m.recordedBatches, inputs)
	return nil
}

func (m *MockAnalyticsRepository) GetFlagStats(ctx context.Context, flagID, envID uuid.UUID, startTime, endTime time.Time) (*domain.EvaluationStats, error) {
	if m.getFlagStatsErr != nil {
		return nil, m.getFlagStatsErr
	}
	return m.flagStats, nil
}

func (m *MockAnalyticsRepository) GetProjectSummary(ctx context.Context, projectID uuid.UUID, startTime, endTime time.Time) (*domain.AnalyticsSummary, error) {
	if m.getProjectSummaryErr != nil {
		return nil, m.getProjectSummaryErr
	}
	return m.projectSummary, nil
}

func (m *MockAnalyticsRepository) GetTopFlags(ctx context.Context, projectID uuid.UUID, startTime, endTime time.Time, limit int) ([]domain.FlagUsage, error) {
	if m.getTopFlagsErr != nil {
		return nil, m.getTopFlagsErr
	}
	return m.topFlags, nil
}

func (m *MockAnalyticsRepository) GetEvaluationTimeSeries(ctx context.Context, flagID, envID uuid.UUID, startTime, endTime time.Time, granularity domain.PeriodType) ([]domain.TimeSeriesPoint, error) {
	if m.getTimeSeriesErr != nil {
		return nil, m.getTimeSeriesErr
	}
	return m.timeSeries, nil
}

func (m *MockAnalyticsRepository) ListEvaluations(ctx context.Context, query domain.AnalyticsQuery) ([]domain.EvaluationEvent, error) {
	if m.listEvaluationsErr != nil {
		return nil, m.listEvaluationsErr
	}
	return m.evaluations, nil
}

func (m *MockAnalyticsRepository) DeleteOldEvents(ctx context.Context, before time.Time) (int64, error) {
	if m.deleteOldEventsErr != nil {
		return 0, m.deleteOldEventsErr
	}
	return m.deletedCount, nil
}

func (m *MockAnalyticsRepository) GetRecordedBatches() [][]domain.RecordEvaluationInput {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.recordedBatches
}

func TestAnalyticsService_RecordEvaluation(t *testing.T) {
	repo := &MockAnalyticsRepository{}
	svc := NewAnalyticsService(repo, WithBufferSize(3), WithFlushInterval(100*time.Millisecond))
	defer svc.Close()

	ctx := context.Background()

	// Record 2 evaluations (below buffer size)
	svc.RecordEvaluation(ctx, domain.RecordEvaluationInput{
		FlagID:  uuid.New(),
		FlagKey: "flag-1",
		UserKey: "user-1",
	})
	svc.RecordEvaluation(ctx, domain.RecordEvaluationInput{
		FlagID:  uuid.New(),
		FlagKey: "flag-2",
		UserKey: "user-2",
	})

	// Buffer should not be flushed yet
	assert.Empty(t, repo.GetRecordedBatches())

	// Wait for flush interval
	time.Sleep(200 * time.Millisecond)

	// Should be flushed now
	batches := repo.GetRecordedBatches()
	require.Len(t, batches, 1)
	assert.Len(t, batches[0], 2)
}

func TestAnalyticsService_FlushOnBufferFull(t *testing.T) {
	repo := &MockAnalyticsRepository{}
	svc := NewAnalyticsService(repo, WithBufferSize(2), WithFlushInterval(10*time.Second))
	defer svc.Close()

	ctx := context.Background()

	// Record 2 evaluations (at buffer size)
	svc.RecordEvaluation(ctx, domain.RecordEvaluationInput{
		FlagID:  uuid.New(),
		FlagKey: "flag-1",
		UserKey: "user-1",
	})
	svc.RecordEvaluation(ctx, domain.RecordEvaluationInput{
		FlagID:  uuid.New(),
		FlagKey: "flag-2",
		UserKey: "user-2",
	})

	// Give goroutine time to flush
	time.Sleep(50 * time.Millisecond)

	// Should be flushed due to buffer being full
	batches := repo.GetRecordedBatches()
	require.Len(t, batches, 1)
	assert.Len(t, batches[0], 2)
}

func TestAnalyticsService_GetFlagStats(t *testing.T) {
	flagID := uuid.New()
	envID := uuid.New()
	now := time.Now()

	expectedStats := &domain.EvaluationStats{
		FlagID:           flagID,
		EnvironmentID:    envID,
		TotalEvaluations: 100,
		UniqueUsers:      50,
		VariationCounts:  map[string]int64{"true": 60, "false": 40},
		ReasonCounts:     map[string]int64{"rule_match": 60, "default": 40},
	}

	repo := &MockAnalyticsRepository{flagStats: expectedStats}
	svc := NewAnalyticsService(repo)
	defer svc.Close()

	stats, err := svc.GetFlagStats(context.Background(), flagID, envID, now.Add(-24*time.Hour), now)
	require.NoError(t, err)
	assert.Equal(t, expectedStats, stats)
}

func TestAnalyticsService_GetProjectSummary(t *testing.T) {
	projectID := uuid.New()
	now := time.Now()

	expectedSummary := &domain.AnalyticsSummary{
		TotalEvaluations: 1000,
		UniqueUsers:      500,
		ActiveFlags:      10,
		TopFlags: []domain.FlagUsage{
			{FlagKey: "flag-1", Evaluations: 300},
			{FlagKey: "flag-2", Evaluations: 200},
		},
	}

	repo := &MockAnalyticsRepository{projectSummary: expectedSummary}
	svc := NewAnalyticsService(repo)
	defer svc.Close()

	summary, err := svc.GetProjectSummary(context.Background(), projectID, now.Add(-24*time.Hour), now)
	require.NoError(t, err)
	assert.Equal(t, expectedSummary, summary)
}

func TestAnalyticsService_CleanupOldData(t *testing.T) {
	repo := &MockAnalyticsRepository{deletedCount: 1000}
	svc := NewAnalyticsService(repo)
	defer svc.Close()

	deleted, err := svc.CleanupOldData(context.Background(), 30)
	require.NoError(t, err)
	assert.Equal(t, int64(1000), deleted)
}

func TestAnalyticsService_Close(t *testing.T) {
	repo := &MockAnalyticsRepository{}
	svc := NewAnalyticsService(repo, WithBufferSize(10), WithFlushInterval(10*time.Second))

	ctx := context.Background()

	// Add some events to buffer
	svc.RecordEvaluation(ctx, domain.RecordEvaluationInput{
		FlagID:  uuid.New(),
		FlagKey: "flag-1",
		UserKey: "user-1",
	})

	// Close should flush
	err := svc.Close()
	require.NoError(t, err)

	// Wait a moment for final flush
	time.Sleep(50 * time.Millisecond)

	// Should be flushed
	batches := repo.GetRecordedBatches()
	require.Len(t, batches, 1)
	assert.Len(t, batches[0], 1)
}
