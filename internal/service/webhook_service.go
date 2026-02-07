package service

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"math"
	"math/rand"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/config"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/logger"
	"github.com/litegate/lite-gate/internal/repository"
)

const (
	maxWebhookRetries     = 3
	webhookRetryBaseDelay = 5 * time.Second
	webhookRetryMaxDelay  = 60 * time.Second
	webhookWorkerCount    = 10
	webhookQueueSize      = 1000
)

// deliveryJob is a unit of work for the worker pool.
type deliveryJob struct {
	ctx     context.Context
	webhook *domain.Webhook
	event   domain.WebhookEventType
	payload []byte
}

// WebhookService handles webhook operations
type WebhookService struct {
	webhookRepo  repository.WebhookRepository
	httpClient   *http.Client
	isProduction bool

	deliveryChan chan deliveryJob
	wg           sync.WaitGroup
}

// NewWebhookService creates a new webhook service
func NewWebhookService(webhookRepo repository.WebhookRepository) *WebhookService {
	s := &WebhookService{
		webhookRepo:  webhookRepo,
		isProduction: false,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		deliveryChan: make(chan deliveryJob, webhookQueueSize),
	}
	s.startWorkers(webhookWorkerCount)
	return s
}

// NewWebhookServiceWithConfig creates a webhook service with configuration
func NewWebhookServiceWithConfig(webhookRepo repository.WebhookRepository, isProduction bool) *WebhookService {
	s := &WebhookService{
		webhookRepo:  webhookRepo,
		isProduction: isProduction,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		deliveryChan: make(chan deliveryJob, webhookQueueSize),
	}
	s.startWorkers(webhookWorkerCount)
	return s
}

func (s *WebhookService) startWorkers(n int) {
	for i := 0; i < n; i++ {
		s.wg.Add(1)
		go s.worker()
	}
}

func (s *WebhookService) worker() {
	defer s.wg.Done()
	for job := range s.deliveryChan {
		s.deliverWebhook(job.ctx, job.webhook, job.event, job.payload)
	}
}

// Close drains the worker pool gracefully.
func (s *WebhookService) Close() {
	close(s.deliveryChan)
	s.wg.Wait()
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

	// Dispatch to worker pool
	for _, webhook := range webhooks {
		wh := webhook // capture loop variable
		job := deliveryJob{
			ctx:     context.WithoutCancel(ctx),
			webhook: &wh,
			event:   event,
			payload: payloadJSON,
		}
		select {
		case s.deliveryChan <- job:
		default:
			logger.Error("Webhook delivery queue full, dropping delivery",
				"webhookId", wh.ID,
				"event", event,
			)
		}
	}
}

func (s *WebhookService) deliverWebhook(ctx context.Context, webhook *domain.Webhook, event domain.WebhookEventType, payload []byte) {
	// Create delivery record with Attempts: 0 (UpdateDelivery SQL does attempts + 1)
	delivery := &domain.WebhookDelivery{
		WebhookID: webhook.ID,
		EventType: event,
		Payload:   payload,
		Success:   false,
		Attempts:  0,
	}

	if err := s.webhookRepo.CreateDelivery(ctx, delivery); err != nil {
		logger.ErrorContext(ctx, "Failed to create delivery record",
			"error", err,
			"webhookId", webhook.ID,
		)
		return
	}

	// Retry loop with exponential backoff
	for attempt := 0; attempt <= maxWebhookRetries; attempt++ {
		if attempt > 0 {
			delay := retryDelay(attempt)
			logger.Info("Retrying webhook delivery",
				"webhookId", webhook.ID,
				"deliveryId", delivery.ID,
				"attempt", attempt+1,
				"delay", delay,
			)
			time.Sleep(delay)
		}

		statusCode, body, err := s.attemptDelivery(ctx, webhook, event, delivery, payload)

		if err != nil {
			// Network error — retry
			logger.ErrorContext(ctx, "Webhook delivery failed",
				"error", err,
				"webhookId", webhook.ID,
				"url", webhook.URL,
				"attempt", attempt+1,
			)
			s.updateDeliveryFailed(ctx, delivery.ID, 0, err.Error())
			continue
		}

		success := statusCode >= 200 && statusCode < 300

		if err := s.webhookRepo.UpdateDelivery(ctx, delivery.ID, statusCode, body, success); err != nil {
			logger.ErrorContext(ctx, "Failed to update delivery record",
				"error", err,
				"deliveryId", delivery.ID,
			)
		}

		if success {
			logger.InfoContext(ctx, "Webhook delivered successfully",
				"webhookId", webhook.ID,
				"event", event,
				"status", statusCode,
				"attempt", attempt+1,
			)
			return
		}

		// 4xx — do not retry (client error, retrying won't help)
		if statusCode >= 400 && statusCode < 500 {
			logger.ErrorContext(ctx, "Webhook delivery returned client error, not retrying",
				"webhookId", webhook.ID,
				"event", event,
				"status", statusCode,
			)
			return
		}

		// 5xx — retry
		logger.ErrorContext(ctx, "Webhook delivery returned server error",
			"webhookId", webhook.ID,
			"event", event,
			"status", statusCode,
			"attempt", attempt+1,
		)
	}

	logger.ErrorContext(ctx, "Webhook delivery exhausted all retries",
		"webhookId", webhook.ID,
		"event", event,
		"attempts", maxWebhookRetries+1,
	)
}

// attemptDelivery makes a single HTTP request to the webhook URL.
// Returns (statusCode, responseBody, error). A non-nil error means a network failure.
func (s *WebhookService) attemptDelivery(ctx context.Context, webhook *domain.Webhook, event domain.WebhookEventType, delivery *domain.WebhookDelivery, payload []byte) (int, string, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", webhook.URL, bytes.NewReader(payload))
	if err != nil {
		return 0, err.Error(), err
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
		return 0, err.Error(), err
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
	return resp.StatusCode, string(bodyBytes), nil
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

// retryDelay returns an exponential backoff duration with jitter.
func retryDelay(attempt int) time.Duration {
	base := float64(webhookRetryBaseDelay)
	delay := base * math.Pow(2, float64(attempt-1))
	if delay > float64(webhookRetryMaxDelay) {
		delay = float64(webhookRetryMaxDelay)
	}
	// Add jitter: ±25%
	jitter := delay * 0.25 * (rand.Float64()*2 - 1)
	return time.Duration(delay + jitter)
}
