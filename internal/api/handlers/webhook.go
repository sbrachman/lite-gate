package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/api/middleware"
	"github.com/litegate/lite-gate/internal/api/response"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/service"
)

// WebhookHandler handles webhook HTTP requests
type WebhookHandler struct {
	webhookSvc *service.WebhookService
}

// NewWebhookHandler creates a new webhook handler
func NewWebhookHandler(webhookSvc *service.WebhookService) *WebhookHandler {
	return &WebhookHandler{
		webhookSvc: webhookSvc,
	}
}

// CreateWebhookRequest represents the request body for creating a webhook
type CreateWebhookRequest struct {
	Name   string                   `json:"name"`
	URL    string                   `json:"url"`
	Secret string                   `json:"secret,omitempty"`
	Events []domain.WebhookEventType `json:"events"`
}

// UpdateWebhookRequest represents the request body for updating a webhook
type UpdateWebhookRequest struct {
	Name    *string                   `json:"name,omitempty"`
	URL     *string                   `json:"url,omitempty"`
	Secret  *string                   `json:"secret,omitempty"`
	Events  []domain.WebhookEventType `json:"events,omitempty"`
	Enabled *bool                     `json:"enabled,omitempty"`
}

// ListWebhooks returns all webhooks for a project
func (h *WebhookHandler) ListWebhooks(w http.ResponseWriter, r *http.Request) {
	projectID, ok := GetUUIDParam(w, r, "projectId")
	if !ok {
		return
	}

	webhooks, err := h.webhookSvc.ListWebhooks(r.Context(), projectID)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Mask secrets in response
	for i := range webhooks {
		if webhooks[i].Secret != "" {
			webhooks[i].Secret = "********"
		}
	}

	response.JSON(w, http.StatusOK, webhooks)
}

// CreateWebhook creates a new webhook for a project
func (h *WebhookHandler) CreateWebhook(w http.ResponseWriter, r *http.Request) {
	projectID, ok := GetUUIDParam(w, r, "projectId")
	if !ok {
		return
	}

	var req CreateWebhookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	// Get user ID from context
	var userID *uuid.UUID
	if uid, ok := middleware.GetUserID(r.Context()); ok {
		userID = &uid
	}

	input := domain.CreateWebhookInput{
		ProjectID: projectID,
		Name:      req.Name,
		URL:       req.URL,
		Secret:    req.Secret,
		Events:    req.Events,
		CreatedBy: userID,
	}

	webhook, err := h.webhookSvc.CreateWebhook(r.Context(), input)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Mask secret in response
	if webhook.Secret != "" {
		webhook.Secret = "********"
	}

	response.JSON(w, http.StatusCreated, webhook)
}

// GetWebhook returns a specific webhook
func (h *WebhookHandler) GetWebhook(w http.ResponseWriter, r *http.Request) {
	webhookIDStr := chi.URLParam(r, "webhookId")
	webhookID, err := uuid.Parse(webhookIDStr)
	if err != nil {
		response.ValidationError(w, "Invalid webhook ID")
		return
	}

	webhook, err := h.webhookSvc.GetWebhook(r.Context(), webhookID)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Mask secret in response
	if webhook.Secret != "" {
		webhook.Secret = "********"
	}

	response.JSON(w, http.StatusOK, webhook)
}

// UpdateWebhook updates a webhook
func (h *WebhookHandler) UpdateWebhook(w http.ResponseWriter, r *http.Request) {
	webhookIDStr := chi.URLParam(r, "webhookId")
	webhookID, err := uuid.Parse(webhookIDStr)
	if err != nil {
		response.ValidationError(w, "Invalid webhook ID")
		return
	}

	var req UpdateWebhookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.ValidationError(w, "Invalid request body")
		return
	}

	input := domain.UpdateWebhookInput{
		Name:    req.Name,
		URL:     req.URL,
		Secret:  req.Secret,
		Events:  req.Events,
		Enabled: req.Enabled,
	}

	webhook, err := h.webhookSvc.UpdateWebhook(r.Context(), webhookID, input)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Mask secret in response
	if webhook.Secret != "" {
		webhook.Secret = "********"
	}

	response.JSON(w, http.StatusOK, webhook)
}

// DeleteWebhook deletes a webhook
func (h *WebhookHandler) DeleteWebhook(w http.ResponseWriter, r *http.Request) {
	webhookIDStr := chi.URLParam(r, "webhookId")
	webhookID, err := uuid.Parse(webhookIDStr)
	if err != nil {
		response.ValidationError(w, "Invalid webhook ID")
		return
	}

	if err := h.webhookSvc.DeleteWebhook(r.Context(), webhookID); err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// ListDeliveries returns recent deliveries for a webhook
func (h *WebhookHandler) ListDeliveries(w http.ResponseWriter, r *http.Request) {
	webhookIDStr := chi.URLParam(r, "webhookId")
	webhookID, err := uuid.Parse(webhookIDStr)
	if err != nil {
		response.ValidationError(w, "Invalid webhook ID")
		return
	}

	limit := getLimit(r, 20)

	deliveries, err := h.webhookSvc.ListDeliveries(r.Context(), webhookID, limit)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, deliveries)
}

// ListEventTypes returns all available webhook event types
func (h *WebhookHandler) ListEventTypes(w http.ResponseWriter, r *http.Request) {
	events := domain.AllWebhookEvents()
	response.JSON(w, http.StatusOK, events)
}
