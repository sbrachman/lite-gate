package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/api/response"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/service"
)

// AnalyticsHandler handles analytics-related HTTP requests.
type AnalyticsHandler struct {
	analyticsService *service.AnalyticsService
}

// NewAnalyticsHandler creates a new analytics handler.
func NewAnalyticsHandler(analyticsService *service.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{
		analyticsService: analyticsService,
	}
}

// GetProjectSummary returns analytics summary for a project.
// GET /api/v1/projects/{projectId}/analytics
func (h *AnalyticsHandler) GetProjectSummary(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		response.ValidationError(w, "Invalid project ID")
		return
	}

	startTime, endTime := parseTimeRange(r)

	summary, err := h.analyticsService.GetProjectSummary(r.Context(), projectID, startTime, endTime)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, summary)
}

// GetTopFlags returns the most used flags in a project.
// GET /api/v1/projects/{projectId}/analytics/top-flags
func (h *AnalyticsHandler) GetTopFlags(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		response.ValidationError(w, "Invalid project ID")
		return
	}

	startTime, endTime := parseTimeRange(r)
	limit := parseLimit(r, 10)

	flags, err := h.analyticsService.GetTopFlags(r.Context(), projectID, startTime, endTime, limit)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, flags)
}

// GetFlagStats returns statistics for a specific flag.
// GET /api/v1/flags/{id}/analytics
func (h *AnalyticsHandler) GetFlagStats(w http.ResponseWriter, r *http.Request) {
	flagID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.ValidationError(w, "Invalid flag ID")
		return
	}

	envIDStr := r.URL.Query().Get("environmentId")
	if envIDStr == "" {
		response.ValidationError(w, "Environment ID is required")
		return
	}

	envID, err := uuid.Parse(envIDStr)
	if err != nil {
		response.ValidationError(w, "Invalid environment ID")
		return
	}

	startTime, endTime := parseTimeRange(r)

	stats, err := h.analyticsService.GetFlagStats(r.Context(), flagID, envID, startTime, endTime)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, stats)
}

// GetFlagTimeSeries returns evaluation counts over time for a flag.
// GET /api/v1/flags/{id}/analytics/timeseries
func (h *AnalyticsHandler) GetFlagTimeSeries(w http.ResponseWriter, r *http.Request) {
	flagID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.ValidationError(w, "Invalid flag ID")
		return
	}

	envIDStr := r.URL.Query().Get("environmentId")
	if envIDStr == "" {
		response.ValidationError(w, "Environment ID is required")
		return
	}

	envID, err := uuid.Parse(envIDStr)
	if err != nil {
		response.ValidationError(w, "Invalid environment ID")
		return
	}

	startTime, endTime := parseTimeRange(r)
	granularity := parseGranularity(r)

	points, err := h.analyticsService.GetEvaluationTimeSeries(r.Context(), flagID, envID, startTime, endTime, granularity)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"flagId":      flagID,
		"environmentId": envID,
		"granularity": granularity,
		"startTime":   startTime,
		"endTime":     endTime,
		"data":        points,
	})
}

// GetRecentEvaluations returns recent evaluation events.
// GET /api/v1/flags/{id}/analytics/evaluations
func (h *AnalyticsHandler) GetRecentEvaluations(w http.ResponseWriter, r *http.Request) {
	flagID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.ValidationError(w, "Invalid flag ID")
		return
	}

	var envID *uuid.UUID
	if envIDStr := r.URL.Query().Get("environmentId"); envIDStr != "" {
		id, err := uuid.Parse(envIDStr)
		if err != nil {
			response.ValidationError(w, "Invalid environment ID")
			return
		}
		envID = &id
	}

	startTime, endTime := parseTimeRange(r)
	limit := parseLimit(r, 100)

	query := domain.AnalyticsQuery{
		FlagID:        &flagID,
		EnvironmentID: envID,
		StartTime:     startTime,
		EndTime:       endTime,
		Limit:         limit,
	}

	events, err := h.analyticsService.ListEvaluations(r.Context(), query)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, events)
}

// parseTimeRange extracts start and end times from query parameters.
// Defaults to last 24 hours if not specified.
func parseTimeRange(r *http.Request) (time.Time, time.Time) {
	endTime := time.Now()
	startTime := endTime.Add(-24 * time.Hour)

	if startStr := r.URL.Query().Get("startTime"); startStr != "" {
		if t, err := time.Parse(time.RFC3339, startStr); err == nil {
			startTime = t
		}
	}

	if endStr := r.URL.Query().Get("endTime"); endStr != "" {
		if t, err := time.Parse(time.RFC3339, endStr); err == nil {
			endTime = t
		}
	}

	return startTime, endTime
}

// parseLimit extracts the limit from query parameters.
func parseLimit(r *http.Request, defaultLimit int) int {
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 {
			if limit > 1000 {
				return 1000
			}
			return limit
		}
	}
	return defaultLimit
}

// parseGranularity extracts the granularity from query parameters.
func parseGranularity(r *http.Request) domain.PeriodType {
	granularity := r.URL.Query().Get("granularity")
	switch granularity {
	case "hour":
		return domain.PeriodHour
	case "day":
		return domain.PeriodDay
	case "week":
		return domain.PeriodWeek
	default:
		return domain.PeriodHour
	}
}
