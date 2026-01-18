package events

import (
	"time"

	"github.com/google/uuid"
)

// EventType represents the type of event.
type EventType string

const (
	// Flag events
	EventFlagCreated EventType = "flag.created"
	EventFlagUpdated EventType = "flag.updated"
	EventFlagDeleted EventType = "flag.deleted"
	EventFlagToggled EventType = "flag.toggled"

	// Rule events
	EventRuleCreated  EventType = "rule.created"
	EventRuleUpdated  EventType = "rule.updated"
	EventRuleDeleted  EventType = "rule.deleted"
	EventRulesOrdered EventType = "rules.reordered"

	// Segment events
	EventSegmentCreated EventType = "segment.created"
	EventSegmentUpdated EventType = "segment.updated"
	EventSegmentDeleted EventType = "segment.deleted"

	// Environment events
	EventEnvironmentCreated EventType = "environment.created"
	EventEnvironmentUpdated EventType = "environment.updated"
	EventEnvironmentDeleted EventType = "environment.deleted"

	// Project events
	EventProjectCreated EventType = "project.created"
	EventProjectUpdated EventType = "project.updated"
	EventProjectDeleted EventType = "project.deleted"

	// Evaluation events (for analytics)
	EventEvaluationPerformed EventType = "evaluation.performed"
)

// Event represents a domain event.
type Event struct {
	ID        string                 `json:"id"`
	Type      EventType              `json:"type"`
	Timestamp time.Time              `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
}

// NewEvent creates a new event with the given type and data.
func NewEvent(eventType EventType, data map[string]interface{}) Event {
	return Event{
		ID:        uuid.New().String(),
		Type:      eventType,
		Timestamp: time.Now().UTC(),
		Data:      data,
	}
}

// FlagEventData contains data for flag-related events.
type FlagEventData struct {
	FlagID        uuid.UUID  `json:"flagId"`
	FlagKey       string     `json:"flagKey"`
	ProjectID     uuid.UUID  `json:"projectId"`
	EnvironmentID *uuid.UUID `json:"environmentId,omitempty"` // For toggle events
	Enabled       *bool      `json:"enabled,omitempty"`       // For toggle events
	UserID        *uuid.UUID `json:"userId,omitempty"`        // Who made the change
}

// RuleEventData contains data for rule-related events.
type RuleEventData struct {
	RuleID        uuid.UUID `json:"ruleId"`
	FlagID        uuid.UUID `json:"flagId"`
	EnvironmentID uuid.UUID `json:"environmentId"`
	ProjectID     uuid.UUID `json:"projectId"`
	UserID        *uuid.UUID `json:"userId,omitempty"`
}

// SegmentEventData contains data for segment-related events.
type SegmentEventData struct {
	SegmentID  uuid.UUID  `json:"segmentId"`
	SegmentKey string     `json:"segmentKey"`
	ProjectID  uuid.UUID  `json:"projectId"`
	UserID     *uuid.UUID `json:"userId,omitempty"`
}

// EnvironmentEventData contains data for environment-related events.
type EnvironmentEventData struct {
	EnvironmentID uuid.UUID  `json:"environmentId"`
	ProjectID     uuid.UUID  `json:"projectId"`
	UserID        *uuid.UUID `json:"userId,omitempty"`
}

// EvaluationEventData contains data for evaluation events.
type EvaluationEventData struct {
	FlagKey       string    `json:"flagKey"`
	EnvironmentID uuid.UUID `json:"environmentId"`
	Value         interface{} `json:"value"`
	Reason        string    `json:"reason"`
	RuleID        *uuid.UUID `json:"ruleId,omitempty"`
	Duration      time.Duration `json:"duration"`
}

// ToMap converts FlagEventData to a map for event data.
func (d FlagEventData) ToMap() map[string]interface{} {
	m := map[string]interface{}{
		"flagId":    d.FlagID.String(),
		"flagKey":   d.FlagKey,
		"projectId": d.ProjectID.String(),
	}
	if d.EnvironmentID != nil {
		m["environmentId"] = d.EnvironmentID.String()
	}
	if d.Enabled != nil {
		m["enabled"] = *d.Enabled
	}
	if d.UserID != nil {
		m["userId"] = d.UserID.String()
	}
	return m
}

// ToMap converts RuleEventData to a map for event data.
func (d RuleEventData) ToMap() map[string]interface{} {
	m := map[string]interface{}{
		"ruleId":        d.RuleID.String(),
		"flagId":        d.FlagID.String(),
		"environmentId": d.EnvironmentID.String(),
		"projectId":     d.ProjectID.String(),
	}
	if d.UserID != nil {
		m["userId"] = d.UserID.String()
	}
	return m
}

// ToMap converts SegmentEventData to a map for event data.
func (d SegmentEventData) ToMap() map[string]interface{} {
	m := map[string]interface{}{
		"segmentId":  d.SegmentID.String(),
		"segmentKey": d.SegmentKey,
		"projectId":  d.ProjectID.String(),
	}
	if d.UserID != nil {
		m["userId"] = d.UserID.String()
	}
	return m
}

// ToMap converts EnvironmentEventData to a map for event data.
func (d EnvironmentEventData) ToMap() map[string]interface{} {
	m := map[string]interface{}{
		"environmentId": d.EnvironmentID.String(),
		"projectId":     d.ProjectID.String(),
	}
	if d.UserID != nil {
		m["userId"] = d.UserID.String()
	}
	return m
}
