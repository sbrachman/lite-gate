package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/api/response"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/repository"
	"github.com/litegate/lite-gate/internal/service"
)

// AnalyticsHandler handles analytics-related HTTP requests.
type AnalyticsHandler struct {
	analyticsService *service.AnalyticsService
	envRepo          repository.EnvironmentRepository
}

// NewAnalyticsHandler creates a new analytics handler.
func NewAnalyticsHandler(analyticsService *service.AnalyticsService, envRepo repository.EnvironmentRepository) *AnalyticsHandler {
	return &AnalyticsHandler{
		analyticsService: analyticsService,
		envRepo:          envRepo,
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
	envID := parseOptionalEnvID(r)

	summary, err := h.analyticsService.GetProjectSummary(r.Context(), projectID, envID, startTime, endTime)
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
	envID := parseOptionalEnvID(r)

	flags, err := h.analyticsService.GetTopFlags(r.Context(), projectID, envID, startTime, endTime, limit)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, flags)
}

// GetBatchFlagStats returns statistics for multiple flags.
// GET /api/v1/projects/{projectId}/analytics/flags/batch-stats
func (h *AnalyticsHandler) GetBatchFlagStats(w http.ResponseWriter, r *http.Request) {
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

	flagIDsStr := r.URL.Query().Get("flagIds")
	if flagIDsStr == "" {
		response.ValidationError(w, "Flag IDs are required")
		return
	}

	var flagIDs []uuid.UUID
	for _, idStr := range strings.Split(flagIDsStr, ",") {
		id, err := uuid.Parse(strings.TrimSpace(idStr))
		if err != nil {
			response.ValidationError(w, "Invalid flag ID: "+idStr)
			return
		}
		flagIDs = append(flagIDs, id)
	}

	startTime, endTime := parseTimeRange(r)

	stats, err := h.analyticsService.GetBatchFlagStats(r.Context(), flagIDs, envID, startTime, endTime)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Convert map to string-keyed for JSON response
	result := make(map[string]*domain.EvaluationStats)
	for id, s := range stats {
		result[id.String()] = s
	}

	response.JSON(w, http.StatusOK, result)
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
		"flagId":        flagID,
		"environmentId": envID,
		"granularity":   granularity,
		"startTime":     startTime,
		"endTime":       endTime,
		"data":          points,
	})
}

// parseTimeRange extracts start and end times from query parameters.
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

// parseOptionalEnvID parses an optional environment ID from query parameters.
func parseOptionalEnvID(r *http.Request) *uuid.UUID {
	if envIDStr := r.URL.Query().Get("environmentId"); envIDStr != "" {
		if id, err := uuid.Parse(envIDStr); err == nil {
			return &id
		}
	}
	return nil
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
