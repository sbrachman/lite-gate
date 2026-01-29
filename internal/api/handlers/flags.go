package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/api/middleware"
	"github.com/litegate/lite-gate/internal/api/response"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/evaluation"
	"github.com/litegate/lite-gate/internal/repository"
	"github.com/litegate/lite-gate/internal/service"
)

type FlagHandler struct {
	flagRepo       repository.FlagRepository
	ruleRepo       repository.RuleRepository
	envRepo        repository.EnvironmentRepository
	auditService   *service.AuditService
	evalService    service.IEvaluationService
	webhookService *service.WebhookService
}

func NewFlagHandler(
	flagRepo repository.FlagRepository,
	ruleRepo repository.RuleRepository,
	envRepo repository.EnvironmentRepository,
	auditService *service.AuditService,
	evalService service.IEvaluationService,
	webhookService *service.WebhookService,
) *FlagHandler {
	return &FlagHandler{
		flagRepo:       flagRepo,
		ruleRepo:       ruleRepo,
		envRepo:        envRepo,
		auditService:   auditService,
		evalService:    evalService,
		webhookService: webhookService,
	}
}

func (h *FlagHandler) ListByProject(w http.ResponseWriter, r *http.Request) {
	projectID, ok := GetUUIDParam(w, r, "projectId")
	if !ok {
		return
	}

	status := r.URL.Query().Get("status")
	includeDeleted := status == "deleted" || status == "all" || r.URL.Query().Get("includeDeleted") == "true"

	// Check if pagination is requested
	if r.URL.Query().Get("page") != "" || r.URL.Query().Get("pageSize") != "" {
		pagination := GetPagination(r)
		// For now, let's just use existing pagination, passing the filter down
		result, err := h.flagRepo.ListByProjectPaginated(r.Context(), projectID, pagination, includeDeleted)
		if err != nil {
			response.Error(w, err)
			return
		}
		response.JSON(w, http.StatusOK, result)
		return
	}

	// List with filter
	flags, err := h.flagRepo.ListByProjectWithFilter(r.Context(), projectID, includeDeleted)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, flags)
}

func (h *FlagHandler) Create(w http.ResponseWriter, r *http.Request) {
	projectID, ok := GetUUIDParam(w, r, "projectId")
	if !ok {
		return
	}

	var input domain.CreateFlagInput
	if err := response.DecodeJSON(r, &input); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	input.ProjectID = projectID

	if err := input.Validate(); err != nil {
		response.Error(w, err)
		return
	}

	flag, err := h.flagRepo.Create(r.Context(), input)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Log audit
	if userID, ok := middleware.GetUserID(r.Context()); ok {
		h.auditService.LogFlagCreate(r.Context(), userID, flag)
	}

	h.webhookService.TriggerEvent(r.Context(), input.ProjectID, domain.WebhookEventFlagCreated, flag)

	response.JSON(w, http.StatusCreated, flag)
}

func (h *FlagHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := GetUUIDParam(w, r, "id")
	if !ok {
		return
	}

	flag, err := h.flagRepo.GetByID(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, flag)
}

func (h *FlagHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := GetUUIDParam(w, r, "id")
	if !ok {
		return
	}

	var input domain.UpdateFlagInput
	if err := response.DecodeJSON(r, &input); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	// Get current version for audit log diff
	before, err := h.flagRepo.GetByID(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}

	flag, err := h.flagRepo.Update(r.Context(), id, input)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Log audit
	if userID, ok := middleware.GetUserID(r.Context()); ok {
		h.auditService.LogFlagUpdate(r.Context(), userID, before, flag)
	}

	h.webhookService.TriggerEvent(r.Context(), flag.ProjectID, domain.WebhookEventFlagUpdated, flag)

	response.JSON(w, http.StatusOK, flag)
}

func (h *FlagHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := GetUUIDParam(w, r, "id")
	if !ok {
		return
	}

	// Get flag for audit before deleting
	flag, err := h.flagRepo.GetByID(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}

	if err := h.flagRepo.Delete(r.Context(), id); err != nil {
		response.Error(w, err)
		return
	}

	// Log audit
	if userID, ok := middleware.GetUserID(r.Context()); ok {
		h.auditService.LogFlagDelete(r.Context(), userID, flag)
	}

	h.webhookService.TriggerEvent(r.Context(), flag.ProjectID, domain.WebhookEventFlagDeleted, flag)

	response.JSON(w, http.StatusNoContent, nil)
}

func (h *FlagHandler) Restore(w http.ResponseWriter, r *http.Request) {
	id, ok := GetUUIDParam(w, r, "id")
	if !ok {
		return
	}

	if err := h.flagRepo.Restore(r.Context(), id); err != nil {
		response.Error(w, err)
		return
	}

	// Fetch restored flag for auditing
	flag, err := h.flagRepo.GetByID(r.Context(), id)
	if err != nil {
		// Should not happen, but log error if it does
		response.Error(w, err)
		return
	}

	// Log audit
	if userID, ok := middleware.GetUserID(r.Context()); ok {
		h.auditService.LogFlagRestore(r.Context(), userID, flag)
	}

	h.webhookService.TriggerEvent(r.Context(), flag.ProjectID, domain.WebhookEventFlagCreated, flag) // Restoring effectively re-creates it in the active list, or we could define a Restored event. Using Created for now or Updated? Let's use Updated or Created. 'Updated' fits better if ID same. But 'Restored' logic usually implies 'Created' if we treat Soft Delete as gone. Let's stick to 'Updated' as it's safe, OR 'Created'. Actually, sticking to 'FlagUpdated' is probably safest if consumers expect 'Created' to be new. Let's use FlagUpdated.
	// Wait, the plan didn't specify Restore. I'll use FlagUpdated.
	h.webhookService.TriggerEvent(r.Context(), flag.ProjectID, domain.WebhookEventFlagUpdated, flag)

	response.JSON(w, http.StatusOK, flag)
}

