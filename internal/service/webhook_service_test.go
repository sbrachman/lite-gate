package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/testutil/mocks"
)

func TestWebhookService_CreateWebhook(t *testing.T) {
	projectID := uuid.New()
	userID := uuid.New()

	tests := []struct {
		name      string
		input     domain.CreateWebhookInput
		mockSetup func(*mocks.MockWebhookRepository)
		wantErr   bool
	}{
		{
			name: "success",
			input: domain.CreateWebhookInput{
				ProjectID: projectID,
				Name:      "Test Webhook",
				URL:       "https://example.com/webhook",
				Secret:    "secret123",
				Events:    []domain.WebhookEventType{domain.WebhookEventFlagCreated},
				CreatedBy: &userID,
			},
			mockSetup: func(m *mocks.MockWebhookRepository) {
				m.CreateFunc = func(ctx context.Context, input domain.CreateWebhookInput) (*domain.Webhook, error) {
					return &domain.Webhook{
						ID:        uuid.New(),
						ProjectID: input.ProjectID,
						Name:      input.Name,
						URL:       input.URL,
						Secret:    input.Secret,
						Events:    input.Events,
						Enabled:   true,
						CreatedBy: input.CreatedBy,
						CreatedAt: time.Now(),
						UpdatedAt: time.Now(),
					}, nil
				}
			},
			wantErr: false,
		},
		{
			name: "validation error - missing name",
			input: domain.CreateWebhookInput{
				ProjectID: projectID,
				Name:      "",
				URL:       "https://example.com/webhook",
				Events:    []domain.WebhookEventType{domain.WebhookEventFlagCreated},
			},
			mockSetup: func(m *mocks.MockWebhookRepository) {},
			wantErr:   true,
		},
		{
			name: "validation error - missing url",
			input: domain.CreateWebhookInput{
				ProjectID: projectID,
				Name:      "Test Webhook",
				URL:       "",
				Events:    []domain.WebhookEventType{domain.WebhookEventFlagCreated},
			},
			mockSetup: func(m *mocks.MockWebhookRepository) {},
			wantErr:   true,
		},
		{
			name: "validation error - missing events",
			input: domain.CreateWebhookInput{
				ProjectID: projectID,
				Name:      "Test Webhook",
				URL:       "https://example.com/webhook",
				Events:    []domain.WebhookEventType{},
			},
			mockSetup: func(m *mocks.MockWebhookRepository) {},
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mocks.MockWebhookRepository{}
			tt.mockSetup(mockRepo)

			svc := NewWebhookService(mockRepo)
			result, err := svc.CreateWebhook(context.Background(), tt.input)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if result == nil {
					t.Error("expected result but got nil")
				}
			}
		})
	}
}

func TestWebhookService_GetWebhook(t *testing.T) {
	webhookID := uuid.New()

	tests := []struct {
		name      string
		id        uuid.UUID
		mockSetup func(*mocks.MockWebhookRepository)
		wantErr   bool
	}{
		{
			name: "success",
			id:   webhookID,
			mockSetup: func(m *mocks.MockWebhookRepository) {
				m.GetByIDFunc = func(ctx context.Context, id uuid.UUID) (*domain.Webhook, error) {
					return &domain.Webhook{
						ID:      webhookID,
						Name:    "Test Webhook",
						URL:     "https://example.com/webhook",
						Enabled: true,
					}, nil
				}
			},
			wantErr: false,
		},
		{
			name: "not found",
			id:   uuid.New(),
			mockSetup: func(m *mocks.MockWebhookRepository) {
				m.GetByIDFunc = func(ctx context.Context, id uuid.UUID) (*domain.Webhook, error) {
					return nil, domain.ErrNotFound
				}
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mocks.MockWebhookRepository{}
			tt.mockSetup(mockRepo)

			svc := NewWebhookService(mockRepo)
			result, err := svc.GetWebhook(context.Background(), tt.id)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if result == nil {
					t.Error("expected result but got nil")
				}
			}
		})
	}
}

