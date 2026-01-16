package service

import (
	"context"
	"reflect"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/logger"
	"github.com/litegate/lite-gate/internal/repository"
)

// AuditService handles audit logging
type AuditService struct {
	auditRepo repository.AuditLogRepository
}

// NewAuditService creates a new audit service
func NewAuditService(auditRepo repository.AuditLogRepository) *AuditService {
	return &AuditService{
		auditRepo: auditRepo,
	}
}

// LogFlagCreate logs a flag creation
func (s *AuditService) LogFlagCreate(ctx context.Context, userID uuid.UUID, flag *domain.Flag) {
	s.log(ctx, domain.CreateAuditLogInput{
		ProjectID:  &flag.ProjectID,
		UserID:     &userID,
		Action:     domain.AuditActionCreate,
		EntityType: domain.AuditEntityFlag,
		EntityID:   flag.ID,
		EntityName: flag.Name,
		Changes: map[string]interface{}{
			"key":              flag.Key,
			"name":             flag.Name,
			"type":             flag.Type,
			"defaultValue":     flag.DefaultValue,
			"hashingAttribute": flag.HashingAttribute,
			"variations":       flag.Variations,
		},
	})
}

// LogFlagUpdate logs a flag update with before/after diff
func (s *AuditService) LogFlagUpdate(ctx context.Context, userID uuid.UUID, before, after *domain.Flag) {
	changes := s.diffFlags(before, after)
	if len(changes) == 0 {
		return
	}

	s.log(ctx, domain.CreateAuditLogInput{
		ProjectID:  &after.ProjectID,
		UserID:     &userID,
		Action:     domain.AuditActionUpdate,
		EntityType: domain.AuditEntityFlag,
		EntityID:   after.ID,
		EntityName: after.Name,
		Changes:    changes,
	})
}

// LogFlagDelete logs a flag deletion
func (s *AuditService) LogFlagDelete(ctx context.Context, userID uuid.UUID, flag *domain.Flag) {
	s.log(ctx, domain.CreateAuditLogInput{
		ProjectID:  &flag.ProjectID,
		UserID:     &userID,
		Action:     domain.AuditActionDelete,
		EntityType: domain.AuditEntityFlag,
		EntityID:   flag.ID,
		EntityName: flag.Name,
		Changes: map[string]interface{}{
			"key":  flag.Key,
			"name": flag.Name,
		},
	})
}

// LogFlagToggle logs a flag toggle (enable/disable)
func (s *AuditService) LogFlagToggle(ctx context.Context, userID uuid.UUID, flag *domain.Flag, envID uuid.UUID, envName string, enabled bool) {
	s.log(ctx, domain.CreateAuditLogInput{
		ProjectID:  &flag.ProjectID,
		UserID:     &userID,
		Action:     domain.AuditActionToggle,
		EntityType: domain.AuditEntityFlag,
		EntityID:   flag.ID,
		EntityName: flag.Name,
		Changes: map[string]interface{}{
			"enabled": enabled,
		},
		Metadata: map[string]interface{}{
			"environmentId":   envID.String(),
			"environmentName": envName,
		},
	})
}

// LogRuleCreate logs a rule creation
func (s *AuditService) LogRuleCreate(ctx context.Context, userID uuid.UUID, projectID uuid.UUID, rule *domain.Rule) {
	s.log(ctx, domain.CreateAuditLogInput{
		ProjectID:  &projectID,
		UserID:     &userID,
		Action:     domain.AuditActionCreate,
		EntityType: domain.AuditEntityRule,
		EntityID:   rule.ID,
		EntityName: rule.Name,
		Changes: map[string]interface{}{
			"name":       rule.Name,
			"condition":  rule.Condition,
			"priority":   rule.Priority,
			"rollout":    rule.RolloutPercent,
			"variationId": rule.VariationID,
		},
		Metadata: map[string]interface{}{
			"flagId":        rule.FlagID.String(),
			"environmentId": rule.EnvironmentID.String(),
		},
	})
}

// LogRuleUpdate logs a rule update
func (s *AuditService) LogRuleUpdate(ctx context.Context, userID uuid.UUID, projectID uuid.UUID, before, after *domain.Rule) {
	changes := s.diffRules(before, after)
	if len(changes) == 0 {
		return
	}

	s.log(ctx, domain.CreateAuditLogInput{
		ProjectID:  &projectID,
		UserID:     &userID,
		Action:     domain.AuditActionUpdate,
		EntityType: domain.AuditEntityRule,
		EntityID:   after.ID,
		EntityName: after.Name,
		Changes:    changes,
		Metadata: map[string]interface{}{
			"flagId":        after.FlagID.String(),
			"environmentId": after.EnvironmentID.String(),
		},
	})
}

// LogRuleDelete logs a rule deletion
func (s *AuditService) LogRuleDelete(ctx context.Context, userID uuid.UUID, projectID uuid.UUID, rule *domain.Rule) {
	s.log(ctx, domain.CreateAuditLogInput{
		ProjectID:  &projectID,
		UserID:     &userID,
		Action:     domain.AuditActionDelete,
		EntityType: domain.AuditEntityRule,
		EntityID:   rule.ID,
		EntityName: rule.Name,
		Changes: map[string]interface{}{
			"name": rule.Name,
		},
		Metadata: map[string]interface{}{
			"flagId":        rule.FlagID.String(),
			"environmentId": rule.EnvironmentID.String(),
		},
	})
}

