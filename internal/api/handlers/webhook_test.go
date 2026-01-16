package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/service"
	"github.com/litegate/lite-gate/testutil/mocks"
	"github.com/stretchr/testify/assert"
)

func TestWebhookHandler_ListWebhooks(t *testing.T) {
	projectID := uuid.New()
	webhooks := []domain.Webhook{
		{
			ID:        uuid.New(),
			ProjectID: projectID,
			Name:      "Test Webhook",
			URL:       "https://example.com/webhook",
			Secret:    "secret-key",
			Events:    []domain.WebhookEventType{domain.WebhookEventFlagCreated},
			Enabled:   true,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	repo := &mocks.MockWebhookRepository{
		ListByProjectFunc: func(ctx context.Context, pID uuid.UUID) ([]domain.Webhook, error) {
			assert.Equal(t, projectID, pID)
			return webhooks, nil
		},
	}
	svc := service.NewWebhookService(repo)
	handler := NewWebhookHandler(svc)

	req := httptest.NewRequest("GET", "/projects/"+projectID.String()+"/webhooks", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("projectId", projectID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.ListWebhooks(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result []domain.Webhook
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Len(t, result, 1)
	// Secret should be masked
	assert.Equal(t, "********", result[0].Secret)
	assert.Equal(t, "Test Webhook", result[0].Name)
}

func TestWebhookHandler_ListWebhooks_InvalidProjectID(t *testing.T) {
	repo := &mocks.MockWebhookRepository{}
	svc := service.NewWebhookService(repo)
	handler := NewWebhookHandler(svc)

	req := httptest.NewRequest("GET", "/projects/invalid-uuid/webhooks", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("projectId", "invalid-uuid")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.ListWebhooks(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestWebhookHandler_CreateWebhook(t *testing.T) {
	projectID := uuid.New()
	webhookID := uuid.New()

	repo := &mocks.MockWebhookRepository{
		CreateFunc: func(ctx context.Context, input domain.CreateWebhookInput) (*domain.Webhook, error) {
			return &domain.Webhook{
				ID:        webhookID,
				ProjectID: input.ProjectID,
				Name:      input.Name,
				URL:       input.URL,
				Secret:    input.Secret,
				Events:    input.Events,
				Enabled:   true,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil
		},
	}
	svc := service.NewWebhookService(repo)
	handler := NewWebhookHandler(svc)

	body := CreateWebhookRequest{
		Name:   "My Webhook",
		URL:    "https://example.com/hook",
		Secret: "my-secret",
		Events: []domain.WebhookEventType{domain.WebhookEventFlagCreated, domain.WebhookEventFlagToggled},
	}
	bodyJSON, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/projects/"+projectID.String()+"/webhooks", bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("projectId", projectID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.CreateWebhook(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var result domain.Webhook
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, webhookID, result.ID)
	assert.Equal(t, "My Webhook", result.Name)
	assert.Equal(t, "********", result.Secret) // Secret should be masked
	assert.True(t, result.Enabled)
}

func TestWebhookHandler_CreateWebhook_ValidationError(t *testing.T) {
	projectID := uuid.New()

	repo := &mocks.MockWebhookRepository{
		CreateFunc: func(ctx context.Context, input domain.CreateWebhookInput) (*domain.Webhook, error) {
			return nil, domain.ErrNameRequired
		},
	}
	svc := service.NewWebhookService(repo)
	handler := NewWebhookHandler(svc)

	body := CreateWebhookRequest{
		Name: "", // Empty name should fail validation
		URL:  "https://example.com/hook",
	}
	bodyJSON, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/projects/"+projectID.String()+"/webhooks", bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("projectId", projectID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.CreateWebhook(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestWebhookHandler_GetWebhook(t *testing.T) {
	webhookID := uuid.New()
	projectID := uuid.New()

	repo := &mocks.MockWebhookRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Webhook, error) {
			return &domain.Webhook{
				ID:        webhookID,
				ProjectID: projectID,
				Name:      "Test Webhook",
				URL:       "https://example.com/webhook",
				Secret:    "secret-key",
				Events:    []domain.WebhookEventType{domain.WebhookEventFlagCreated},
				Enabled:   true,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil
		},
	}
	svc := service.NewWebhookService(repo)
	handler := NewWebhookHandler(svc)

	req := httptest.NewRequest("GET", "/webhooks/"+webhookID.String(), nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("webhookId", webhookID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.GetWebhook(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result domain.Webhook
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, webhookID, result.ID)
	assert.Equal(t, "********", result.Secret) // Secret should be masked
}

func TestWebhookHandler_GetWebhook_NotFound(t *testing.T) {
	webhookID := uuid.New()

	repo := &mocks.MockWebhookRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Webhook, error) {
			return nil, domain.ErrNotFound
		},
	}
	svc := service.NewWebhookService(repo)
	handler := NewWebhookHandler(svc)

	req := httptest.NewRequest("GET", "/webhooks/"+webhookID.String(), nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("webhookId", webhookID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.GetWebhook(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestWebhookHandler_GetWebhook_InvalidID(t *testing.T) {
	repo := &mocks.MockWebhookRepository{}
	svc := service.NewWebhookService(repo)
	handler := NewWebhookHandler(svc)

	req := httptest.NewRequest("GET", "/webhooks/invalid-uuid", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("webhookId", "invalid-uuid")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.GetWebhook(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestWebhookHandler_UpdateWebhook(t *testing.T) {
	webhookID := uuid.New()
	projectID := uuid.New()

	repo := &mocks.MockWebhookRepository{
		UpdateFunc: func(ctx context.Context, id uuid.UUID, input domain.UpdateWebhookInput) (*domain.Webhook, error) {
			assert.Equal(t, webhookID, id)
			return &domain.Webhook{
				ID:        webhookID,
				ProjectID: projectID,
				Name:      *input.Name,
				URL:       "https://example.com/webhook",
				Secret:    "secret-key",
				Events:    []domain.WebhookEventType{domain.WebhookEventFlagCreated},
				Enabled:   *input.Enabled,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil
		},
	}
	svc := service.NewWebhookService(repo)
	handler := NewWebhookHandler(svc)

	newName := "Updated Webhook"
	enabled := false
	body := UpdateWebhookRequest{
		Name:    &newName,
		Enabled: &enabled,
	}
	bodyJSON, _ := json.Marshal(body)

	req := httptest.NewRequest("PUT", "/webhooks/"+webhookID.String(), bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("webhookId", webhookID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.UpdateWebhook(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result domain.Webhook
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, "Updated Webhook", result.Name)
	assert.False(t, result.Enabled)
	assert.Equal(t, "********", result.Secret) // Secret should be masked
}

func TestWebhookHandler_UpdateWebhook_InvalidJSON(t *testing.T) {
	webhookID := uuid.New()

	repo := &mocks.MockWebhookRepository{}
	svc := service.NewWebhookService(repo)
	handler := NewWebhookHandler(svc)

	req := httptest.NewRequest("PUT", "/webhooks/"+webhookID.String(), bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("webhookId", webhookID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.UpdateWebhook(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestWebhookHandler_DeleteWebhook(t *testing.T) {
	webhookID := uuid.New()
	deleteCalled := false

	repo := &mocks.MockWebhookRepository{
		DeleteFunc: func(ctx context.Context, id uuid.UUID) error {
			assert.Equal(t, webhookID, id)
			deleteCalled = true
			return nil
		},
	}
	svc := service.NewWebhookService(repo)
	handler := NewWebhookHandler(svc)

	req := httptest.NewRequest("DELETE", "/webhooks/"+webhookID.String(), nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("webhookId", webhookID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.DeleteWebhook(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.True(t, deleteCalled)

	var result map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, "deleted", result["status"])
}

func TestWebhookHandler_DeleteWebhook_NotFound(t *testing.T) {
	webhookID := uuid.New()

	repo := &mocks.MockWebhookRepository{
		DeleteFunc: func(ctx context.Context, id uuid.UUID) error {
			return domain.ErrNotFound
		},
	}
	svc := service.NewWebhookService(repo)
	handler := NewWebhookHandler(svc)

	req := httptest.NewRequest("DELETE", "/webhooks/"+webhookID.String(), nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("webhookId", webhookID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.DeleteWebhook(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestWebhookHandler_ListDeliveries(t *testing.T) {
	webhookID := uuid.New()
	deliveries := []domain.WebhookDelivery{
		{
			ID:             uuid.New(),
			WebhookID:      webhookID,
			EventType:      domain.WebhookEventFlagCreated,
			Payload:        []byte(`{"event":"flag.created"}`),
			ResponseStatus: intPtr(200),
			Success:        true,
			Attempts:       1,
			CreatedAt:      time.Now(),
		},
		{
			ID:             uuid.New(),
			WebhookID:      webhookID,
			EventType:      domain.WebhookEventFlagToggled,
			Payload:        []byte(`{"event":"flag.toggled"}`),
			ResponseStatus: intPtr(500),
			Success:        false,
			Attempts:       3,
			CreatedAt:      time.Now().Add(-time.Hour),
		},
	}

	repo := &mocks.MockWebhookRepository{
		ListDeliveriesFunc: func(ctx context.Context, wID uuid.UUID, limit int) ([]domain.WebhookDelivery, error) {
			assert.Equal(t, webhookID, wID)
			assert.Equal(t, 20, limit) // Default limit
			return deliveries, nil
		},
	}
	svc := service.NewWebhookService(repo)
	handler := NewWebhookHandler(svc)

	req := httptest.NewRequest("GET", "/webhooks/"+webhookID.String()+"/deliveries", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("webhookId", webhookID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.ListDeliveries(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result []domain.WebhookDelivery
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Len(t, result, 2)
}

func TestWebhookHandler_ListDeliveries_WithLimit(t *testing.T) {
	webhookID := uuid.New()

	repo := &mocks.MockWebhookRepository{
		ListDeliveriesFunc: func(ctx context.Context, wID uuid.UUID, limit int) ([]domain.WebhookDelivery, error) {
			assert.Equal(t, 5, limit)
			return []domain.WebhookDelivery{}, nil
		},
	}
	svc := service.NewWebhookService(repo)
	handler := NewWebhookHandler(svc)

	req := httptest.NewRequest("GET", "/webhooks/"+webhookID.String()+"/deliveries?limit=5", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("webhookId", webhookID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.ListDeliveries(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestWebhookHandler_ListEventTypes(t *testing.T) {
	repo := &mocks.MockWebhookRepository{}
	svc := service.NewWebhookService(repo)
	handler := NewWebhookHandler(svc)

	req := httptest.NewRequest("GET", "/webhooks/events", nil)
	w := httptest.NewRecorder()
	handler.ListEventTypes(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result []domain.WebhookEventType
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.NotEmpty(t, result)
	// Should include common events
	assert.Contains(t, result, domain.WebhookEventFlagCreated)
	assert.Contains(t, result, domain.WebhookEventFlagToggled)
}

// intPtr returns a pointer to an int value
func intPtr(i int) *int {
	return &i
}