func (h *FlagHandler) Toggle(w http.ResponseWriter, r *http.Request) {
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

	var input struct {
		Enabled bool `json:"enabled"`
	}
	if err := response.DecodeJSON(r, &input); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	if err := h.flagRepo.SetFlagEnabled(r.Context(), flagID, envID, input.Enabled); err != nil {
		response.Error(w, err)
		return
	}

	// Log audit
	if userID, ok := middleware.GetUserID(r.Context()); ok {
		if flag, err := h.flagRepo.GetByID(r.Context(), flagID); err == nil {
			envName := envID.String() // fallback
			if env, err := h.envRepo.GetByID(r.Context(), envID); err == nil {
				envName = env.Name
			}
			h.auditService.LogFlagToggle(r.Context(), userID, flag, envID, envName, input.Enabled)
		}
	}

	// Trigger webhook
	if flag, err := h.flagRepo.GetByID(r.Context(), flagID); err == nil {
		h.webhookService.TriggerEvent(r.Context(), flag.ProjectID, domain.WebhookEventFlagToggled, map[string]interface{}{
			"flagId":  flag.ID,
			"envId":   envID,
			"enabled": input.Enabled,
		})
	}

	response.JSON(w, http.StatusOK, map[string]bool{"enabled": input.Enabled})
}

// SetRollout sets the rollout percentage for a flag in an environment
func (h *FlagHandler) SetRollout(w http.ResponseWriter, r *http.Request) {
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

	var input struct {
		Percentage *int `json:"percentage"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	// Validate percentage is 0-100 if provided
	if input.Percentage != nil && (*input.Percentage < 0 || *input.Percentage > 100) {
		response.ValidationError(w, "Percentage must be between 0 and 100")
		return
	}

	if err := h.flagRepo.SetRolloutPercentage(r.Context(), flagID, envID, input.Percentage); err != nil {
		response.Error(w, err)
		return
	}

	// Log audit
	if userID, ok := middleware.GetUserID(r.Context()); ok {
		if flag, err := h.flagRepo.GetByID(r.Context(), flagID); err == nil {
			envName := envID.String() // fallback
			if env, err := h.envRepo.GetByID(r.Context(), envID); err == nil {
				envName = env.Name
			}
			h.auditService.LogFlagRollout(r.Context(), userID, flag, envID, envName, input.Percentage)
		}
	}

	// Trigger webhook
	if flag, err := h.flagRepo.GetByID(r.Context(), flagID); err == nil {
		h.webhookService.TriggerEvent(r.Context(), flag.ProjectID, domain.WebhookEventFlagUpdated, map[string]interface{}{
			"flagId":            flag.ID,
			"envId":             envID,
			"rolloutPercentage": input.Percentage,
		})
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{"rolloutPercentage": input.Percentage})
}

// GetFlagWithRules returns a flag with its rules for an environment
func (h *FlagHandler) GetFlagWithRules(w http.ResponseWriter, r *http.Request) {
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

	flag, err := h.flagRepo.GetByID(r.Context(), flagID)
	if err != nil {
		response.Error(w, err)
		return
	}

	flagEnv, err := h.flagRepo.GetFlagEnvironment(r.Context(), flagID, envID)
	if err != nil {
		response.Error(w, err)
		return
	}

	rules, err := h.ruleRepo.ListByFlagAndEnv(r.Context(), flagID, envID)
	if err != nil {
		response.Error(w, err)
		return
	}

	result := struct {
		*domain.Flag
		Enabled bool          `json:"enabled"`
		Rules   []domain.Rule `json:"rules"`
	}{
		Flag:    flag,
		Enabled: flagEnv.Enabled,
		Rules:   rules,
	}

	response.JSON(w, http.StatusOK, result)
}

// NOTE: AddVariation, UpdateVariation, DeleteVariation endpoints removed.
// Variations are no longer supported. Use serveValue in rules instead.

// Evaluate evaluates a flag against a context
func (h *FlagHandler) Evaluate(w http.ResponseWriter, r *http.Request) {
	flagID, ok := GetUUIDParam(w, r, "id")
	if !ok {
		return
	}

	envID, err := uuid.Parse(chi.URLParam(r, "envId"))
	if err != nil {
		response.ValidationError(w, "Invalid environment ID")
		return
	}

	var evalCtx evaluation.EvaluationContext
	if err := response.DecodeJSON(r, &evalCtx); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	// Fetch flag to get its key
	flag, err := h.flagRepo.GetByID(r.Context(), flagID)
	if err != nil {
		response.Error(w, err)
		return
	}

	eval, err := h.evalService.EvaluateFlag(r.Context(), envID, flag.Key, &evalCtx)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, eval)
}
