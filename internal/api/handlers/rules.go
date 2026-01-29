package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/api/middleware"
	"github.com/litegate/lite-gate/internal/api/response"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/engine"
	"github.com/litegate/lite-gate/internal/repository"
	"github.com/litegate/lite-gate/internal/service"
)

type RuleHandler struct {
	ruleRepo       repository.RuleRepository
	flagRepo       repository.FlagRepository
	auditService   *service.AuditService
	engine         *engine.Engine
	webhookService *service.WebhookService
}

func NewRuleHandler(
	ruleRepo repository.RuleRepository,
	flagRepo repository.FlagRepository,
	auditService *service.AuditService,
	webhookService *service.WebhookService,
) *RuleHandler {
	return &RuleHandler{
		ruleRepo: ruleRepo,

		flagRepo:       flagRepo,
		auditService:   auditService,
		engine:         engine.New(),
		webhookService: webhookService,
	}
}

func (h *RuleHandler) ListByFlagAndEnv(w http.ResponseWriter, r *http.Request) {
	flagID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.ValidationError(w, "Invalid flag ID")
		return
	}

	envID, err := uuid.Parse(chi.URLParam(r, "envId"))
	if err != nil {
		response.ValidationError(w, "Invalid environment ID")
		return
	}

	rules, err := h.ruleRepo.ListByFlagAndEnv(r.Context(), flagID, envID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, rules)
}

func (h *RuleHandler) Create(w http.ResponseWriter, r *http.Request) {
	flagID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.ValidationError(w, "Invalid flag ID")
		return
	}

	envID, err := uuid.Parse(chi.URLParam(r, "envId"))
	if err != nil {
		response.ValidationError(w, "Invalid environment ID")
		return
	}

	var input domain.CreateRuleInput
	if err := response.DecodeJSON(r, &input); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	input.FlagID = flagID
	input.EnvironmentID = envID

	if err := input.Validate(); err != nil {
		response.Error(w, err)
		return
	}

	// Validate the condition expression
	if input.Condition != "" {
		if _, err := h.engine.Parse(input.Condition); err != nil {
			response.ValidationError(w, "Invalid condition expression: "+err.Error())
			return
		}
	} else if len(input.SegmentIDs) == 0 {
		response.ValidationError(w, "Condition or SegmentIDs must be provided")
		return
	}

	rule, err := h.ruleRepo.Create(r.Context(), input)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Fetch flag for audit and webhook
	flag, flagErr := h.flagRepo.GetByID(r.Context(), rule.FlagID)

	// Log audit
	if userID, ok := middleware.GetUserID(r.Context()); ok {
		if flagErr == nil {
			h.auditService.LogRuleCreate(r.Context(), userID, flag.ProjectID, rule)
		}
	}

	// Trigger webhook
	if flagErr == nil {
		h.webhookService.TriggerEvent(r.Context(), flag.ProjectID, domain.WebhookEventRuleCreated, rule)
	}

	response.JSON(w, http.StatusCreated, rule)
}

func (h *RuleHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.ValidationError(w, "Invalid rule ID")
		return
	}

	rule, err := h.ruleRepo.GetByID(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, rule)
}

func (h *RuleHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.ValidationError(w, "Invalid rule ID")
		return
	}

	var input domain.UpdateRuleInput
	if err := response.DecodeJSON(r, &input); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	// Validate the condition expression if provided
	if input.Condition != nil {
		if _, err := h.engine.Parse(*input.Condition); err != nil {
			response.ValidationError(w, "Invalid condition expression: "+err.Error())
			return
		}
	}

	// Get before state for audit
	before, err := h.ruleRepo.GetByID(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}

	rule, err := h.ruleRepo.Update(r.Context(), id, input)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Fetch flag for audit and webhook
	flag, flagErr := h.flagRepo.GetByID(r.Context(), rule.FlagID)

	// Log audit
	if userID, ok := middleware.GetUserID(r.Context()); ok {
		if flagErr == nil {
			h.auditService.LogRuleUpdate(r.Context(), userID, flag.ProjectID, before, rule)
		}
	}

	// Trigger webhook
	if flagErr == nil {
		h.webhookService.TriggerEvent(r.Context(), flag.ProjectID, domain.WebhookEventRuleUpdated, rule)
	}

	response.JSON(w, http.StatusOK, rule)
}

func (h *RuleHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.ValidationError(w, "Invalid rule ID")
		return
	}

	// Get rule for audit before deleting
	rule, err := h.ruleRepo.GetByID(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}

	if err := h.ruleRepo.Delete(r.Context(), id); err != nil {
		response.Error(w, err)
		return
	}

	// Fetch flag for audit and webhook
	flag, flagErr := h.flagRepo.GetByID(r.Context(), rule.FlagID)

	// Log audit
	if userID, ok := middleware.GetUserID(r.Context()); ok {
		if flagErr == nil {
			h.auditService.LogRuleDelete(r.Context(), userID, flag.ProjectID, rule)
		}
	}

	// Trigger webhook
	if flagErr == nil {
		h.webhookService.TriggerEvent(r.Context(), flag.ProjectID, domain.WebhookEventRuleDeleted, rule)
	}

	response.JSON(w, http.StatusNoContent, nil)
}

func (h *RuleHandler) Reorder(w http.ResponseWriter, r *http.Request) {
	flagID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.ValidationError(w, "Invalid flag ID")
		return
	}

	envID, err := uuid.Parse(chi.URLParam(r, "envId"))
	if err != nil {
		response.ValidationError(w, "Invalid environment ID")
		return
	}

	var input domain.ReorderRulesInput
	if err := response.DecodeJSON(r, &input); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	if err := h.ruleRepo.Reorder(r.Context(), flagID, envID, input.RuleIDs); err != nil {
		response.Error(w, err)
		return
	}

	// Log audit
	if userID, ok := middleware.GetUserID(r.Context()); ok {
		if flag, err := h.flagRepo.GetByID(r.Context(), flagID); err == nil {
			// Environment name could be fetched but let's use ID for now
			h.auditService.LogRulesReordered(r.Context(), userID, flag, envID, envID.String())
		}
	}

	response.JSON(w, http.StatusOK, map[string]string{"message": "Rules reordered"})
}

// ValidateCondition validates a condition expression without saving
func (h *RuleHandler) ValidateCondition(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Condition string `json:"condition"`
	}
	if err := response.DecodeJSON(r, &input); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	ast, err := h.engine.Parse(input.Condition)
	if err != nil {
		response.JSON(w, http.StatusOK, map[string]interface{}{
			"valid": false,
			"error": err.Error(),
		})
		return
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"valid":  true,
		"parsed": ast.String(),
	})
}
