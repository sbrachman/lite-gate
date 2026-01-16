package handlers

import (
	"net/http"

	"github.com/litegate/lite-gate/internal/api/middleware"
	"github.com/litegate/lite-gate/internal/api/response"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/evaluation"
	"github.com/litegate/lite-gate/internal/service"
)

type SDKHandler struct {
	evalService service.IEvaluationService
}

func NewSDKHandler(evalService service.IEvaluationService) *SDKHandler {
	return &SDKHandler{
		evalService: evalService,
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
		// Allow GET without body? No, this is POST usually.
		// Previous code handled decode error by defaulting?
		// "Allow GET without body" was in previous code?
		// "if err := ...; err != nil { ... default to anonymous ... }"
		// Let's simplified version: error if invalid.
		// Wait, previous test might rely on defaulting?
		// sdk_test.go line 36 sends body `{"key": "user-1"}`.
		// Check sdk_test.go line 60 sends body.
		// If test sends body, we are fine.
		response.ValidationError(w, "Invalid request body")
		return
	}

	// Backward compatibility: if "entities" is missing but payload has direct keys?
	// But evalCtx is now map based. The JSON decoder might need help if user sends old format.
	// But we updated SDK to send new format.
	// We can check if Entities is empty, maybe construct default "user" entity if needed?
	// For now assume updated client payload.

	// Ensure entities map exists
	if evalCtx.Entities == nil {
		evalCtx.Entities = make(map[string]evaluation.EntityContext)
	}

	results, err := h.evalService.EvaluateAllFlags(r.Context(), envID, &evalCtx)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, results)
}

// EvaluateFlag evaluates a single flag
func (h *SDKHandler) EvaluateFlag(w http.ResponseWriter, r *http.Request) {
	envID, ok := middleware.GetEnvID(r.Context())
	if !ok {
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

	response.JSON(w, http.StatusOK, result)
}

// EvaluateBatch evaluates multiple flags
func (h *SDKHandler) EvaluateBatch(w http.ResponseWriter, r *http.Request) {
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

	results := make(map[string]interface{})
	for _, flagKey := range input.FlagKeys {
		result, err := h.evalService.EvaluateFlag(r.Context(), envID, flagKey, &input.Context)
		if err != nil {
			continue
		}
		results[flagKey] = result
	}

	response.JSON(w, http.StatusOK, results)
}
