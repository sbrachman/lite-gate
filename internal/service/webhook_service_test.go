package service

import (
	"context"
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
