package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/litegate/lite-gate/internal/domain"
)

// WebhookRepository implements repository.WebhookRepository
type WebhookRepository struct {
	db *DB
}

// NewWebhookRepository creates a new webhook repository
func NewWebhookRepository(db *DB) *WebhookRepository {
	return &WebhookRepository{db: db}
}

// Create creates a new webhook
func (r *WebhookRepository) Create(ctx context.Context, input domain.CreateWebhookInput) (*domain.Webhook, error) {
	query := `
		INSERT INTO webhooks (project_id, name, url, secret, events, created_by)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, project_id, name, url, secret, events, enabled, created_by, created_at, updated_at
	`

	var webhook domain.Webhook
	err := r.db.Pool.QueryRow(ctx, query,
		input.ProjectID,
		input.Name,
		input.URL,
		input.Secret,
		input.Events,
		input.CreatedBy,
	).Scan(
		&webhook.ID,
		&webhook.ProjectID,
		&webhook.Name,
		&webhook.URL,
		&webhook.Secret,
		&webhook.Events,
		&webhook.Enabled,
		&webhook.CreatedBy,
		&webhook.CreatedAt,
		&webhook.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &webhook, nil
}

// GetByID retrieves a webhook by ID
func (r *WebhookRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Webhook, error) {
	query := `
		SELECT id, project_id, name, url, secret, events, enabled, created_by, created_at, updated_at
		FROM webhooks
		WHERE id = $1
	`

	var webhook domain.Webhook
	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&webhook.ID,
		&webhook.ProjectID,
		&webhook.Name,
		&webhook.URL,
		&webhook.Secret,
		&webhook.Events,
		&webhook.Enabled,
		&webhook.CreatedBy,
		&webhook.CreatedAt,
		&webhook.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	return &webhook, nil
}

// ListByProject returns all webhooks for a project
func (r *WebhookRepository) ListByProject(ctx context.Context, projectID uuid.UUID) ([]domain.Webhook, error) {
	query := `
		SELECT id, project_id, name, url, secret, events, enabled, created_by, created_at, updated_at
		FROM webhooks
		WHERE project_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Pool.Query(ctx, query, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var webhooks []domain.Webhook
	for rows.Next() {
		var webhook domain.Webhook
		err := rows.Scan(
			&webhook.ID,
			&webhook.ProjectID,
			&webhook.Name,
			&webhook.URL,
			&webhook.Secret,
			&webhook.Events,
			&webhook.Enabled,
			&webhook.CreatedBy,
			&webhook.CreatedAt,
			&webhook.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		webhooks = append(webhooks, webhook)
	}

	return webhooks, nil
}

// ListByProjectAndEvent returns enabled webhooks for a project that subscribe to a specific event
func (r *WebhookRepository) ListByProjectAndEvent(ctx context.Context, projectID uuid.UUID, event domain.WebhookEventType) ([]domain.Webhook, error) {
	query := `
		SELECT id, project_id, name, url, secret, events, enabled, created_by, created_at, updated_at
		FROM webhooks
		WHERE project_id = $1 AND enabled = true AND $2 = ANY(events)
	`

	rows, err := r.db.Pool.Query(ctx, query, projectID, event)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var webhooks []domain.Webhook
	for rows.Next() {
		var webhook domain.Webhook
		err := rows.Scan(
			&webhook.ID,
			&webhook.ProjectID,
			&webhook.Name,
			&webhook.URL,
			&webhook.Secret,
			&webhook.Events,
			&webhook.Enabled,
			&webhook.CreatedBy,
			&webhook.CreatedAt,
			&webhook.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		webhooks = append(webhooks, webhook)
	}

	return webhooks, nil
}

// Update updates a webhook
func (r *WebhookRepository) Update(ctx context.Context, id uuid.UUID, input domain.UpdateWebhookInput) (*domain.Webhook, error) {
	// Build dynamic update query
	query := `
		UPDATE webhooks
		SET updated_at = NOW()
	`
	args := []interface{}{}
	argIdx := 1

	if input.Name != nil {
		query += `, name = $` + string(rune('0'+argIdx))
		args = append(args, *input.Name)
		argIdx++
	}
	if input.URL != nil {
		query += `, url = $` + string(rune('0'+argIdx))
		args = append(args, *input.URL)
		argIdx++
	}
	if input.Secret != nil {
		query += `, secret = $` + string(rune('0'+argIdx))
		args = append(args, *input.Secret)
		argIdx++
	}
	if len(input.Events) > 0 {
		query += `, events = $` + string(rune('0'+argIdx))
		args = append(args, input.Events)
		argIdx++
	}
	if input.Enabled != nil {
		query += `, enabled = $` + string(rune('0'+argIdx))
		args = append(args, *input.Enabled)
		argIdx++
	}

	query += ` WHERE id = $` + string(rune('0'+argIdx))
	args = append(args, id)

	query += ` RETURNING id, project_id, name, url, secret, events, enabled, created_by, created_at, updated_at`

	var webhook domain.Webhook
	err := r.db.Pool.QueryRow(ctx, query, args...).Scan(
		&webhook.ID,
		&webhook.ProjectID,
		&webhook.Name,
		&webhook.URL,
		&webhook.Secret,
		&webhook.Events,
		&webhook.Enabled,
		&webhook.CreatedBy,
		&webhook.CreatedAt,
		&webhook.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	return &webhook, nil
}

// Delete deletes a webhook
func (r *WebhookRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.db.Pool.Exec(ctx, `DELETE FROM webhooks WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// CreateDelivery creates a webhook delivery record
func (r *WebhookRepository) CreateDelivery(ctx context.Context, delivery *domain.WebhookDelivery) error {
	query := `
		INSERT INTO webhook_deliveries (webhook_id, event_type, payload, success, attempts)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`
	return r.db.Pool.QueryRow(ctx, query,
		delivery.WebhookID,
		delivery.EventType,
		delivery.Payload,
		delivery.Success,
		delivery.Attempts,
	).Scan(&delivery.ID, &delivery.CreatedAt)
}

// UpdateDelivery updates a webhook delivery with response information
func (r *WebhookRepository) UpdateDelivery(ctx context.Context, id uuid.UUID, status int, body string, success bool) error {
	query := `
		UPDATE webhook_deliveries
		SET response_status = $2, response_body = $3, success = $4, attempts = attempts + 1
		WHERE id = $1
	`
	_, err := r.db.Pool.Exec(ctx, query, id, status, body, success)
	return err
}

// ListDeliveries returns recent deliveries for a webhook
func (r *WebhookRepository) ListDeliveries(ctx context.Context, webhookID uuid.UUID, limit int) ([]domain.WebhookDelivery, error) {
	query := `
		SELECT id, webhook_id, event_type, payload, response_status, response_body, success, attempts, created_at
		FROM webhook_deliveries
		WHERE webhook_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`

	rows, err := r.db.Pool.Query(ctx, query, webhookID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var deliveries []domain.WebhookDelivery
	for rows.Next() {
		var d domain.WebhookDelivery
		err := rows.Scan(
			&d.ID,
			&d.WebhookID,
			&d.EventType,
			&d.Payload,
			&d.ResponseStatus,
			&d.ResponseBody,
			&d.Success,
			&d.Attempts,
			&d.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		deliveries = append(deliveries, d)
	}

	return deliveries, nil
}
