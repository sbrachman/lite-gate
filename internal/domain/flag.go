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
	Variations       []Variation `json:"variations"`
	HashingAttribute string      `json:"hashingAttribute"`
	CreatedAt        time.Time   `json:"createdAt"`
	UpdatedAt        time.Time   `json:"updatedAt"`
}

// Variation represents a possible value for a flag
type Variation struct {
	ID    uuid.UUID   `json:"id"`
	Name  string      `json:"name"`
	Value interface{} `json:"value"`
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
	ProjectID        uuid.UUID        `json:"-"`
	Key              string           `json:"key"`
	Name             string           `json:"name"`
	Description      string           `json:"description"`
	Type             FlagType         `json:"type"`
	DefaultValue     json.RawMessage  `json:"defaultValue"`
	Variations       []VariationInput `json:"variations"`
	HashingAttribute string           `json:"hashingAttribute"`
}

// VariationInput represents input for a variation
type VariationInput struct {
	Name  string          `json:"name"`
	Value json.RawMessage `json:"value"`
}

// UpdateFlagInput represents input for updating a flag
type UpdateFlagInput struct {
	Name             *string          `json:"name,omitempty"`
	Description      *string          `json:"description,omitempty"`
	Variations       []VariationInput `json:"variations,omitempty"`
	HashingAttribute *string          `json:"hashingAttribute,omitempty"`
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
	FlagKey       string      `json:"flagKey"`
	Value         interface{} `json:"value"`
	VariationID   *uuid.UUID  `json:"variationId,omitempty"`
	VariationName *string     `json:"variationName,omitempty"`
	RuleID        *uuid.UUID  `json:"ruleId,omitempty"`
	RuleName      *string     `json:"ruleName,omitempty"`
	Reason        string      `json:"reason"` // "default", "rule_match", "disabled"
}
