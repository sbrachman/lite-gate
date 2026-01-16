package response

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/logger"
)

// JSON sends a JSON response
func JSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

// Error sends an error response
func Error(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "Internal server error"

	switch {
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
		message = "Not found"
	case errors.Is(err, domain.ErrAlreadyExists), errors.Is(err, domain.ErrEmailAlreadyExists):
		status = http.StatusConflict
		message = err.Error()
	case errors.Is(err, domain.ErrUnauthorized), errors.Is(err, domain.ErrInvalidCredentials):
		status = http.StatusUnauthorized
		message = err.Error()
	case errors.Is(err, domain.ErrForbidden), errors.Is(err, domain.ErrInsufficientPermission):
		status = http.StatusForbidden
		message = err.Error()
	case errors.Is(err, domain.ErrInvalidInput),
		errors.Is(err, domain.ErrNameRequired),
		errors.Is(err, domain.ErrKeyRequired),
		errors.Is(err, domain.ErrInvalidKey),
		errors.Is(err, domain.ErrFlagTypeRequired),
		errors.Is(err, domain.ErrInvalidFlagType),
		errors.Is(err, domain.ErrConditionRequired),
		errors.Is(err, domain.ErrInvalidRolloutPercent),
		errors.Is(err, domain.ErrInvalidCondition),
		errors.Is(err, domain.ErrWeakPassword),
		errors.Is(err, domain.ErrCannotRemoveLastOwner),
		errors.Is(err, domain.ErrNotOrganizationMember),
		errors.Is(err, domain.ErrOrganizationRequired),
		errors.Is(err, domain.ErrFlagIDRequired),
		errors.Is(err, domain.ErrEnvironmentIDRequired),
		errors.Is(err, domain.ErrInvalidChangeType),
		errors.Is(err, domain.ErrScheduledTimeInPast),
		errors.Is(err, domain.ErrWebhookURLRequired),
		errors.Is(err, domain.ErrWebhookEventsRequired):
		status = http.StatusBadRequest
		message = err.Error()
	default:
		// Log unexpected errors
		logger.Error("Unexpected error", "error", err)
	}

	JSON(w, status, map[string]string{"error": message})
}

// ValidationError sends a validation error response
func ValidationError(w http.ResponseWriter, message string) {
	JSON(w, http.StatusBadRequest, map[string]string{"error": message})
}

// DecodeJSON decodes JSON from the request body
func DecodeJSON(r *http.Request, v interface{}) error {
	return json.NewDecoder(r.Body).Decode(v)
}
