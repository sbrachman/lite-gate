package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/api/middleware"
	"github.com/litegate/lite-gate/internal/api/response"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/repository"
)

type OrganizationHandler struct {
	orgRepo  repository.OrganizationRepository
	permRepo repository.PermissionRepository
}

func NewOrganizationHandler(
	orgRepo repository.OrganizationRepository,
	permRepo repository.PermissionRepository,
) *OrganizationHandler {
	return &OrganizationHandler{
		orgRepo:  orgRepo,
		permRepo: permRepo,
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

	org, err := h.orgRepo.Update(r.Context(), orgID, input)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, org)
}

func (h *OrganizationHandler) Delete(w http.ResponseWriter, r *http.Request) {
	orgID, _ := middleware.GetOrgID(r.Context())

	if err := h.orgRepo.Delete(r.Context(), orgID); err != nil {
		response.Error(w, err)
		return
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

	member, err := h.orgRepo.AddMember(r.Context(), orgID, input)
	if err != nil {
		response.Error(w, err)
		return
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

	err = h.orgRepo.UpdateMemberRole(r.Context(), orgID, memberID, input.Role)
	if err != nil {
		response.Error(w, err)
		return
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

	err = h.orgRepo.RemoveMember(r.Context(), orgID, memberID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusNoContent, nil)
}
