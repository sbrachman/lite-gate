package handlers

import (
	"net/http"

	"github.com/litegate/lite-gate/internal/api/middleware"
	"github.com/litegate/lite-gate/internal/api/response"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/engine"
	"github.com/litegate/lite-gate/internal/evaluation"
	"github.com/litegate/lite-gate/internal/repository"
	"github.com/litegate/lite-gate/internal/service"
)

type SegmentHandler struct {
	segmentRepo  repository.SegmentRepository
	auditService *service.AuditService
	evalService  service.IEvaluationService

	engine         *engine.Engine
	webhookService *service.WebhookService
}

func NewSegmentHandler(
	segmentRepo repository.SegmentRepository,
	auditService *service.AuditService,

	evalService service.IEvaluationService,
	webhookService *service.WebhookService,
) *SegmentHandler {
	return &SegmentHandler{
		segmentRepo:    segmentRepo,
		auditService:   auditService,
		evalService:    evalService,
		engine:         engine.New(),
		webhookService: webhookService,
	}
}

func (h *SegmentHandler) ListByProject(w http.ResponseWriter, r *http.Request) {
	projectID, ok := GetUUIDParam(w, r, "projectId")
	if !ok {
		return
	}

	segments, err := h.segmentRepo.ListByProject(r.Context(), projectID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, segments)
}

func (h *SegmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	projectID, ok := GetUUIDParam(w, r, "projectId")
	if !ok {
		return
	}

	var input domain.CreateSegmentInput
	if err := response.DecodeJSON(r, &input); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	input.ProjectID = projectID

	if err := input.Validate(); err != nil {
		response.Error(w, err)
		return
	}

	// Validate all rule conditions
	for _, rule := range input.Rules {
		if _, err := h.engine.Parse(rule.Condition); err != nil {
			response.ValidationError(w, "Invalid condition expression: "+err.Error())
			return
		}
	}

	segment, err := h.segmentRepo.Create(r.Context(), input)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Log audit
	if userID, ok := middleware.GetUserID(r.Context()); ok {
		h.auditService.LogSegmentCreate(r.Context(), userID, segment)
	}

	h.webhookService.TriggerEvent(r.Context(), input.ProjectID, domain.WebhookEventSegmentCreated, segment)

	response.JSON(w, http.StatusCreated, segment)
}

func (h *SegmentHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := GetUUIDParam(w, r, "id")
	if !ok {
		return
	}

	segment, err := h.segmentRepo.GetByID(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, segment)
}

func (h *SegmentHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := GetUUIDParam(w, r, "id")
	if !ok {
		return
	}

	var input domain.UpdateSegmentInput
	if err := response.DecodeJSON(r, &input); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	// Validate all rule conditions if provided
	if input.Rules != nil {
		for _, rule := range input.Rules {
			if _, err := h.engine.Parse(rule.Condition); err != nil {
				response.ValidationError(w, "Invalid condition expression: "+err.Error())
				return
			}
		}
	}

	// Get current version for audit log diff
	before, err := h.segmentRepo.GetByID(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}

	segment, err := h.segmentRepo.Update(r.Context(), id, input)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Log audit
	if userID, ok := middleware.GetUserID(r.Context()); ok {
		h.auditService.LogSegmentUpdate(r.Context(), userID, before, segment)
	}

	h.webhookService.TriggerEvent(r.Context(), segment.ProjectID, domain.WebhookEventSegmentUpdated, segment)

	response.JSON(w, http.StatusOK, segment)
}

func (h *SegmentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := GetUUIDParam(w, r, "id")
	if !ok {
		return
	}

	// Get segment for audit before deleting
	segment, err := h.segmentRepo.GetByID(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}

	if err := h.segmentRepo.Delete(r.Context(), id); err != nil {
		response.Error(w, err)
		return
	}

	// Log audit
	if userID, ok := middleware.GetUserID(r.Context()); ok {
		h.auditService.LogSegmentDelete(r.Context(), userID, segment)
	}

	h.webhookService.TriggerEvent(r.Context(), segment.ProjectID, domain.WebhookEventSegmentDeleted, segment)

	response.JSON(w, http.StatusNoContent, nil)
}

// Evaluate evaluates a context against a segment
func (h *SegmentHandler) Evaluate(w http.ResponseWriter, r *http.Request) {
	id, ok := GetUUIDParam(w, r, "id")
	if !ok {
		return
	}

	var evalCtx evaluation.EvaluationContext
	if err := response.DecodeJSON(r, &evalCtx); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	match, err := h.evalService.EvaluateSegmentByID(r.Context(), id, &evalCtx)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]bool{"match": match})
}
