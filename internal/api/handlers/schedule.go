package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/api/middleware"
	"github.com/litegate/lite-gate/internal/api/response"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/service"
)

// ScheduleHandler handles scheduled change HTTP requests
type ScheduleHandler struct {
	schedulerSvc *service.SchedulerService
}

// NewScheduleHandler creates a new schedule handler
func NewScheduleHandler(schedulerSvc *service.SchedulerService) *ScheduleHandler {
	return &ScheduleHandler{
		schedulerSvc: schedulerSvc,
	}
}

// CreateScheduledChangeRequest represents the request body for creating a scheduled change
type CreateScheduledChangeRequest struct {
	EnvironmentID string                      `json:"environmentId"`
	ChangeType    domain.ScheduledChangeType  `json:"changeType"`
	ChangeValue   *domain.RolloutChangeValue  `json:"changeValue,omitempty"`
	ScheduledAt   time.Time                   `json:"scheduledAt"`
}

// ListScheduledChanges returns scheduled changes for a flag
func (h *ScheduleHandler) ListScheduledChanges(w http.ResponseWriter, r *http.Request) {
	flagID, ok := GetUUIDParam(w, r, "id")
	if !ok {
		return
	}

	limit := getLimit(r, 20)

	changes, err := h.schedulerSvc.ListScheduledChanges(r.Context(), flagID, limit)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, changes)
}

// CreateScheduledChange creates a new scheduled change for a flag
func (h *ScheduleHandler) CreateScheduledChange(w http.ResponseWriter, r *http.Request) {
	flagID, ok := GetUUIDParam(w, r, "id")
	if !ok {
		return
	}

	var req CreateScheduledChangeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	envID, err := uuid.Parse(req.EnvironmentID)
	if err != nil {
		response.ValidationError(w, "Invalid environment ID")
		return
	}

	// Get user ID from context
	var userID *uuid.UUID
	if uid, ok := middleware.GetUserID(r.Context()); ok {
		userID = &uid
	}

	input := domain.CreateScheduledChangeInput{
		FlagID:        flagID,
		EnvironmentID: envID,
		ChangeType:    req.ChangeType,
		ScheduledAt:   req.ScheduledAt,
		CreatedBy:     userID,
	}

	if req.ChangeValue != nil {
		input.ChangeValue = req.ChangeValue
	}

	change, err := h.schedulerSvc.CreateScheduledChange(r.Context(), input)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, change)
}

// GetScheduledChange returns a specific scheduled change
func (h *ScheduleHandler) GetScheduledChange(w http.ResponseWriter, r *http.Request) {
	changeIDStr := chi.URLParam(r, "changeId")
	changeID, err := uuid.Parse(changeIDStr)
	if err != nil {
		response.ValidationError(w, "Invalid change ID")
		return
	}

	change, err := h.schedulerSvc.GetScheduledChange(r.Context(), changeID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, change)
}

// CancelScheduledChange cancels a pending scheduled change
func (h *ScheduleHandler) CancelScheduledChange(w http.ResponseWriter, r *http.Request) {
	changeIDStr := chi.URLParam(r, "changeId")
	changeID, err := uuid.Parse(changeIDStr)
	if err != nil {
		response.ValidationError(w, "Invalid change ID")
		return
	}

	if err := h.schedulerSvc.CancelScheduledChange(r.Context(), changeID); err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{"status": "cancelled"})
}
