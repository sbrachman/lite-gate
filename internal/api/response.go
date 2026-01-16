package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/litegate/lite-gate/internal/domain"
)

// Response helpers

func JSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

func Error(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "Internal server error"

	switch {
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
		message = "Not found"
	case errors.Is(err, domain.ErrAlreadyExists):
		status = http.StatusConflict
		message = "Already exists"
	case errors.Is(err, domain.ErrUnauthorized):
		status = http.StatusUnauthorized
		message = "Unauthorized"
	case errors.Is(err, domain.ErrForbidden):
		status = http.StatusForbidden
		message = "Forbidden"
	case errors.Is(err, domain.ErrInvalidInput),
		errors.Is(err, domain.ErrNameRequired),
		errors.Is(err, domain.ErrKeyRequired),
		errors.Is(err, domain.ErrInvalidKey),
		errors.Is(err, domain.ErrFlagTypeRequired),
		errors.Is(err, domain.ErrInvalidFlagType),
		errors.Is(err, domain.ErrConditionRequired),
		errors.Is(err, domain.ErrInvalidRolloutPercent),
		errors.Is(err, domain.ErrInvalidCondition):
		status = http.StatusBadRequest
		message = err.Error()
	}

	JSON(w, status, map[string]string{"error": message})
}

func ValidationError(w http.ResponseWriter, message string) {
	JSON(w, http.StatusBadRequest, map[string]string{"error": message})
}

func DecodeJSON(r *http.Request, v interface{}) error {
	return json.NewDecoder(r.Body).Decode(v)
}