func TestWebhookService_ListWebhooks(t *testing.T) {
	projectID := uuid.New()

	tests := []struct {
		name      string
		projectID uuid.UUID
		mockSetup func(*mocks.MockWebhookRepository)
		wantCount int
		wantErr   bool
	}{
		{
			name:      "success with webhooks",
			projectID: projectID,
			mockSetup: func(m *mocks.MockWebhookRepository) {
				m.ListByProjectFunc = func(ctx context.Context, pid uuid.UUID) ([]domain.Webhook, error) {
					return []domain.Webhook{
						{ID: uuid.New(), Name: "Webhook 1"},
						{ID: uuid.New(), Name: "Webhook 2"},
					}, nil
				}
			},
			wantCount: 2,
			wantErr:   false,
		},
		{
			name:      "success with no webhooks",
			projectID: projectID,
			mockSetup: func(m *mocks.MockWebhookRepository) {
				m.ListByProjectFunc = func(ctx context.Context, pid uuid.UUID) ([]domain.Webhook, error) {
					return []domain.Webhook{}, nil
				}
			},
			wantCount: 0,
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mocks.MockWebhookRepository{}
			tt.mockSetup(mockRepo)

			svc := NewWebhookService(mockRepo)
			result, err := svc.ListWebhooks(context.Background(), tt.projectID)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if len(result) != tt.wantCount {
					t.Errorf("expected %d webhooks, got %d", tt.wantCount, len(result))
				}
			}
		})
	}
}

func TestWebhookService_UpdateWebhook(t *testing.T) {
	webhookID := uuid.New()
	newName := "Updated Webhook"

	tests := []struct {
		name      string
		id        uuid.UUID
		input     domain.UpdateWebhookInput
		mockSetup func(*mocks.MockWebhookRepository)
		wantErr   bool
	}{
		{
			name: "success",
			id:   webhookID,
			input: domain.UpdateWebhookInput{
				Name: &newName,
			},
			mockSetup: func(m *mocks.MockWebhookRepository) {
				m.UpdateFunc = func(ctx context.Context, id uuid.UUID, input domain.UpdateWebhookInput) (*domain.Webhook, error) {
					return &domain.Webhook{
						ID:      webhookID,
						Name:    *input.Name,
						Enabled: true,
					}, nil
				}
			},
			wantErr: false,
		},
		{
			name: "not found",
			id:   uuid.New(),
			input: domain.UpdateWebhookInput{
				Name: &newName,
			},
			mockSetup: func(m *mocks.MockWebhookRepository) {
				m.UpdateFunc = func(ctx context.Context, id uuid.UUID, input domain.UpdateWebhookInput) (*domain.Webhook, error) {
					return nil, domain.ErrNotFound
				}
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mocks.MockWebhookRepository{}
			tt.mockSetup(mockRepo)

			svc := NewWebhookService(mockRepo)
			result, err := svc.UpdateWebhook(context.Background(), tt.id, tt.input)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if result == nil {
					t.Error("expected result but got nil")
				}
			}
		})
	}
}

