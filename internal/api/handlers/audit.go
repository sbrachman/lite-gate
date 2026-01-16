package handlers

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/api/response"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/repository"
)

// AuditHandler handles audit log HTTP requests
type AuditHandler struct {
	auditRepo repository.AuditLogRepository
}

// NewAuditHandler creates a new audit handler
func NewAuditHandler(auditRepo repository.AuditLogRepository) *AuditHandler {
	return &AuditHandler{
		auditRepo: auditRepo,
	}
}

// ListByProject returns audit logs for a project
func (h *AuditHandler) ListByProject(w http.ResponseWriter, r *http.Request) {
	projectID, ok := GetUUIDParam(w, r, "id")
	if !ok {
		return
	}

	limit := getLimit(r, 50)

	logs, err := h.auditRepo.ListByProject(r.Context(), projectID, limit)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, logs)
}

// ListByFlag returns audit logs for a specific flag
func (h *AuditHandler) ListByFlag(w http.ResponseWriter, r *http.Request) {
	flagIDStr := chi.URLParam(r, "id")
	if flagIDStr == "" {
		flagIDStr = chi.URLParam(r, "flagId")
	}

	flagID, err := uuid.Parse(flagIDStr)
	if err != nil {
		response.ValidationError(w, "Invalid flag ID")
		return
	}

	limit := getLimit(r, 50)

	logs, err := h.auditRepo.ListByEntity(r.Context(), domain.AuditEntityFlag, flagID, limit)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, logs)
}

// ListByRule returns audit logs for a specific rule
func (h *AuditHandler) ListByRule(w http.ResponseWriter, r *http.Request) {
	ruleIDStr := chi.URLParam(r, "id")
	if ruleIDStr == "" {
		ruleIDStr = chi.URLParam(r, "ruleId")
	}

	ruleID, err := uuid.Parse(ruleIDStr)
	if err != nil {
		response.ValidationError(w, "Invalid rule ID")
		return
	}

	limit := getLimit(r, 50)

	logs, err := h.auditRepo.ListByEntity(r.Context(), domain.AuditEntityRule, ruleID, limit)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, logs)
}

// ListBySegment returns audit logs for a specific segment
func (h *AuditHandler) ListBySegment(w http.ResponseWriter, r *http.Request) {
	segmentIDStr := chi.URLParam(r, "id")
	if segmentIDStr == "" {
		segmentIDStr = chi.URLParam(r, "segmentId")
	}

	segmentID, err := uuid.Parse(segmentIDStr)
	if err != nil {
		response.ValidationError(w, "Invalid segment ID")
		return
	}

	limit := getLimit(r, 50)

	logs, err := h.auditRepo.ListByEntity(r.Context(), domain.AuditEntitySegment, segmentID, limit)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, logs)
}

// getLimit extracts limit from query params with a default and max
func getLimit(r *http.Request, defaultLimit int) int {
	limitStr := r.URL.Query().Get("limit")
	if limitStr == "" {
		return defaultLimit
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		return defaultLimit
	}

	if limit > 100 {
		return 100
	}

	return limit
}
