package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// AuditAction represents the type of action in an audit log
type AuditAction string

const (
	AuditActionCreate  AuditAction = "create"
	AuditActionUpdate  AuditAction = "update"
	AuditActionDelete  AuditAction = "delete"
	AuditActionToggle  AuditAction = "toggle"
	AuditActionRollout AuditAction = "rollout"
	AuditActionReorder AuditAction = "reorder"
	AuditActionRestore AuditAction = "restore"
)

// AuditEntityType represents the type of entity in an audit log
type AuditEntityType string

const (
	AuditEntityOrganization AuditEntityType = "organization"
	AuditEntityProject      AuditEntityType = "project"
	AuditEntityEnvironment  AuditEntityType = "environment"
	AuditEntityFlag         AuditEntityType = "flag"
	AuditEntityRule         AuditEntityType = "rule"
	AuditEntitySegment      AuditEntityType = "segment"
)

// AuditLog represents an audit log entry
type AuditLog struct {
	ID         uuid.UUID       `json:"id"`
	ProjectID  *uuid.UUID      `json:"projectId,omitempty"`
	UserID     *uuid.UUID      `json:"userId,omitempty"`
	User       *User           `json:"user,omitempty"`
	Action     AuditAction     `json:"action"`
	EntityType AuditEntityType `json:"entityType"`
	EntityID   uuid.UUID       `json:"entityId"`
	EntityName string          `json:"entityName"`
	Changes    json.RawMessage `json:"changes,omitempty"`
	Metadata   json.RawMessage `json:"metadata,omitempty"`
	CreatedAt  time.Time       `json:"createdAt"`
}

// CreateAuditLogInput represents input for creating an audit log
type CreateAuditLogInput struct {
	ProjectID  *uuid.UUID
	UserID     *uuid.UUID
	Action     AuditAction
	EntityType AuditEntityType
	EntityID   uuid.UUID
	EntityName string
	Changes    interface{}
	Metadata   map[string]interface{}
}

// AuditChange represents before/after values for a change
type AuditChange struct {
	Field    string      `json:"field"`
	OldValue interface{} `json:"oldValue,omitempty"`
	NewValue interface{} `json:"newValue,omitempty"`
}

// AuditChanges is a list of changes
type AuditChanges []AuditChange