func TestWebhookService_DeleteWebhook(t *testing.T) {
	webhookID := uuid.New()

	tests := []struct {
		name      string
		id        uuid.UUID
		mockSetup func(*mocks.MockWebhookRepository)
		wantErr   bool
	}{
		{
			name: "success",
			id:   webhookID,
			mockSetup: func(m *mocks.MockWebhookRepository) {
				m.DeleteFunc = func(ctx context.Context, id uuid.UUID) error {
					return nil
				}
			},
			wantErr: false,
		},
		{
			name: "not found",
			id:   uuid.New(),
			mockSetup: func(m *mocks.MockWebhookRepository) {
				m.DeleteFunc = func(ctx context.Context, id uuid.UUID) error {
					return domain.ErrNotFound
				}
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mocks.MockWebhookRepository{}
			tt.mockSetup(mockRepo)

			svc := NewWebhookService(mockRepo)
			err := svc.DeleteWebhook(context.Background(), tt.id)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

func TestWebhookService_ListDeliveries(t *testing.T) {
	webhookID := uuid.New()

	tests := []struct {
		name      string
		webhookID uuid.UUID
		limit     int
		mockSetup func(*mocks.MockWebhookRepository)
		wantCount int
		wantErr   bool
	}{
		{
			name:      "success with deliveries",
			webhookID: webhookID,
			limit:     10,
			mockSetup: func(m *mocks.MockWebhookRepository) {
				m.ListDeliveriesFunc = func(ctx context.Context, wid uuid.UUID, limit int) ([]domain.WebhookDelivery, error) {
					return []domain.WebhookDelivery{
						{ID: uuid.New(), Success: true},
						{ID: uuid.New(), Success: false},
					}, nil
				}
			},
			wantCount: 2,
			wantErr:   false,
		},
		{
			name:      "limit enforced - negative becomes default",
			webhookID: webhookID,
			limit:     -5,
			mockSetup: func(m *mocks.MockWebhookRepository) {
				m.ListDeliveriesFunc = func(ctx context.Context, wid uuid.UUID, limit int) ([]domain.WebhookDelivery, error) {
					if limit != 20 {
						t.Errorf("expected limit 20, got %d", limit)
					}
					return []domain.WebhookDelivery{}, nil
				}
			},
			wantCount: 0,
			wantErr:   false,
		},
		{
			name:      "limit enforced - over max becomes 100",
			webhookID: webhookID,
			limit:     500,
			mockSetup: func(m *mocks.MockWebhookRepository) {
				m.ListDeliveriesFunc = func(ctx context.Context, wid uuid.UUID, limit int) ([]domain.WebhookDelivery, error) {
					if limit != 100 {
						t.Errorf("expected limit 100, got %d", limit)
					}
					return []domain.WebhookDelivery{}, nil
				}
			},
			wantCount: 0,
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mocks.MockWebhookRepository{}
			tt.mockSetup(mockRepo)

			svc := NewWebhookService(mockRepo)
			result, err := svc.ListDeliveries(context.Background(), tt.webhookID, tt.limit)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if len(result) != tt.wantCount {
					t.Errorf("expected %d deliveries, got %d", tt.wantCount, len(result))
				}
			}
		})
	}
}

func TestWebhookService_ComputeSignature(t *testing.T) {
	mockRepo := &mocks.MockWebhookRepository{}
	svc := NewWebhookService(mockRepo)

	payload := []byte(`{"event":"flag.created","data":{"id":"123"}}`)
	secret := "test-secret"

	signature := svc.computeSignature(payload, secret)

	if signature == "" {
		t.Error("expected non-empty signature")
	}

	// Verify same payload and secret produce same signature
	signature2 := svc.computeSignature(payload, secret)
	if signature != signature2 {
		t.Error("signature should be deterministic")
	}

	// Verify different secret produces different signature
	signature3 := svc.computeSignature(payload, "different-secret")
	if signature == signature3 {
		t.Error("different secret should produce different signature")
	}
}

func TestTriggerEvent_NoWebhooksSubscribed(t *testing.T) {
	projectID := uuid.New()

	mockRepo := &mocks.MockWebhookRepository{
		ListByProjectAndEventFunc: func(ctx context.Context, pid uuid.UUID, event domain.WebhookEventType) ([]domain.Webhook, error) {
			return []domain.Webhook{}, nil
		},
	}

	svc := NewWebhookService(mockRepo)
	defer svc.Close()

	// Should complete without error and not attempt to create any deliveries
	svc.TriggerEvent(context.Background(), projectID, domain.WebhookEventFlagCreated, map[string]string{"id": "123"})

	// Wait a moment to ensure no async operations occur
	time.Sleep(50 * time.Millisecond)
}

func TestDeliverWebhook_Success(t *testing.T) {
	// Setup httptest server that returns 200 OK
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	}))
	defer server.Close()

	webhookID := uuid.New()
	deliveryID := uuid.New()
	webhook := &domain.Webhook{
		ID:     webhookID,
		URL:    server.URL,
		Secret: "test-secret",
	}

	var deliveryCreated bool
	var deliveryUpdated bool
	var updateStatusCode int
	var updateSuccess bool

	mockRepo := &mocks.MockWebhookRepository{
		CreateDeliveryFunc: func(ctx context.Context, delivery *domain.WebhookDelivery) error {
			delivery.ID = deliveryID
			deliveryCreated = true
			return nil
		},
		UpdateDeliveryFunc: func(ctx context.Context, id uuid.UUID, status int, body string, success bool) error {
			if id == deliveryID {
				deliveryUpdated = true
				updateStatusCode = status
				updateSuccess = success
			}
			return nil
		},
	}

	svc := NewWebhookService(mockRepo)
	defer svc.Close()

	payload, _ := json.Marshal(domain.WebhookPayload{
		Event:     domain.WebhookEventFlagCreated,
		Timestamp: time.Now(),
		ProjectID: uuid.New(),
		Data:      map[string]string{"id": "123"},
	})

	// Deliver webhook synchronously
	svc.deliverWebhook(context.Background(), webhook, domain.WebhookEventFlagCreated, payload)

	if !deliveryCreated {
		t.Error("expected delivery to be created")
	}
	if !deliveryUpdated {
		t.Error("expected delivery to be updated")
	}
	if updateStatusCode != 200 {
		t.Errorf("expected status 200, got %d", updateStatusCode)
	}
	if !updateSuccess {
		t.Error("expected success to be true")
	}
}

