package domain

import (
	"time"

	"github.com/google/uuid"
)

// Segment represents a user segment for targeting
type Segment struct {
	ID          uuid.UUID     `json:"id"`
	ProjectID   uuid.UUID     `json:"projectId"`
	Key         string        `json:"key"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Rules       []SegmentRule `json:"rules"`
	CreatedAt   time.Time     `json:"createdAt"`
	UpdatedAt   time.Time     `json:"updatedAt"`
}

// SegmentRule represents a rule for segment membership
type SegmentRule struct {
	ID        uuid.UUID `json:"id"`
	SegmentID uuid.UUID `json:"segmentId"`
	Condition string    `json:"condition"` // DSL expression
	Priority  int       `json:"priority"`
}

// CreateSegmentInput represents input for creating a segment
type CreateSegmentInput struct {
	ProjectID   uuid.UUID          `json:"-"`
	Key         string             `json:"key"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Rules       []SegmentRuleInput `json:"rules"`
}

// SegmentRuleInput represents input for a segment rule
type SegmentRuleInput struct {
	Condition string `json:"condition"`
}

// UpdateSegmentInput represents input for updating a segment
type UpdateSegmentInput struct {
	Name        *string            `json:"name,omitempty"`
	Description *string            `json:"description,omitempty"`
	Rules       []SegmentRuleInput `json:"rules,omitempty"`
}

// Validate validates the create input
func (c CreateSegmentInput) Validate() error {
	if c.Name == "" {
		return ErrNameRequired
	}
	if c.Key == "" {
		return ErrKeyRequired
	}
	if !isValidKey(c.Key) {
		return ErrInvalidKey
	}
	return nil
}
