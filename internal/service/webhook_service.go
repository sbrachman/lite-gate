package service

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/config"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/logger"
	"github.com/litegate/lite-gate/internal/repository"
)

// WebhookService handles webhook operations
type WebhookService struct {
	webhookRepo  repository.WebhookRepository
	httpClient   *http.Client
	isProduction bool
}

// NewWebhookService creates a new webhook service
func NewWebhookService(webhookRepo repository.WebhookRepository) *WebhookService {
	return &WebhookService{
		webhookRepo:  webhookRepo,
		isProduction: false, // Default to false for backward compatibility
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// NewWebhookServiceWithConfig creates a webhook service with configuration
func NewWebhookServiceWithConfig(webhookRepo repository.WebhookRepository, isProduction bool) *WebhookService {
	return &WebhookService{
		webhookRepo:  webhookRepo,
		isProduction: isProduction,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// CreateWebhook creates a new webhook
func (s *WebhookService) CreateWebhook(ctx context.Context, input domain.CreateWebhookInput) (*domain.Webhook, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}

	// Validate URL for SSRF prevention
	if err := config.ValidateWebhookURL(input.URL, s.isProduction); err != nil {
		return nil, domain.NewValidationError(err.Error())
	}

	webhook, err := s.webhookRepo.Create(ctx, input)
	if err != nil {
		logger.ErrorContext(ctx, "Failed to create webhook",
			"error", err,
			"projectId", input.ProjectID,
		)
		return nil, err
	}

	logger.InfoContext(ctx, "Created webhook",
		"webhookId", webhook.ID,
		"projectId", webhook.ProjectID,
		"name", webhook.Name,
	)

	return webhook, nil
}

// GetWebhook returns a webhook by ID
func (s *WebhookService) GetWebhook(ctx context.Context, id uuid.UUID) (*domain.Webhook, error) {
	return s.webhookRepo.GetByID(ctx, id)
}

// ListWebhooks returns webhooks for a project
func (s *WebhookService) ListWebhooks(ctx context.Context, projectID uuid.UUID) ([]domain.Webhook, error) {
	return s.webhookRepo.ListByProject(ctx, projectID)
}

// UpdateWebhook updates a webhook
func (s *WebhookService) UpdateWebhook(ctx context.Context, id uuid.UUID, input domain.UpdateWebhookInput) (*domain.Webhook, error) {
	webhook, err := s.webhookRepo.Update(ctx, id, input)
	if err != nil {
		return nil, err
	}

	logger.InfoContext(ctx, "Updated webhook",
		"webhookId", id,
	)

	return webhook, nil
}

// DeleteWebhook deletes a webhook
func (s *WebhookService) DeleteWebhook(ctx context.Context, id uuid.UUID) error {
	err := s.webhookRepo.Delete(ctx, id)
	if err != nil {
		return err
	}

	logger.InfoContext(ctx, "Deleted webhook", "webhookId", id)
	return nil
}

// ListDeliveries returns recent deliveries for a webhook
func (s *WebhookService) ListDeliveries(ctx context.Context, webhookID uuid.UUID, limit int) ([]domain.WebhookDelivery, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	return s.webhookRepo.ListDeliveries(ctx, webhookID, limit)
}

// TriggerEvent triggers a webhook event for a project
func (s *WebhookService) TriggerEvent(ctx context.Context, projectID uuid.UUID, event domain.WebhookEventType, data interface{}) {
	// Find webhooks subscribed to this event
	webhooks, err := s.webhookRepo.ListByProjectAndEvent(ctx, projectID, event)
	if err != nil {
		logger.ErrorContext(ctx, "Failed to get webhooks for event",
			"error", err,
			"projectId", projectID,
			"event", event,
		)
		return
	}

	if len(webhooks) == 0 {
		return
	}

	payload := domain.WebhookPayload{
		Event:     event,
		Timestamp: time.Now(),
		ProjectID: projectID,
		Data:      data,
	}

	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		logger.ErrorContext(ctx, "Failed to marshal webhook payload",
			"error", err,
			"event", event,
		)
		return
	}

	// Send to all subscribed webhooks
	for _, webhook := range webhooks {
		go s.deliverWebhook(ctx, &webhook, event, payloadJSON)
	}
}

func (s *WebhookService) deliverWebhook(ctx context.Context, webhook *domain.Webhook, event domain.WebhookEventType, payload []byte) {
	// Create delivery record
	delivery := &domain.WebhookDelivery{
		WebhookID: webhook.ID,
		EventType: event,
		Payload:   payload,
		Success:   false,
		Attempts:  1,
	}

	if err := s.webhookRepo.CreateDelivery(ctx, delivery); err != nil {
		logger.ErrorContext(ctx, "Failed to create delivery record",
			"error", err,
			"webhookId", webhook.ID,
		)
		return
	}

	// Make HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", webhook.URL, bytes.NewReader(payload))
	if err != nil {
		s.updateDeliveryFailed(ctx, delivery.ID, 0, err.Error())
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-LiteGate-Event", string(event))
	req.Header.Set("X-LiteGate-Delivery", delivery.ID.String())

	// Add HMAC signature if secret is configured
	if webhook.Secret != "" {
		signature := s.computeSignature(payload, webhook.Secret)
		req.Header.Set("X-LiteGate-Signature", "sha256="+signature)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		logger.ErrorContext(ctx, "Webhook delivery failed",
			"error", err,
			"webhookId", webhook.ID,
			"url", webhook.URL,
		)
		s.updateDeliveryFailed(ctx, delivery.ID, 0, err.Error())
		return
	}
	defer resp.Body.Close()

	// Read limited response body
	buf := make([]byte, 1024)
	n, _ := resp.Body.Read(buf)
	responseBody := string(buf[:n])

	success := resp.StatusCode >= 200 && resp.StatusCode < 300

	if err := s.webhookRepo.UpdateDelivery(ctx, delivery.ID, resp.StatusCode, responseBody, success); err != nil {
		logger.ErrorContext(ctx, "Failed to update delivery record",
			"error", err,
			"deliveryId", delivery.ID,
		)
	}

	if success {
		logger.InfoContext(ctx, "Webhook delivered successfully",
			"webhookId", webhook.ID,
			"event", event,
			"status", resp.StatusCode,
		)
	} else {
		logger.ErrorContext(ctx, "Webhook delivery returned error status",
			"webhookId", webhook.ID,
			"event", event,
			"status", resp.StatusCode,
		)
	}
}

func (s *WebhookService) updateDeliveryFailed(ctx context.Context, deliveryID uuid.UUID, status int, body string) {
	if err := s.webhookRepo.UpdateDelivery(ctx, deliveryID, status, body, false); err != nil {
		logger.ErrorContext(ctx, "Failed to update delivery as failed",
			"error", err,
			"deliveryId", deliveryID,
		)
	}
}

func (s *WebhookService) computeSignature(payload []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}
