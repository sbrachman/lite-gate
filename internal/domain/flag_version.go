package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// FlagVersion represents a historical snapshot of a flag
type FlagVersion struct {
	ID        uuid.UUID       `json:"id"`
	FlagID    uuid.UUID       `json:"flagId"`
	Version   int             `json:"version"`
	Snapshot  json.RawMessage `json:"snapshot"`
	CreatedBy *uuid.UUID      `json:"createdBy,omitempty"`
	CreatedAt time.Time       `json:"createdAt"`
	Comment   string          `json:"comment,omitempty"`

	// Populated when fetched with user details
	User *User `json:"user,omitempty"`
}

// FlagSnapshot represents the serialized state of a flag at a point in time
type FlagSnapshot struct {
	Key              string      `json:"key"`
	Name             string      `json:"name"`
	Description      string      `json:"description"`
	Type             FlagType    `json:"type"`
	DefaultValue     interface{} `json:"defaultValue"`
	HashingAttribute string      `json:"hashingAttribute"`
	Variations       []Variation `json:"variations"`
}

// CreateFlagVersionInput contains fields for creating a flag version
type CreateFlagVersionInput struct {
	FlagID    uuid.UUID
	Snapshot  FlagSnapshot
	CreatedBy *uuid.UUID
	Comment   string
}

// NewFlagSnapshot creates a snapshot from a flag
func NewFlagSnapshot(flag *Flag) FlagSnapshot {
	return FlagSnapshot{
		Key:              flag.Key,
		Name:             flag.Name,
		Description:      flag.Description,
		Type:             flag.Type,
		DefaultValue:     flag.DefaultValue,
		HashingAttribute: flag.HashingAttribute,
		Variations:       flag.Variations,
	}
}