// LogSegmentCreate logs a segment creation
func (s *AuditService) LogSegmentCreate(ctx context.Context, userID uuid.UUID, segment *domain.Segment) {
	s.log(ctx, domain.CreateAuditLogInput{
		ProjectID:  &segment.ProjectID,
		UserID:     &userID,
		Action:     domain.AuditActionCreate,
		EntityType: domain.AuditEntitySegment,
		EntityID:   segment.ID,
		EntityName: segment.Name,
		Changes: map[string]interface{}{
			"key":         segment.Key,
			"name":        segment.Name,
			"description": segment.Description,
		},
	})
}

// LogSegmentUpdate logs a segment update
func (s *AuditService) LogSegmentUpdate(ctx context.Context, userID uuid.UUID, before, after *domain.Segment) {
	changes := s.diffSegments(before, after)
	if len(changes) == 0 {
		return
	}

	s.log(ctx, domain.CreateAuditLogInput{
		ProjectID:  &after.ProjectID,
		UserID:     &userID,
		Action:     domain.AuditActionUpdate,
		EntityType: domain.AuditEntitySegment,
		EntityID:   after.ID,
		EntityName: after.Name,
		Changes:    changes,
	})
}

// LogSegmentDelete logs a segment deletion
func (s *AuditService) LogSegmentDelete(ctx context.Context, userID uuid.UUID, segment *domain.Segment) {
	s.log(ctx, domain.CreateAuditLogInput{
		ProjectID:  &segment.ProjectID,
		UserID:     &userID,
		Action:     domain.AuditActionDelete,
		EntityType: domain.AuditEntitySegment,
		EntityID:   segment.ID,
		EntityName: segment.Name,
		Changes: map[string]interface{}{
			"key":  segment.Key,
			"name": segment.Name,
		},
	})
}

// log creates an audit log entry
func (s *AuditService) log(ctx context.Context, input domain.CreateAuditLogInput) {
	_, err := s.auditRepo.Create(ctx, input)
	if err != nil {
		logger.ErrorContext(ctx, "Failed to create audit log",
			"error", err,
			"action", input.Action,
			"entityType", input.EntityType,
			"entityId", input.EntityID,
		)
	}
}

// diffFlags returns changes between two flags
func (s *AuditService) diffFlags(before, after *domain.Flag) domain.AuditChanges {
	var changes domain.AuditChanges

	if before.Name != after.Name {
		changes = append(changes, domain.AuditChange{Field: "name", OldValue: before.Name, NewValue: after.Name})
	}
	if before.Description != after.Description {
		changes = append(changes, domain.AuditChange{Field: "description", OldValue: before.Description, NewValue: after.Description})
	}
	if before.HashingAttribute != after.HashingAttribute {
		changes = append(changes, domain.AuditChange{Field: "hashingAttribute", OldValue: before.HashingAttribute, NewValue: after.HashingAttribute})
	}
	if !reflect.DeepEqual(before.DefaultValue, after.DefaultValue) {
		changes = append(changes, domain.AuditChange{Field: "defaultValue", OldValue: before.DefaultValue, NewValue: after.DefaultValue})
	}

	return changes
}

// diffRules returns changes between two rules
func (s *AuditService) diffRules(before, after *domain.Rule) domain.AuditChanges {
	var changes domain.AuditChanges

	if before.Name != after.Name {
		changes = append(changes, domain.AuditChange{Field: "name", OldValue: before.Name, NewValue: after.Name})
	}
	if before.Condition != after.Condition {
		changes = append(changes, domain.AuditChange{Field: "condition", OldValue: before.Condition, NewValue: after.Condition})
	}
	if !intPtrEqual(before.RolloutPercent, after.RolloutPercent) {
		changes = append(changes, domain.AuditChange{Field: "rolloutPercent", OldValue: before.RolloutPercent, NewValue: after.RolloutPercent})
	}
	if before.VariationID != after.VariationID {
		changes = append(changes, domain.AuditChange{Field: "variationId", OldValue: before.VariationID, NewValue: after.VariationID})
	}
	if before.Priority != after.Priority {
		changes = append(changes, domain.AuditChange{Field: "priority", OldValue: before.Priority, NewValue: after.Priority})
	}

	return changes
}

// intPtrEqual compares two int pointers for equality
func intPtrEqual(a, b *int) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

// diffSegments returns changes between two segments
func (s *AuditService) diffSegments(before, after *domain.Segment) domain.AuditChanges {
	var changes domain.AuditChanges

	if before.Name != after.Name {
		changes = append(changes, domain.AuditChange{Field: "name", OldValue: before.Name, NewValue: after.Name})
	}
	if before.Description != after.Description {
		changes = append(changes, domain.AuditChange{Field: "description", OldValue: before.Description, NewValue: after.Description})
	}

	return changes
}