func TestDeliverWebhook_RetryOn5xx(t *testing.T) {
	var attemptCount int32

	// Setup server that fails twice with 503, then succeeds
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := atomic.AddInt32(&attemptCount, 1)
		if count <= 2 {
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte("service unavailable"))
		} else {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("success"))
		}
	}))
	defer server.Close()

	webhookID := uuid.New()
	deliveryID := uuid.New()
	webhook := &domain.Webhook{
		ID:  webhookID,
		URL: server.URL,
	}

	var updateCount int
	var finalSuccess bool
	var finalStatusCode int

	mockRepo := &mocks.MockWebhookRepository{
		CreateDeliveryFunc: func(ctx context.Context, delivery *domain.WebhookDelivery) error {
			delivery.ID = deliveryID
			return nil
		},
		UpdateDeliveryFunc: func(ctx context.Context, id uuid.UUID, status int, body string, success bool) error {
			updateCount++
			finalSuccess = success
			finalStatusCode = status
			return nil
		},
	}

	svc := NewWebhookService(mockRepo)
	defer svc.Close()

	payload, _ := json.Marshal(domain.WebhookPayload{
		Event:     domain.WebhookEventFlagCreated,
		Timestamp: time.Now(),
		ProjectID: uuid.New(),
		Data:      map[string]string{"id": "123"},
	})

	// Deliver webhook - this will retry
	svc.deliverWebhook(context.Background(), webhook, domain.WebhookEventFlagCreated, payload)

	// Verify it retried and eventually succeeded
	if atomic.LoadInt32(&attemptCount) != 3 {
		t.Errorf("expected 3 attempts, got %d", attemptCount)
	}
	if !finalSuccess {
		t.Error("expected final delivery to succeed")
	}
	if finalStatusCode != 200 {
		t.Errorf("expected final status 200, got %d", finalStatusCode)
	}
	if updateCount < 3 {
		t.Errorf("expected at least 3 update calls, got %d", updateCount)
	}
}

func TestDeliverWebhook_NoRetryOn4xx(t *testing.T) {
	var attemptCount int32

	// Setup server that returns 400 Bad Request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&attemptCount, 1)
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("bad request"))
	}))
	defer server.Close()

	webhookID := uuid.New()
	deliveryID := uuid.New()
	webhook := &domain.Webhook{
		ID:  webhookID,
		URL: server.URL,
	}

	var finalSuccess bool
	var finalStatusCode int

	mockRepo := &mocks.MockWebhookRepository{
		CreateDeliveryFunc: func(ctx context.Context, delivery *domain.WebhookDelivery) error {
			delivery.ID = deliveryID
			return nil
		},
		UpdateDeliveryFunc: func(ctx context.Context, id uuid.UUID, status int, body string, success bool) error {
			finalSuccess = success
			finalStatusCode = status
			return nil
		},
	}

	svc := NewWebhookService(mockRepo)
	defer svc.Close()

	payload, _ := json.Marshal(domain.WebhookPayload{
		Event:     domain.WebhookEventFlagCreated,
		Timestamp: time.Now(),
		ProjectID: uuid.New(),
		Data:      map[string]string{"id": "123"},
	})

	// Deliver webhook - should NOT retry on 4xx
	svc.deliverWebhook(context.Background(), webhook, domain.WebhookEventFlagCreated, payload)

	// Verify it only attempted once
	if atomic.LoadInt32(&attemptCount) != 1 {
		t.Errorf("expected only 1 attempt for 4xx error, got %d", attemptCount)
	}
	if finalSuccess {
		t.Error("expected final delivery to fail")
	}
	if finalStatusCode != 400 {
		t.Errorf("expected final status 400, got %d", finalStatusCode)
	}
}

func TestDeliverWebhook_HMACSignature(t *testing.T) {
	var receivedSignature string
	var receivedBody []byte

	// Setup server that captures the signature header
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedSignature = r.Header.Get("X-LiteGate-Signature")
		receivedBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	webhookID := uuid.New()
	deliveryID := uuid.New()
	secret := "test-secret-key"
	webhook := &domain.Webhook{
		ID:     webhookID,
		URL:    server.URL,
		Secret: secret,
	}

	mockRepo := &mocks.MockWebhookRepository{
		CreateDeliveryFunc: func(ctx context.Context, delivery *domain.WebhookDelivery) error {
			delivery.ID = deliveryID
			return nil
		},
		UpdateDeliveryFunc: func(ctx context.Context, id uuid.UUID, status int, body string, success bool) error {
			return nil
		},
	}

	svc := NewWebhookService(mockRepo)
	defer svc.Close()

	payload, _ := json.Marshal(domain.WebhookPayload{
		Event:     domain.WebhookEventFlagCreated,
		Timestamp: time.Now(),
		ProjectID: uuid.New(),
		Data:      map[string]string{"id": "123"},
	})

	// Deliver webhook
	svc.deliverWebhook(context.Background(), webhook, domain.WebhookEventFlagCreated, payload)

	// Verify signature was sent
	if receivedSignature == "" {
		t.Error("expected X-LiteGate-Signature header to be set")
	}

	// Verify signature format
	if len(receivedSignature) < 8 || receivedSignature[:7] != "sha256=" {
		t.Errorf("expected signature to start with 'sha256=', got: %s", receivedSignature)
	}

	// Verify signature is correct
	expectedSignature := computeHMAC(receivedBody, secret)
	if receivedSignature != "sha256="+expectedSignature {
		t.Errorf("signature mismatch: expected %s, got %s", expectedSignature, receivedSignature)
	}
}

