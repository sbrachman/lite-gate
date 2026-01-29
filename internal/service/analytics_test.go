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
	mu                   sync.Mutex
	upsertedSummaries    []upsertCall
	flagStats            *domain.EvaluationStats
	batchStats           map[uuid.UUID]*domain.EvaluationStats
	projectSummary       *domain.AnalyticsSummary
	topFlags             []domain.FlagUsage
	timeSeries           []domain.TimeSeriesPoint
	deletedCount         int64
	aggregateCalled      bool
	upsertErr            error
	getFlagStatsErr      error
	getProjectSummaryErr error
	getTopFlagsErr       error
	getTimeSeriesErr     error
	deleteOldErr         error
	aggregateErr         error
}

type upsertCall struct {
	FlagID      uuid.UUID
	EnvID       uuid.UUID
	PeriodStart time.Time
	PeriodType  domain.PeriodType
	Evaluations int64
	Variation   string
	Reason      string
}

func (m *MockAnalyticsRepository) UpsertSummary(ctx context.Context, flagID, envID uuid.UUID, periodStart time.Time, periodType domain.PeriodType, evaluations int64, variation string, reason string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.upsertErr != nil {
		return m.upsertErr
	}
	m.upsertedSummaries = append(m.upsertedSummaries, upsertCall{
		FlagID:      flagID,
		EnvID:       envID,
		PeriodStart: periodStart,
		PeriodType:  periodType,
		Evaluations: evaluations,
		Variation:   variation,
		Reason:      reason,
	})
	return nil
}

func (m *MockAnalyticsRepository) GetFlagStats(ctx context.Context, flagID, envID uuid.UUID, startTime, endTime time.Time) (*domain.EvaluationStats, error) {
	if m.getFlagStatsErr != nil {
		return nil, m.getFlagStatsErr
	}
	return m.flagStats, nil
}

func (m *MockAnalyticsRepository) GetBatchFlagStats(ctx context.Context, flagIDs []uuid.UUID, envID uuid.UUID, startTime, endTime time.Time) (map[uuid.UUID]*domain.EvaluationStats, error) {
	return m.batchStats, nil
}

func (m *MockAnalyticsRepository) GetProjectSummary(ctx context.Context, projectID uuid.UUID, envID *uuid.UUID, startTime, endTime time.Time) (*domain.AnalyticsSummary, error) {
	if m.getProjectSummaryErr != nil {
		return nil, m.getProjectSummaryErr
	}
	return m.projectSummary, nil
}

func (m *MockAnalyticsRepository) GetTopFlags(ctx context.Context, projectID uuid.UUID, envID *uuid.UUID, startTime, endTime time.Time, limit int) ([]domain.FlagUsage, error) {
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

func (m *MockAnalyticsRepository) DeleteOldSummaries(ctx context.Context, before time.Time) (int64, error) {
	if m.deleteOldErr != nil {
		return 0, m.deleteOldErr
	}
	return m.deletedCount, nil
}

func (m *MockAnalyticsRepository) AggregateHourlyToDaily(ctx context.Context, before time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.aggregateCalled = true
	return m.aggregateErr
}

func (m *MockAnalyticsRepository) GetUpsertedSummaries() []upsertCall {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.upsertedSummaries
}

func (m *MockAnalyticsRepository) WasAggregateCalled() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.aggregateCalled
}

func TestAnalyticsService_RecordEvaluation(t *testing.T) {
	repo := &MockAnalyticsRepository{}
	svc := NewAnalyticsService(repo)
	defer svc.Close()

	ctx := context.Background()
	flagID := uuid.New()
	envID := uuid.New()

	svc.RecordEvaluation(ctx, domain.RecordEvaluationInput{
		FlagID:         flagID,
		EnvironmentID:  envID,
		FlagKey:        "flag-1",
		UserKey:        "user-1",
		VariationValue: true,
		Reason:         domain.ReasonRuleMatch,
	})

	// Should be recorded immediately (no buffering)
	summaries := repo.GetUpsertedSummaries()
	require.Len(t, summaries, 1)
	assert.Equal(t, flagID, summaries[0].FlagID)
	assert.Equal(t, envID, summaries[0].EnvID)
	assert.Equal(t, int64(1), summaries[0].Evaluations)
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

	summary, err := svc.GetProjectSummary(context.Background(), projectID, nil, now.Add(-24*time.Hour), now)
	require.NoError(t, err)
	assert.Equal(t, expectedSummary, summary)
}

func TestAnalyticsService_GetProjectSummary_WithEnvFilter(t *testing.T) {
	projectID := uuid.New()
	envID := uuid.New()
	now := time.Now()

	expectedSummary := &domain.AnalyticsSummary{
		TotalEvaluations: 500,
		UniqueUsers:      250,
		ActiveFlags:      5,
	}

	repo := &MockAnalyticsRepository{projectSummary: expectedSummary}
	svc := NewAnalyticsService(repo)
	defer svc.Close()

	summary, err := svc.GetProjectSummary(context.Background(), projectID, &envID, now.Add(-24*time.Hour), now)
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
	svc := NewAnalyticsService(repo)

	err := svc.Close()
	require.NoError(t, err)
}

func TestAnalyticsService_GetBatchFlagStats(t *testing.T) {
	flagID1 := uuid.New()
	flagID2 := uuid.New()
	envID := uuid.New()
	now := time.Now()

	expectedStats := map[uuid.UUID]*domain.EvaluationStats{
		flagID1: {FlagID: flagID1, TotalEvaluations: 100},
		flagID2: {FlagID: flagID2, TotalEvaluations: 200},
	}

	repo := &MockAnalyticsRepository{batchStats: expectedStats}
	svc := NewAnalyticsService(repo)
	defer svc.Close()

	stats, err := svc.GetBatchFlagStats(context.Background(), []uuid.UUID{flagID1, flagID2}, envID, now.Add(-24*time.Hour), now)
	require.NoError(t, err)
	assert.Len(t, stats, 2)
	assert.Equal(t, int64(100), stats[flagID1].TotalEvaluations)
	assert.Equal(t, int64(200), stats[flagID2].TotalEvaluations)
}

func TestAnalyticsService_CleanupOldData_AggregatesFirst(t *testing.T) {
	repo := &MockAnalyticsRepository{deletedCount: 100}
	svc := NewAnalyticsService(repo)
	defer svc.Close()

	deleted, err := svc.CleanupOldData(context.Background(), 30)
	require.NoError(t, err)
	assert.Equal(t, int64(100), deleted)
	assert.True(t, repo.WasAggregateCalled(), "aggregation should be called before cleanup")
}

func TestAnalyticsService_CleanupOldData_AbortsOnAggregationError(t *testing.T) {
	repo := &MockAnalyticsRepository{
		deletedCount: 100,
		aggregateErr: assert.AnError,
	}
	svc := NewAnalyticsService(repo)
	defer svc.Close()

	deleted, err := svc.CleanupOldData(context.Background(), 30)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "aggregation failed")
	assert.Equal(t, int64(0), deleted)
}
