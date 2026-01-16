package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/api/middleware"
	"github.com/litegate/lite-gate/internal/api/response"
	"github.com/litegate/lite-gate/internal/service"
)

// FlagVersionHandler handles flag version HTTP requests
type FlagVersionHandler struct {
	versionSvc *service.FlagVersionService
}

// NewFlagVersionHandler creates a new flag version handler
func NewFlagVersionHandler(versionSvc *service.FlagVersionService) *FlagVersionHandler {
	return &FlagVersionHandler{
		versionSvc: versionSvc,
	}
}

// ListVersionsRequest represents the request for listing versions
type ListVersionsRequest struct {
	Limit int `json:"limit,omitempty"`
}

// CreateVersionRequest represents the request for creating a version
type CreateVersionRequest struct {
	Comment string `json:"comment,omitempty"`
}

// RestoreVersionRequest represents the request for restoring a version
type RestoreVersionRequest struct {
	Version int `json:"version"`
}

// ListVersions returns all versions for a flag
func (h *FlagVersionHandler) ListVersions(w http.ResponseWriter, r *http.Request) {
	flagID, ok := GetUUIDParam(w, r, "id")
	if !ok {
		return
	}

	limit := 20
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	versions, err := h.versionSvc.ListVersions(r.Context(), flagID, limit)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, versions)
}

// GetVersion returns a specific version of a flag
func (h *FlagVersionHandler) GetVersion(w http.ResponseWriter, r *http.Request) {
	flagID, ok := GetUUIDParam(w, r, "id")
	if !ok {
		return
	}

	versionStr := chi.URLParam(r, "version")
	versionNum, err := strconv.Atoi(versionStr)
	if err != nil || versionNum < 1 {
		response.ValidationError(w, "Invalid version number")
		return
	}

	version, err := h.versionSvc.GetVersion(r.Context(), flagID, versionNum)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, version)
}

// CreateVersion creates a snapshot of the current flag state
func (h *FlagVersionHandler) CreateVersion(w http.ResponseWriter, r *http.Request) {
	flagID, ok := GetUUIDParam(w, r, "id")
	if !ok {
		return
	}

	var req CreateVersionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err.Error() != "EOF" {
		response.ValidationError(w, "Invalid request body")
		return
	}

	// Get user ID from context
	var userID *uuid.UUID
	if uid, ok := middleware.GetUserID(r.Context()); ok {
		userID = &uid
	}

	version, err := h.versionSvc.CreateVersion(r.Context(), flagID, userID, req.Comment)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, version)
}

// RestoreVersion restores a flag to a previous version
func (h *FlagVersionHandler) RestoreVersion(w http.ResponseWriter, r *http.Request) {
	flagID, ok := GetUUIDParam(w, r, "id")
	if !ok {
		return
	}

	var req RestoreVersionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	if req.Version < 1 {
		response.ValidationError(w, "Version must be at least 1")
		return
	}

	// Get user ID from context
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, nil)
		return
	}

	flag, err := h.versionSvc.RestoreVersion(r.Context(), flagID, req.Version, userID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, flag)
}