func TestWorkerPool_BackpressureLogging(t *testing.T) {
	projectID := uuid.New()

	// Create many webhooks to overflow the queue
	webhooks := make([]domain.Webhook, 1100) // More than webhookQueueSize (1000)
	for i := range webhooks {
		webhooks[i] = domain.Webhook{
			ID:        uuid.New(),
			URL:       "http://example.com/webhook",
			Enabled:   true,
			ProjectID: projectID,
		}
	}

	var deliveryCreateCount int32

	mockRepo := &mocks.MockWebhookRepository{
		ListByProjectAndEventFunc: func(ctx context.Context, pid uuid.UUID, event domain.WebhookEventType) ([]domain.Webhook, error) {
			return webhooks, nil
		},
		CreateDeliveryFunc: func(ctx context.Context, delivery *domain.WebhookDelivery) error {
			atomic.AddInt32(&deliveryCreateCount, 1)
			delivery.ID = uuid.New()
			// Slow down delivery creation to cause queue buildup
			time.Sleep(5 * time.Millisecond)
			return nil
		},
		UpdateDeliveryFunc: func(ctx context.Context, id uuid.UUID, status int, body string, success bool) error {
			return nil
		},
	}

	svc := NewWebhookService(mockRepo)

	// Trigger event with many webhooks
	svc.TriggerEvent(context.Background(), projectID, domain.WebhookEventFlagCreated, map[string]string{"test": "data"})

	// Give some time for processing
	time.Sleep(100 * time.Millisecond)

	// Close and wait for workers to drain
	svc.Close()

	// We expect some deliveries to be dropped due to queue overflow
	// The exact number depends on timing, but it should be less than the total
	createdCount := atomic.LoadInt32(&deliveryCreateCount)
	if createdCount >= 1100 {
		t.Logf("Warning: Expected some deliveries to be dropped, but all %d were created", createdCount)
	}
	if createdCount == 0 {
		t.Error("Expected at least some deliveries to be created")
	}

	t.Logf("Created %d deliveries out of 1100 webhooks (some dropped due to queue overflow)", createdCount)
}

func TestRetryDelay(t *testing.T) {
	tests := []struct {
		name           string
		attempt        int
		minExpected    time.Duration
		maxExpected    time.Duration
		shouldHitMax   bool
	}{
		{
			name:        "first retry",
			attempt:     1,
			minExpected: 3750 * time.Millisecond,  // 5s * 0.75 (25% jitter down)
			maxExpected: 6250 * time.Millisecond,  // 5s * 1.25 (25% jitter up)
		},
		{
			name:        "second retry",
			attempt:     2,
			minExpected: 7500 * time.Millisecond,  // 10s * 0.75
			maxExpected: 12500 * time.Millisecond, // 10s * 1.25
		},
		{
			name:        "third retry",
			attempt:     3,
			minExpected: 15000 * time.Millisecond, // 20s * 0.75
			maxExpected: 25000 * time.Millisecond, // 20s * 1.25
		},
		{
			name:         "should hit max delay",
			attempt:      10,
			minExpected:  45000 * time.Millisecond, // 60s * 0.75
			maxExpected:  75000 * time.Millisecond, // 60s * 1.25
			shouldHitMax: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Run multiple times to account for jitter variation
			for i := 0; i < 10; i++ {
				delay := retryDelay(tt.attempt)

				if delay < tt.minExpected {
					t.Errorf("delay %v is less than minimum expected %v", delay, tt.minExpected)
				}
				if delay > tt.maxExpected {
					t.Errorf("delay %v is greater than maximum expected %v", delay, tt.maxExpected)
				}
			}
		})
	}
}

// Helper function to compute HMAC-SHA256 signature
func computeHMAC(payload []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}
