package handlers

import (
	"net/http"

	"github.com/litegate/lite-gate/internal/api/middleware"
	"github.com/litegate/lite-gate/internal/api/response"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/evaluation"
	"github.com/litegate/lite-gate/internal/repository"
	"github.com/litegate/lite-gate/internal/service"
)

type SDKHandler struct {
	evalService      service.IEvaluationService
	analyticsService *service.AnalyticsService
	envRepo          repository.EnvironmentRepository
}

func NewSDKHandler(evalService service.IEvaluationService, analyticsService *service.AnalyticsService) *SDKHandler {
	return &SDKHandler{
		evalService:      evalService,
		analyticsService: analyticsService,
	}
}

// NewSDKHandlerWithEnvRepo creates an SDK handler with environment repository for analytics.
func NewSDKHandlerWithEnvRepo(evalService service.IEvaluationService, analyticsService *service.AnalyticsService, envRepo repository.EnvironmentRepository) *SDKHandler {
	return &SDKHandler{
		evalService:      evalService,
		analyticsService: analyticsService,
		envRepo:          envRepo,
	}
}

// GetDefinitions returns the flag definitions for the current environment
// Used by server-side SDKs for local evaluation
func (h *SDKHandler) GetDefinitions(w http.ResponseWriter, r *http.Request) {
	keyType, _ := middleware.GetKeyType(r.Context())
	if keyType != middleware.KeyTypeServer {
		response.ValidationError(w, "This endpoint requires a Server Secret Key")
		return
	}

	envID, ok := middleware.GetEnvID(r.Context())
	if !ok {
		response.Error(w, domain.ErrUnauthorized)
		return
	}

	definitions, err := h.evalService.GetDefinitions(r.Context(), envID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, definitions)
}

// GetAllFlags evaluates flags for the given context
// Used by client-side SDKs
func (h *SDKHandler) GetAllFlags(w http.ResponseWriter, r *http.Request) {
	keyType, _ := middleware.GetKeyType(r.Context())
	if keyType != middleware.KeyTypeClient {
		response.ValidationError(w, "This endpoint requires a Client Publishable Key")
		return
	}

	envID, ok := middleware.GetEnvID(r.Context())
	if !ok {
		response.Error(w, domain.ErrUnauthorized)
		return
	}

	var evalCtx evaluation.EvaluationContext
	if err := response.DecodeJSON(r, &evalCtx); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	// Ensure entities map exists
	if evalCtx.Entities == nil {
		evalCtx.Entities = make(map[string]evaluation.EntityContext)
	}

	results, err := h.evalService.EvaluateAllFlags(r.Context(), envID, &evalCtx)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Record evaluation analytics for all flags
	if h.analyticsService != nil {
		userKey := getUserKey(&evalCtx)
		for _, result := range results {
			h.analyticsService.RecordEvaluation(r.Context(), domain.RecordEvaluationInput{
				FlagID:         result.FlagID,
				FlagKey:        result.FlagKey,
				EnvironmentID:  envID,
				UserKey:        userKey,
				VariationValue: result.Value,
				RuleID:         result.RuleID,
				Reason:         domain.EvaluationReason(result.Reason),
			})
		}
	}

	response.JSON(w, http.StatusOK, results)
}

// EvaluateFlag evaluates a single flag
func (h *SDKHandler) EvaluateFlag(w http.ResponseWriter, r *http.Request) {
	// Validate SDK key type - only server keys can use single evaluate
	keyType, _ := middleware.GetKeyType(r.Context())
	if keyType != middleware.KeyTypeServer && keyType != middleware.KeyTypeClient {
		response.ValidationError(w, "Invalid SDK key type for this endpoint")
		return
	}

	envID, ok := middleware.GetEnvID(r.Context())
	if !ok {
		response.Error(w, domain.ErrUnauthorized)
		return
	}

	var input struct {
		FlagKey string                       `json:"flagKey"`
		Context evaluation.EvaluationContext `json:"context"`
	}
	if err := response.DecodeJSON(r, &input); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	result, err := h.evalService.EvaluateFlag(r.Context(), envID, input.FlagKey, &input.Context)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Record evaluation analytics asynchronously
	if h.analyticsService != nil {
		userKey := getUserKey(&input.Context)
		h.analyticsService.RecordEvaluation(r.Context(), domain.RecordEvaluationInput{
			FlagID:         result.FlagID,
			FlagKey:        result.FlagKey,
			EnvironmentID:  envID,
			UserKey:        userKey,
			VariationValue: result.Value,
			RuleID:         result.RuleID,
			Reason:         domain.EvaluationReason(result.Reason),
		})
	}

	response.JSON(w, http.StatusOK, result)
}

