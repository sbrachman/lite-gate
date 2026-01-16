package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/api/response"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/engine"
	"github.com/litegate/lite-gate/internal/repository"
)

type SegmentHandler struct {
	segmentRepo repository.SegmentRepository
	engine      *engine.Engine
}

func NewSegmentHandler(segmentRepo repository.SegmentRepository) *SegmentHandler {
	return &SegmentHandler{
		segmentRepo: segmentRepo,
		engine:      engine.New(),
	}
}

func (h *SegmentHandler) ListByProject(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		response.ValidationError(w, "Invalid project ID")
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
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		response.ValidationError(w, "Invalid project ID")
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

	response.JSON(w, http.StatusCreated, segment)
}

func (h *SegmentHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.ValidationError(w, "Invalid segment ID")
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
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.ValidationError(w, "Invalid segment ID")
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

	segment, err := h.segmentRepo.Update(r.Context(), id, input)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, segment)
}

func (h *SegmentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.ValidationError(w, "Invalid segment ID")
		return
	}

	if err := h.segmentRepo.Delete(r.Context(), id); err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusNoContent, nil)
}
