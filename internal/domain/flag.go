package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// FlagType represents the type of a feature flag
type FlagType string

const (
	FlagTypeBoolean FlagType = "boolean"
	FlagTypeString  FlagType = "string"
	FlagTypeNumber  FlagType = "number"
	FlagTypeJSON    FlagType = "json"
)

// Flag represents a feature flag
type Flag struct {
	ID               uuid.UUID   `json:"id"`
	ProjectID        uuid.UUID   `json:"projectId"`
	Key              string      `json:"key"`
	Name             string      `json:"name"`
	Description      string      `json:"description"`
	Type             FlagType    `json:"type"`
	DefaultValue     interface{} `json:"defaultValue"`
	HashingAttribute string      `json:"hashingAttribute"`
	CreatedAt        time.Time   `json:"createdAt"`
	UpdatedAt        time.Time   `json:"updatedAt"`
	DeletedAt        *time.Time  `json:"deletedAt,omitempty"`
}

// FlagEnvironment represents flag settings per environment
type FlagEnvironment struct {
	ID                uuid.UUID `json:"id"`
	FlagID            uuid.UUID `json:"flagId"`
	EnvironmentID     uuid.UUID `json:"environmentId"`
	Enabled           bool      `json:"enabled"`
	RolloutPercentage *int      `json:"rolloutPercentage,omitempty"` // 0-100, nil means 100%
	Rules             []Rule    `json:"rules"`
}

// CreateFlagInput represents input for creating a flag
type CreateFlagInput struct {
	ProjectID        uuid.UUID       `json:"-"`
	Key              string          `json:"key"`
	Name             string          `json:"name"`
	Description      string          `json:"description"`
	Type             FlagType        `json:"type"`
	DefaultValue     json.RawMessage `json:"defaultValue"`
	HashingAttribute string          `json:"hashingAttribute"`
}

// UpdateFlagInput represents input for updating a flag
type UpdateFlagInput struct {
	Name             *string          `json:"name,omitempty"`
	Description      *string          `json:"description,omitempty"`
	HashingAttribute *string          `json:"hashingAttribute,omitempty"`
	DefaultValue     *json.RawMessage `json:"defaultValue,omitempty"`
}

// Validate validates the create input
func (c CreateFlagInput) Validate() error {
	if c.Name == "" {
		return ErrNameRequired
	}
	if c.Key == "" {
		return ErrKeyRequired
	}
	if !isValidKey(c.Key) {
		return ErrInvalidKey
	}
	if c.Type == "" {
		return ErrFlagTypeRequired
	}
	if c.Type != FlagTypeBoolean && c.Type != FlagTypeString &&
		c.Type != FlagTypeNumber && c.Type != FlagTypeJSON {
		return ErrInvalidFlagType
	}
	return nil
}

// FlagWithEnvironment combines a flag with its environment-specific settings
type FlagWithEnvironment struct {
	Flag
	Environments map[string]FlagEnvironment `json:"environments"`
}

// FlagEvaluation represents the result of evaluating a flag
type FlagEvaluation struct {
	FlagID   uuid.UUID   `json:"flagId"`
	FlagKey  string      `json:"flagKey"`
	Value    interface{} `json:"value"`
	RuleID   *uuid.UUID  `json:"ruleId,omitempty"`
	RuleName *string     `json:"ruleName,omitempty"`
	Reason   string      `json:"reason"` // "default", "rule_match", "disabled"
}

// FlagWithRules represents a flattened view of a flag and its rules for an environment
type FlagWithRules struct {
	Flag
	EnvironmentID     uuid.UUID `json:"environmentId"`
	FlagEnvironmentID uuid.UUID `json:"flagEnvironmentId"`
	Enabled           bool      `json:"enabled"`
	RolloutPercentage *int      `json:"rolloutPercentage"`
	Rules             []Rule    `json:"rules"`
}