// EvaluateBatch evaluates multiple flags
func (h *SDKHandler) EvaluateBatch(w http.ResponseWriter, r *http.Request) {
	// Validate SDK key type - only server keys can use batch evaluate
	keyType, _ := middleware.GetKeyType(r.Context())
	if keyType != middleware.KeyTypeServer && keyType != middleware.KeyTypeClient {
		response.ValidationError(w, "Invalid SDK key type for this endpoint")
		return
	}

	envID, ok := middleware.GetEnvID(r.Context())
	if !ok {
		response.ValidationError(w, "Environment not found in context")
		return
	}

	var input struct {
		FlagKeys []string                     `json:"flagKeys"`
		Context  evaluation.EvaluationContext `json:"context"`
	}
	if err := response.DecodeJSON(r, &input); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	results := make(map[string]*domain.FlagEvaluation)
	for _, flagKey := range input.FlagKeys {
		result, err := h.evalService.EvaluateFlag(r.Context(), envID, flagKey, &input.Context)
		if err != nil {
			continue
		}
		results[flagKey] = result

		// Record evaluation analytics
		if h.analyticsService != nil {
			userKey := getUserKey(&input.Context)
			h.analyticsService.RecordEvaluation(r.Context(), domain.RecordEvaluationInput{
				FlagID:         result.FlagID,
				FlagKey:        result.FlagKey,
				EnvironmentID:  envID,
				UserKey:        userKey,
				VariationValue: result.Value,
				RuleID:         result.RuleID,
				Reason:         domain.EvaluationReason(result.Reason),
			})
		}
	}

	response.JSON(w, http.StatusOK, results)
}

// getUserKey extracts the primary user key from the evaluation context
func getUserKey(ctx *evaluation.EvaluationContext) string {
	if ctx == nil || ctx.Entities == nil {
		return "anonymous"
	}
	// Try to get user key first
	if user, ok := ctx.Entities["user"]; ok && user.Key != "" {
		return user.Key
	}
	// Fall back to any entity key
	for _, entity := range ctx.Entities {
		if entity.Key != "" {
			return entity.Key
		}
	}
	return "anonymous"
}

// MaxSDKEventBatchSize is the maximum number of events allowed in a single batch.
const MaxSDKEventBatchSize = 1000

// ReceiveAnalyticsEvents receives batched evaluation events from SDKs.
// POST /sdk/v1/analytics/events
func (h *SDKHandler) ReceiveAnalyticsEvents(w http.ResponseWriter, r *http.Request) {
	envID, ok := middleware.GetEnvID(r.Context())
	if !ok {
		response.Error(w, domain.ErrUnauthorized)
		return
	}

	projectID, ok := middleware.GetProjectID(r.Context())
	if !ok {
		if h.envRepo != nil {
			env, err := h.envRepo.GetByID(r.Context(), envID)
			if err != nil {
				response.Error(w, domain.ErrUnauthorized)
				return
			}
			projectID = env.ProjectID
		} else {
			response.ValidationError(w, "Could not determine project from environment")
			return
		}
	}

	var batch domain.SDKEventBatch
	if err := response.DecodeJSON(r, &batch); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	if len(batch.Events) == 0 {
		response.JSON(w, http.StatusOK, map[string]string{"status": "ok", "message": "no events to process"})
		return
	}

	// Validate batch size to prevent abuse
	if len(batch.Events) > MaxSDKEventBatchSize {
		response.ValidationError(w, "Batch size exceeds maximum allowed (1000 events)")
		return
	}

	// Validate individual events
	if err := batch.Validate(); err != nil {
		response.ValidationError(w, err.Error())
		return
	}

	if err := h.analyticsService.ReceiveEvents(r.Context(), envID, projectID, batch); err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"status":    "ok",
		"processed": len(batch.Events),
	})
}
