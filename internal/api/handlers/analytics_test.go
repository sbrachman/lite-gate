package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockAnalyticsRepository for testing
type mockAnalyticsRepository struct {
	flagStats      *domain.EvaluationStats
	projectSummary *domain.AnalyticsSummary
	topFlags       []domain.FlagUsage
	timeSeries     []domain.TimeSeriesPoint
	evaluations    []domain.EvaluationEvent
}

func (m *mockAnalyticsRepository) RecordEvaluation(ctx context.Context, input domain.RecordEvaluationInput) error {
	return nil
}

func (m *mockAnalyticsRepository) RecordEvaluationsBatch(ctx context.Context, inputs []domain.RecordEvaluationInput) error {
	return nil
}

func (m *mockAnalyticsRepository) GetFlagStats(ctx context.Context, flagID, envID uuid.UUID, startTime, endTime time.Time) (*domain.EvaluationStats, error) {
	return m.flagStats, nil
}

func (m *mockAnalyticsRepository) GetProjectSummary(ctx context.Context, projectID uuid.UUID, startTime, endTime time.Time) (*domain.AnalyticsSummary, error) {
	return m.projectSummary, nil
}

func (m *mockAnalyticsRepository) GetTopFlags(ctx context.Context, projectID uuid.UUID, startTime, endTime time.Time, limit int) ([]domain.FlagUsage, error) {
	return m.topFlags, nil
}

func (m *mockAnalyticsRepository) GetEvaluationTimeSeries(ctx context.Context, flagID, envID uuid.UUID, startTime, endTime time.Time, granularity domain.PeriodType) ([]domain.TimeSeriesPoint, error) {
	return m.timeSeries, nil
}

func (m *mockAnalyticsRepository) ListEvaluations(ctx context.Context, query domain.AnalyticsQuery) ([]domain.EvaluationEvent, error) {
	return m.evaluations, nil
}

func (m *mockAnalyticsRepository) DeleteOldEvents(ctx context.Context, before time.Time) (int64, error) {
	return 0, nil
}

