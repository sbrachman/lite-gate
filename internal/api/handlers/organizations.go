package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/api/middleware"
	"github.com/litegate/lite-gate/internal/api/response"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/repository"
	"github.com/litegate/lite-gate/internal/service"
)

type OrganizationHandler struct {
	orgRepo      repository.OrganizationRepository
	permRepo     repository.PermissionRepository
	auditService *service.AuditService
}

func NewOrganizationHandler(
	orgRepo repository.OrganizationRepository,
	permRepo repository.PermissionRepository,
	auditService *service.AuditService,
) *OrganizationHandler {
	return &OrganizationHandler{
		orgRepo:      orgRepo,
		permRepo:     permRepo,
		auditService: auditService,
	}
}

func (h *OrganizationHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r.Context())

	orgs, err := h.orgRepo.ListByUser(r.Context(), userID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, orgs)
}

func (h *OrganizationHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r.Context())

	var input domain.CreateOrganizationInput
	if err := response.DecodeJSON(r, &input); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	if err := input.Validate(); err != nil {
		response.Error(w, err)
		return
	}

	org, err := h.orgRepo.Create(r.Context(), input)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Add creator as owner
	_, err = h.orgRepo.AddMember(r.Context(), org.ID, domain.AddOrganizationMemberInput{
		UserID: userID,
		Role:   domain.OrgRoleOwner,
	})
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, org)

	// Log audit
	if creatorID, ok := middleware.GetUserID(r.Context()); ok {
		h.auditService.LogOrganizationCreate(r.Context(), creatorID, org)
	}
}

func (h *OrganizationHandler) Get(w http.ResponseWriter, r *http.Request) {
	orgID, _ := middleware.GetOrgID(r.Context())

	org, err := h.orgRepo.GetByID(r.Context(), orgID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, org)
}

func (h *OrganizationHandler) Update(w http.ResponseWriter, r *http.Request) {
	orgID, _ := middleware.GetOrgID(r.Context())

	var input domain.UpdateOrganizationInput
	if err := response.DecodeJSON(r, &input); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	// Get before state for audit
	before, err := h.orgRepo.GetByID(r.Context(), orgID)
	if err != nil {
		response.Error(w, err)
		return
	}

	org, err := h.orgRepo.Update(r.Context(), orgID, input)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Log audit
	if userID, ok := middleware.GetUserID(r.Context()); ok {
		h.auditService.LogOrganizationUpdate(r.Context(), userID, before, org)
	}

	response.JSON(w, http.StatusOK, org)
}

func (h *OrganizationHandler) Delete(w http.ResponseWriter, r *http.Request) {
	orgID, _ := middleware.GetOrgID(r.Context())

	// Get for audit before deleting
	org, err := h.orgRepo.GetByID(r.Context(), orgID)
	if err != nil {
		response.Error(w, err)
		return
	}

	if err := h.orgRepo.Delete(r.Context(), orgID); err != nil {
		response.Error(w, err)
		return
	}

	// Log audit
	if userID, ok := middleware.GetUserID(r.Context()); ok {
		h.auditService.LogOrganizationDelete(r.Context(), userID, org)
	}

	response.JSON(w, http.StatusNoContent, nil)
}

// Member management
func (h *OrganizationHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	orgID, _ := middleware.GetOrgID(r.Context())

	members, err := h.orgRepo.ListMembers(r.Context(), orgID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, members)
}

func (h *OrganizationHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	orgID, _ := middleware.GetOrgID(r.Context())

	var input domain.AddOrganizationMemberInput
	if err := response.DecodeJSON(r, &input); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	// Get org for audit metadata
	org, err := h.orgRepo.GetByID(r.Context(), orgID)
	if err != nil {
		response.Error(w, err)
		return
	}

	member, err := h.orgRepo.AddMember(r.Context(), orgID, input)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Log audit
	if userID, ok := middleware.GetUserID(r.Context()); ok {
		h.auditService.LogOrganizationMemberAdd(r.Context(), userID, orgID, org.Name, input.UserID, input.Role)
	}

	response.JSON(w, http.StatusCreated, member)
}

func (h *OrganizationHandler) UpdateMemberRole(w http.ResponseWriter, r *http.Request) {
	orgID, _ := middleware.GetOrgID(r.Context())
	memberIDStr := chi.URLParam(r, "memberId")
	memberID, err := uuid.Parse(memberIDStr)
	if err != nil {
		response.ValidationError(w, "Invalid member ID")
		return
	}

	var input struct {
		Role domain.OrganizationRole `json:"role"`
	}
	if err := response.DecodeJSON(r, &input); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	// Get org and old member state for audit
	org, err := h.orgRepo.GetByID(r.Context(), orgID)
	if err != nil {
		response.Error(w, err)
		return
	}
	members, err := h.orgRepo.ListMembers(r.Context(), orgID)
	if err != nil {
		response.Error(w, err)
		return
	}
	var oldRole domain.OrganizationRole
	for _, m := range members {
		if m.UserID == memberID {
			oldRole = m.Role
			break
		}
	}

	err = h.orgRepo.UpdateMemberRole(r.Context(), orgID, memberID, input.Role)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Log audit
	if userID, ok := middleware.GetUserID(r.Context()); ok {
		h.auditService.LogOrganizationMemberRoleUpdate(r.Context(), userID, orgID, org.Name, memberID, oldRole, input.Role)
	}

	response.JSON(w, http.StatusOK, map[string]string{"message": "Role updated"})
}

func (h *OrganizationHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	orgID, _ := middleware.GetOrgID(r.Context())
	memberIDStr := chi.URLParam(r, "memberId")
	memberID, err := uuid.Parse(memberIDStr)
	if err != nil {
		response.ValidationError(w, "Invalid member ID")
		return
	}

	// Get org for audit
	org, err := h.orgRepo.GetByID(r.Context(), orgID)
	if err != nil {
		response.Error(w, err)
		return
	}

	err = h.orgRepo.RemoveMember(r.Context(), orgID, memberID)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Log audit
	if userID, ok := middleware.GetUserID(r.Context()); ok {
		h.auditService.LogOrganizationMemberRemove(r.Context(), userID, orgID, org.Name, memberID)
	}

	response.JSON(w, http.StatusNoContent, nil)
}
