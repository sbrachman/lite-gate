package domain

import (
	"time"

	"github.com/google/uuid"
)

// Rule represents a targeting rule for a flag
type Rule struct {
	ID             uuid.UUID   `json:"id"`
	FlagID         uuid.UUID   `json:"flagId"`
	EnvironmentID  uuid.UUID   `json:"environmentId"`
	Priority       int         `json:"priority"`
	Name           string      `json:"name"`
	Condition      string      `json:"condition"`                // DSL expression
	ServeValue     interface{} `json:"serveValue,omitempty"`     // Inline value to serve when rule matches
	VariationID    uuid.UUID   `json:"variationId,omitempty"`    // Deprecated: use ServeValue
	RolloutPercent *int        `json:"rolloutPercent,omitempty"` // 0-100
	SegmentIDs     []uuid.UUID `json:"segmentIds,omitempty"`
	CreatedAt      time.Time   `json:"createdAt"`
}

// CreateRuleInput represents input for creating a rule
type CreateRuleInput struct {
	FlagID         uuid.UUID   `json:"-"`
	EnvironmentID  uuid.UUID   `json:"-"`
	Name           string      `json:"name"`
	Condition      string      `json:"condition"`
	ServeValue     interface{} `json:"serveValue,omitempty"`
	VariationID    uuid.UUID   `json:"variationId,omitempty"` // Deprecated
	RolloutPercent *int        `json:"rolloutPercent,omitempty"`
	SegmentIDs     []uuid.UUID `json:"segmentIds,omitempty"`
}

// UpdateRuleInput represents input for updating a rule
type UpdateRuleInput struct {
	Name           *string     `json:"name,omitempty"`
	Condition      *string     `json:"condition,omitempty"`
	ServeValue     interface{} `json:"serveValue,omitempty"`
	VariationID    *uuid.UUID  `json:"variationId,omitempty"` // Deprecated
	RolloutPercent *int        `json:"rolloutPercent,omitempty"`
	SegmentIDs     []uuid.UUID `json:"segmentIds,omitempty"`
}

// ReorderRulesInput represents input for reordering rules
type ReorderRulesInput struct {
	RuleIDs []uuid.UUID `json:"ruleIds"`
}

// Validate validates the create input
func (c CreateRuleInput) Validate() error {
	// Allow empty condition if segments are provided (segment-only targeting)
	if c.Condition == "" && len(c.SegmentIDs) == 0 {
		return ErrConditionRequired
	}
	if c.RolloutPercent != nil && (*c.RolloutPercent < 0 || *c.RolloutPercent > 100) {
		return ErrInvalidRolloutPercent
	}
	return nil
}