func TestAnalyticsHandler_GetProjectSummary(t *testing.T) {
	projectID := uuid.New()
	repo := &mockAnalyticsRepository{
		projectSummary: &domain.AnalyticsSummary{
			TotalEvaluations: 1000,
			UniqueUsers:      500,
			ActiveFlags:      10,
		},
	}

	svc := service.NewAnalyticsService(repo)
	defer svc.Close()
	handler := NewAnalyticsHandler(svc)

	r := chi.NewRouter()
	r.Get("/projects/{projectId}/analytics", handler.GetProjectSummary)

	req := httptest.NewRequest("GET", "/projects/"+projectID.String()+"/analytics", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var summary domain.AnalyticsSummary
	err := json.NewDecoder(w.Body).Decode(&summary)
	require.NoError(t, err)
	assert.Equal(t, int64(1000), summary.TotalEvaluations)
	assert.Equal(t, int64(500), summary.UniqueUsers)
}

func TestAnalyticsHandler_GetProjectSummary_InvalidProjectID(t *testing.T) {
	repo := &mockAnalyticsRepository{}
	svc := service.NewAnalyticsService(repo)
	defer svc.Close()
	handler := NewAnalyticsHandler(svc)

	r := chi.NewRouter()
	r.Get("/projects/{projectId}/analytics", handler.GetProjectSummary)

	req := httptest.NewRequest("GET", "/projects/invalid-uuid/analytics", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAnalyticsHandler_GetTopFlags(t *testing.T) {
	projectID := uuid.New()
	repo := &mockAnalyticsRepository{
		topFlags: []domain.FlagUsage{
			{FlagKey: "flag-1", Evaluations: 300, UniqueUsers: 100},
			{FlagKey: "flag-2", Evaluations: 200, UniqueUsers: 80},
		},
	}

	svc := service.NewAnalyticsService(repo)
	defer svc.Close()
	handler := NewAnalyticsHandler(svc)

	r := chi.NewRouter()
	r.Get("/projects/{projectId}/analytics/top-flags", handler.GetTopFlags)

	req := httptest.NewRequest("GET", "/projects/"+projectID.String()+"/analytics/top-flags", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var topFlags []domain.FlagUsage
	err := json.NewDecoder(w.Body).Decode(&topFlags)
	require.NoError(t, err)
	assert.Len(t, topFlags, 2)
	assert.Equal(t, "flag-1", topFlags[0].FlagKey)
}

func TestAnalyticsHandler_GetFlagStats(t *testing.T) {
	flagID := uuid.New()
	envID := uuid.New()
	repo := &mockAnalyticsRepository{
		flagStats: &domain.EvaluationStats{
			FlagID:           flagID,
			EnvironmentID:    envID,
			TotalEvaluations: 500,
			UniqueUsers:      250,
			VariationCounts:  map[string]int64{"true": 300, "false": 200},
		},
	}

	svc := service.NewAnalyticsService(repo)
	defer svc.Close()
	handler := NewAnalyticsHandler(svc)

	r := chi.NewRouter()
	r.Get("/flags/{id}/analytics", handler.GetFlagStats)

	req := httptest.NewRequest("GET", "/flags/"+flagID.String()+"/analytics?environmentId="+envID.String(), nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var stats domain.EvaluationStats
	err := json.NewDecoder(w.Body).Decode(&stats)
	require.NoError(t, err)
	assert.Equal(t, int64(500), stats.TotalEvaluations)
}

func TestAnalyticsHandler_GetFlagStats_MissingEnvID(t *testing.T) {
	flagID := uuid.New()
	repo := &mockAnalyticsRepository{}

	svc := service.NewAnalyticsService(repo)
	defer svc.Close()
	handler := NewAnalyticsHandler(svc)

	r := chi.NewRouter()
	r.Get("/flags/{id}/analytics", handler.GetFlagStats)

	req := httptest.NewRequest("GET", "/flags/"+flagID.String()+"/analytics", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAnalyticsHandler_GetFlagTimeSeries(t *testing.T) {
	flagID := uuid.New()
	envID := uuid.New()
	now := time.Now()
	repo := &mockAnalyticsRepository{
		timeSeries: []domain.TimeSeriesPoint{
			{Timestamp: now.Add(-2 * time.Hour), Value: 100},
			{Timestamp: now.Add(-1 * time.Hour), Value: 150},
			{Timestamp: now, Value: 200},
		},
	}

	svc := service.NewAnalyticsService(repo)
	defer svc.Close()
	handler := NewAnalyticsHandler(svc)

	r := chi.NewRouter()
	r.Get("/flags/{id}/analytics/timeseries", handler.GetFlagTimeSeries)

	req := httptest.NewRequest("GET", "/flags/"+flagID.String()+"/analytics/timeseries?environmentId="+envID.String()+"&granularity=hour", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result map[string]interface{}
	err := json.NewDecoder(w.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "hour", result["granularity"])
	data := result["data"].([]interface{})
	assert.Len(t, data, 3)
}

func TestAnalyticsHandler_GetRecentEvaluations(t *testing.T) {
	flagID := uuid.New()
	envID := uuid.New()
	repo := &mockAnalyticsRepository{
		evaluations: []domain.EvaluationEvent{
			{
				ID:             uuid.New(),
				FlagID:         flagID,
				EnvironmentID:  envID,
				FlagKey:        "my-flag",
				UserKey:        "user-1",
				VariationValue: true,
				Reason:         domain.ReasonRuleMatch,
				EvaluatedAt:    time.Now(),
			},
		},
	}

	svc := service.NewAnalyticsService(repo)
	defer svc.Close()
	handler := NewAnalyticsHandler(svc)

	r := chi.NewRouter()
	r.Get("/flags/{id}/analytics/evaluations", handler.GetRecentEvaluations)

	req := httptest.NewRequest("GET", "/flags/"+flagID.String()+"/analytics/evaluations?environmentId="+envID.String(), nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var events []domain.EvaluationEvent
	err := json.NewDecoder(w.Body).Decode(&events)
	require.NoError(t, err)
	assert.Len(t, events, 1)
	assert.Equal(t, "my-flag", events[0].FlagKey)
}

func TestParseTimeRange(t *testing.T) {
	now := time.Now()

	t.Run("Default range", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)
		startTime, endTime := parseTimeRange(req)

		// Should default to last 24 hours
		assert.True(t, endTime.After(now.Add(-time.Minute)))
		assert.True(t, startTime.After(now.Add(-25*time.Hour)))
		assert.True(t, startTime.Before(now.Add(-23*time.Hour)))
	})

	t.Run("Custom range", func(t *testing.T) {
		customStart := "2024-01-01T00:00:00Z"
		customEnd := "2024-01-02T00:00:00Z"
		req := httptest.NewRequest("GET", "/test?startTime="+customStart+"&endTime="+customEnd, nil)
		startTime, endTime := parseTimeRange(req)

		assert.Equal(t, "2024-01-01 00:00:00 +0000 UTC", startTime.String())
		assert.Equal(t, "2024-01-02 00:00:00 +0000 UTC", endTime.String())
	})
}

func TestParseLimit(t *testing.T) {
	t.Run("Default limit", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)
		limit := parseLimit(req, 10)
		assert.Equal(t, 10, limit)
	})

	t.Run("Custom limit", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test?limit=50", nil)
		limit := parseLimit(req, 10)
		assert.Equal(t, 50, limit)
	})

	t.Run("Limit exceeds max", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test?limit=5000", nil)
		limit := parseLimit(req, 10)
		assert.Equal(t, 1000, limit) // Max is 1000
	})
}

func TestParseGranularity(t *testing.T) {
	t.Run("Hour", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test?granularity=hour", nil)
		g := parseGranularity(req)
		assert.Equal(t, domain.PeriodHour, g)
	})

	t.Run("Day", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test?granularity=day", nil)
		g := parseGranularity(req)
		assert.Equal(t, domain.PeriodDay, g)
	})

	t.Run("Week", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test?granularity=week", nil)
		g := parseGranularity(req)
		assert.Equal(t, domain.PeriodWeek, g)
	})

	t.Run("Default", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)
		g := parseGranularity(req)
		assert.Equal(t, domain.PeriodHour, g)
	})
}
