package handlers

import (
	"net/http"

	"github.com/litegate/lite-gate/internal/api/response"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/repository"
)

type EnvironmentHandler struct {
	envRepo repository.EnvironmentRepository
}

func NewEnvironmentHandler(envRepo repository.EnvironmentRepository) *EnvironmentHandler {
	return &EnvironmentHandler{envRepo: envRepo}
}

func (h *EnvironmentHandler) ListByProject(w http.ResponseWriter, r *http.Request) {
	projectID, ok := GetUUIDParam(w, r, "projectId")
	if !ok {
		return
	}

	envs, err := h.envRepo.ListByProject(r.Context(), projectID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, envs)
}

func (h *EnvironmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	projectID, ok := GetUUIDParam(w, r, "projectId")
	if !ok {
		return
	}

	var input domain.CreateEnvironmentInput
	if err := response.DecodeJSON(r, &input); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	input.ProjectID = projectID

	if err := input.Validate(); err != nil {
		response.Error(w, err)
		return
	}

	env, err := h.envRepo.Create(r.Context(), input)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, env)
}

func (h *EnvironmentHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := GetUUIDParam(w, r, "id")
	if !ok {
		return
	}

	env, err := h.envRepo.GetByID(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, env)
}

func (h *EnvironmentHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := GetUUIDParam(w, r, "id")
	if !ok {
		return
	}

	var input domain.UpdateEnvironmentInput
	if err := response.DecodeJSON(r, &input); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	env, err := h.envRepo.Update(r.Context(), id, input)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, env)
}

func (h *EnvironmentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := GetUUIDParam(w, r, "id")
	if !ok {
		return
	}

	if err := h.envRepo.Delete(r.Context(), id); err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusNoContent, nil)
}

func (h *EnvironmentHandler) RotateSDKKey(w http.ResponseWriter, r *http.Request) {
	id, ok := GetUUIDParam(w, r, "id")
	if !ok {
		return
	}

	env, err := h.envRepo.RotateSDKKey(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, env)
}
