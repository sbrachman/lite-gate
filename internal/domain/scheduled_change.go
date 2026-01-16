package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// ScheduledChangeType represents the type of scheduled change
type ScheduledChangeType string

const (
	ScheduledChangeEnable  ScheduledChangeType = "enable"
	ScheduledChangeDisable ScheduledChangeType = "disable"
	ScheduledChangeRollout ScheduledChangeType = "rollout"
)

// ScheduledChangeStatus represents the status of a scheduled change
type ScheduledChangeStatus string

const (
	ScheduledStatusPending   ScheduledChangeStatus = "pending"
	ScheduledStatusExecuted  ScheduledChangeStatus = "executed"
	ScheduledStatusCancelled ScheduledChangeStatus = "cancelled"
	ScheduledStatusFailed    ScheduledChangeStatus = "failed"
)

// ScheduledChange represents a scheduled flag change
type ScheduledChange struct {
	ID            uuid.UUID             `json:"id"`
	FlagID        uuid.UUID             `json:"flagId"`
	EnvironmentID uuid.UUID             `json:"environmentId"`
	ChangeType    ScheduledChangeType   `json:"changeType"`
	ChangeValue   json.RawMessage       `json:"changeValue,omitempty"`
	ScheduledAt   time.Time             `json:"scheduledAt"`
	ExecutedAt    *time.Time            `json:"executedAt,omitempty"`
	Status        ScheduledChangeStatus `json:"status"`
	CreatedBy     *uuid.UUID            `json:"createdBy,omitempty"`
	CreatedAt     time.Time             `json:"createdAt"`
	ErrorMessage  string                `json:"errorMessage,omitempty"`

	// Populated when fetched with details
	User        *User        `json:"user,omitempty"`
	Flag        *Flag        `json:"flag,omitempty"`
	Environment *Environment `json:"environment,omitempty"`
}

// RolloutChangeValue represents the value for a rollout change
type RolloutChangeValue struct {
	Percentage int `json:"percentage"`
}

// CreateScheduledChangeInput contains fields for creating a scheduled change
type CreateScheduledChangeInput struct {
	FlagID        uuid.UUID
	EnvironmentID uuid.UUID
	ChangeType    ScheduledChangeType
	ChangeValue   interface{}
	ScheduledAt   time.Time
	CreatedBy     *uuid.UUID
}

// Validate validates the create input
func (c CreateScheduledChangeInput) Validate() error {
	if c.FlagID == uuid.Nil {
		return ErrFlagIDRequired
	}
	if c.EnvironmentID == uuid.Nil {
		return ErrEnvironmentIDRequired
	}
	if c.ChangeType == "" {
		return ErrInvalidChangeType
	}
	if c.ChangeType != ScheduledChangeEnable &&
		c.ChangeType != ScheduledChangeDisable &&
		c.ChangeType != ScheduledChangeRollout {
		return ErrInvalidChangeType
	}
	if c.ScheduledAt.Before(time.Now()) {
		return ErrScheduledTimeInPast
	}
	return nil
}
