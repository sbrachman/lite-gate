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
	flagRepo     repository.FlagRepository
	ruleRepo     repository.RuleRepository
	auditService *service.AuditService
	evalService  service.IEvaluationService
}

func NewFlagHandler(
	flagRepo repository.FlagRepository,
	ruleRepo repository.RuleRepository,
	auditService *service.AuditService,
	evalService service.IEvaluationService,
) *FlagHandler {
	return &FlagHandler{
		flagRepo:     flagRepo,
		ruleRepo:     ruleRepo,
		auditService: auditService,
		evalService:  evalService,
	}
}

func (h *FlagHandler) ListByProject(w http.ResponseWriter, r *http.Request) {
	projectID, ok := GetUUIDParam(w, r, "projectId")
	if !ok {
		return
	}

	// Check if pagination is requested
	if r.URL.Query().Get("page") != "" || r.URL.Query().Get("pageSize") != "" {
		pagination := GetPagination(r)
		result, err := h.flagRepo.ListByProjectPaginated(r.Context(), projectID, pagination)
		if err != nil {
			response.Error(w, err)
			return
		}
		response.JSON(w, http.StatusOK, result)
		return
	}

	// Default: return all flags (backward compatible)
	flags, err := h.flagRepo.ListByProject(r.Context(), projectID)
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

	response.JSON(w, http.StatusNoContent, nil)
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
			// Environment name could be fetched but let's use ID for now or fetch environment
			h.auditService.LogFlagToggle(r.Context(), userID, flag, envID, envID.String(), input.Enabled)
		}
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
			// In a real app we'd fetch the env name, but for now we'll use the ID
			h.auditService.LogFlagRollout(r.Context(), userID, flag, envID, envID.String(), input.Percentage)
		}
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

// AddVariation adds a new variation to a flag
func (h *FlagHandler) AddVariation(w http.ResponseWriter, r *http.Request) {
	flagID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.ValidationError(w, "Invalid flag ID")
		return
	}

	var input domain.VariationInput
	if err := response.DecodeJSON(r, &input); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	if input.Name == "" {
		response.ValidationError(w, "Variation name is required")
		return
	}

	// Get existing flag
	flag, err := h.flagRepo.GetByID(r.Context(), flagID)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Add new variation
	newVariation := domain.Variation{
		ID:    uuid.New(),
		Name:  input.Name,
		Value: input.Value,
	}
	flag.Variations = append(flag.Variations, newVariation)

	// Update flag with new variations
	variationInputs := make([]domain.VariationInput, len(flag.Variations))
	for i, v := range flag.Variations {
		valueBytes, _ := json.Marshal(v.Value)
		variationInputs[i] = domain.VariationInput{
			Name:  v.Name,
			Value: valueBytes,
		}
	}

	_, err = h.flagRepo.Update(r.Context(), flagID, domain.UpdateFlagInput{
		Variations: variationInputs,
	})
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, newVariation)
}

// UpdateVariation updates an existing variation
func (h *FlagHandler) UpdateVariation(w http.ResponseWriter, r *http.Request) {
	flagID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.ValidationError(w, "Invalid flag ID")
		return
	}

	variationID, err := uuid.Parse(chi.URLParam(r, "variationId"))
	if err != nil {
		response.ValidationError(w, "Invalid variation ID")
		return
	}

	var input domain.VariationInput
	if err := response.DecodeJSON(r, &input); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	// Get existing flag
	flag, err := h.flagRepo.GetByID(r.Context(), flagID)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Find and update the variation
	found := false
	for i, v := range flag.Variations {
		if v.ID == variationID {
			flag.Variations[i].Name = input.Name
			flag.Variations[i].Value = input.Value
			found = true
			break
		}
	}

	if !found {
		response.ValidationError(w, "Variation not found")
		return
	}

	// Update flag with modified variations
	variationInputs := make([]domain.VariationInput, len(flag.Variations))
	for i, v := range flag.Variations {
		valueBytes, _ := json.Marshal(v.Value)
		variationInputs[i] = domain.VariationInput{
			Name:  v.Name,
			Value: valueBytes,
		}
	}

	_, err = h.flagRepo.Update(r.Context(), flagID, domain.UpdateFlagInput{
		Variations: variationInputs,
	})
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, flag.Variations)
}

// DeleteVariation removes a variation from a flag
func (h *FlagHandler) DeleteVariation(w http.ResponseWriter, r *http.Request) {
	flagID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.ValidationError(w, "Invalid flag ID")
		return
	}

	variationID, err := uuid.Parse(chi.URLParam(r, "variationId"))
	if err != nil {
		response.ValidationError(w, "Invalid variation ID")
		return
	}

	// Get existing flag
	flag, err := h.flagRepo.GetByID(r.Context(), flagID)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Check minimum variations
	if len(flag.Variations) <= 2 {
		response.ValidationError(w, "Cannot delete variation: minimum 2 variations required")
		return
	}

	// Find and remove the variation
	newVariations := make([]domain.Variation, 0, len(flag.Variations)-1)
	found := false
	for _, v := range flag.Variations {
		if v.ID == variationID {
			found = true
			continue
		}
		newVariations = append(newVariations, v)
	}

	if !found {
		response.ValidationError(w, "Variation not found")
		return
	}

	// Update flag with remaining variations
	variationInputs := make([]domain.VariationInput, len(newVariations))
	for i, v := range newVariations {
		valueBytes, _ := json.Marshal(v.Value)
		variationInputs[i] = domain.VariationInput{
			Name:  v.Name,
			Value: valueBytes,
		}
	}

	_, err = h.flagRepo.Update(r.Context(), flagID, domain.UpdateFlagInput{
		Variations: variationInputs,
	})
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusNoContent, nil)
}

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
