package handlers

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/api/response"
	"github.com/litegate/lite-gate/internal/domain"
)

// GetUUIDParam helper to parse UUID from URL params and handle error response
func GetUUIDParam(w http.ResponseWriter, r *http.Request, key string) (uuid.UUID, bool) {
	val := chi.URLParam(r, key)
	if val == "" {
		// Fallback logic
		if key == "projectId" {
			val = chi.URLParam(r, "id")
		} else if key == "orgId" {
			val = chi.URLParam(r, "id")
		} else if key == "id" {
			// Try other common keys if "id" is requested but missing
			if pid := chi.URLParam(r, "projectId"); pid != "" {
				val = pid
			} else if oid := chi.URLParam(r, "orgId"); oid != "" {
				val = oid
			}
		}
	}

	id, err := uuid.Parse(val)
	if err != nil {
		response.ValidationError(w, "Invalid "+key+" ID")
		return uuid.Nil, false
	}
	return id, true
}

func decodeJSON(r *http.Request, v interface{}) error {
	return response.DecodeJSON(r, v)
}

func respondError(w http.ResponseWriter, err error) {
	response.Error(w, err)
}

func respondJSON(w http.ResponseWriter, code int, payload interface{}) {
	response.JSON(w, code, payload)
}

// GetPagination parses pagination from query parameters
func GetPagination(r *http.Request) domain.PaginationInput {
	pagination := domain.DefaultPagination()

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil {
			pagination.Page = page
		}
	}

	if pageSizeStr := r.URL.Query().Get("pageSize"); pageSizeStr != "" {
		if pageSize, err := strconv.Atoi(pageSizeStr); err == nil {
			pagination.PageSize = pageSize
		}
	}

	pagination.Validate()
	return pagination
}
