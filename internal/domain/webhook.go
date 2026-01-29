package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// WebhookEventType represents the type of webhook event
type WebhookEventType string

const (
	WebhookEventFlagCreated    WebhookEventType = "flag.created"
	WebhookEventFlagUpdated    WebhookEventType = "flag.updated"
	WebhookEventFlagDeleted    WebhookEventType = "flag.deleted"
	WebhookEventFlagToggled    WebhookEventType = "flag.toggled"
	WebhookEventRuleCreated    WebhookEventType = "rule.created"
	WebhookEventRuleUpdated    WebhookEventType = "rule.updated"
	WebhookEventRuleDeleted    WebhookEventType = "rule.deleted"
	WebhookEventSegmentCreated WebhookEventType = "segment.created"
	WebhookEventSegmentUpdated WebhookEventType = "segment.updated"
	WebhookEventSegmentDeleted WebhookEventType = "segment.deleted"
)

// AllWebhookEvents returns all available webhook event types
func AllWebhookEvents() []WebhookEventType {
	return []WebhookEventType{
		WebhookEventFlagCreated,
		WebhookEventFlagUpdated,
		WebhookEventFlagDeleted,
		WebhookEventFlagToggled,
		WebhookEventRuleCreated,
		WebhookEventRuleUpdated,
		WebhookEventRuleDeleted,
		WebhookEventSegmentCreated,
		WebhookEventSegmentUpdated,
		WebhookEventSegmentDeleted,
	}
}

// Webhook represents a webhook configuration
type Webhook struct {
	ID        uuid.UUID          `json:"id"`
	ProjectID uuid.UUID          `json:"projectId"`
	Name      string             `json:"name"`
	URL       string             `json:"url"`
	Secret    string             `json:"secret,omitempty"`
	Events    []WebhookEventType `json:"events"`
	Enabled   bool               `json:"enabled"`
	CreatedBy *uuid.UUID         `json:"createdBy,omitempty"`
	CreatedAt time.Time          `json:"createdAt"`
	UpdatedAt time.Time          `json:"updatedAt"`
}

// WebhookDelivery represents a webhook delivery attempt
type WebhookDelivery struct {
	ID             uuid.UUID        `json:"id"`
	WebhookID      uuid.UUID        `json:"webhookId"`
	EventType      WebhookEventType `json:"eventType"`
	Payload        json.RawMessage  `json:"payload"`
	ResponseStatus *int             `json:"responseStatus,omitempty"`
	ResponseBody   string           `json:"responseBody,omitempty"`
	Success        bool             `json:"success"`
	Attempts       int              `json:"attempts"`
	CreatedAt      time.Time        `json:"createdAt"`
}

// WebhookPayload represents the payload sent to webhook endpoints
type WebhookPayload struct {
	Event     WebhookEventType `json:"event"`
	Timestamp time.Time        `json:"timestamp"`
	ProjectID uuid.UUID        `json:"projectId"`
	Data      interface{}      `json:"data"`
}

// CreateWebhookInput contains fields for creating a webhook
type CreateWebhookInput struct {
	ProjectID uuid.UUID
	Name      string             `json:"name"`
	URL       string             `json:"url"`
	Secret    string             `json:"secret,omitempty"`
	Events    []WebhookEventType `json:"events"`
	CreatedBy *uuid.UUID
}

// UpdateWebhookInput contains fields for updating a webhook
type UpdateWebhookInput struct {
	Name    *string            `json:"name,omitempty"`
	URL     *string            `json:"url,omitempty"`
	Secret  *string            `json:"secret,omitempty"`
	Events  []WebhookEventType `json:"events,omitempty"`
	Enabled *bool              `json:"enabled,omitempty"`
}

// Validate validates the create input
func (c CreateWebhookInput) Validate() error {
	if c.Name == "" {
		return ErrNameRequired
	}
	if c.URL == "" {
		return ErrWebhookURLRequired
	}
	if len(c.Events) == 0 {
		return ErrWebhookEventsRequired
	}
	return nil
}
