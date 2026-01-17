package handlers

import (
	"net/http"

	"github.com/litegate/lite-gate/internal/api/middleware"
	"github.com/litegate/lite-gate/internal/api/response"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/repository"
	"github.com/litegate/lite-gate/internal/service"
)

type ProjectHandler struct {
	projectRepo  repository.ProjectRepository
	envRepo      repository.EnvironmentRepository
	auditService *service.AuditService
}

func NewProjectHandler(projectRepo repository.ProjectRepository, envRepo repository.EnvironmentRepository, auditService *service.AuditService) *ProjectHandler {
	return &ProjectHandler{
		projectRepo:  projectRepo,
		envRepo:      envRepo,
		auditService: auditService,
	}
}

func (h *ProjectHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, domain.ErrUnauthorized)
		return
	}

	projects, err := h.projectRepo.ListByUser(r.Context(), userID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, projects)
}

func (h *ProjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateProjectInput
	if err := response.DecodeJSON(r, &input); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	if err := input.Validate(); err != nil {
		response.Error(w, err)
		return
	}

	project, err := h.projectRepo.Create(r.Context(), input)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Create default environments
	for _, envInput := range domain.DefaultEnvironments(project.ID) {
		_, err := h.envRepo.Create(r.Context(), envInput)
		if err != nil {
			// Log error but don't fail the request
			continue
		}
	}

	response.JSON(w, http.StatusCreated, project)

	// Log audit
	if userID, ok := middleware.GetUserID(r.Context()); ok {
		h.auditService.LogProjectCreate(r.Context(), userID, project)
	}
}

func (h *ProjectHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := GetUUIDParam(w, r, "projectId")
	if !ok {
		return
	}

	project, err := h.projectRepo.GetByID(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, project)
}

func (h *ProjectHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := GetUUIDParam(w, r, "projectId")
	if !ok {
		return
	}

	var input domain.UpdateProjectInput
	if err := response.DecodeJSON(r, &input); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	// Get before state for audit
	before, err := h.projectRepo.GetByID(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}

	project, err := h.projectRepo.Update(r.Context(), id, input)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Log audit
	if userID, ok := middleware.GetUserID(r.Context()); ok {
		h.auditService.LogProjectUpdate(r.Context(), userID, before, project)
	}

	response.JSON(w, http.StatusOK, project)
}

func (h *ProjectHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := GetUUIDParam(w, r, "projectId")
	if !ok {
		return
	}

	// Get for audit before deleting
	project, err := h.projectRepo.GetByID(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}

	if err := h.projectRepo.Delete(r.Context(), id); err != nil {
		response.Error(w, err)
		return
	}

	// Log audit
	if userID, ok := middleware.GetUserID(r.Context()); ok {
		h.auditService.LogProjectDelete(r.Context(), userID, project)
	}

	response.JSON(w, http.StatusNoContent, nil)
}
