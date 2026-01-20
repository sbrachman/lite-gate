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

// LogFlagRestore logs a flag restoration
func (s *AuditService) LogFlagRestore(ctx context.Context, userID uuid.UUID, flag *domain.Flag) {
	s.log(ctx, domain.CreateAuditLogInput{
		ProjectID:  &flag.ProjectID,
		UserID:     &userID,
		Action:     "restore",
		EntityType: domain.AuditEntityFlag,
		EntityID:   flag.ID,
		EntityName: flag.Name,
		Changes: map[string]interface{}{
			"key": flag.Key,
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

// LogFlagRollout logs a flag rollout percentage change
func (s *AuditService) LogFlagRollout(ctx context.Context, userID uuid.UUID, flag *domain.Flag, envID uuid.UUID, envName string, percentage *int) {
	s.log(ctx, domain.CreateAuditLogInput{
		ProjectID:  &flag.ProjectID,
		UserID:     &userID,
		Action:     domain.AuditActionRollout,
		EntityType: domain.AuditEntityFlag,
		EntityID:   flag.ID,
		EntityName: flag.Name,
		Changes: map[string]interface{}{
			"rolloutPercentage": percentage,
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
			"serveValue": rule.ServeValue,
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

// LogRulesReordered logs when rules are reordered for a flag
func (s *AuditService) LogRulesReordered(ctx context.Context, userID uuid.UUID, flag *domain.Flag, envID uuid.UUID, envName string) {
	s.log(ctx, domain.CreateAuditLogInput{
		ProjectID:  &flag.ProjectID,
		UserID:     &userID,
		Action:     domain.AuditActionReorder,
		EntityType: domain.AuditEntityRule,
		EntityID:   flag.ID, // Using flag ID as entity ID for reorder context
		EntityName: flag.Name,
		Metadata: map[string]interface{}{
			"flagId":          flag.ID.String(),
			"environmentId":   envID.String(),
			"environmentName": envName,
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

// LogEnvironmentCreate logs an environment creation
func (s *AuditService) LogEnvironmentCreate(ctx context.Context, userID uuid.UUID, env *domain.Environment) {
	s.log(ctx, domain.CreateAuditLogInput{
		ProjectID:  &env.ProjectID,
		UserID:     &userID,
		Action:     domain.AuditActionCreate,
		EntityType: domain.AuditEntityEnvironment,
		EntityID:   env.ID,
		EntityName: env.Name,
		Changes: map[string]interface{}{
			"key":  env.Key,
			"name": env.Name,
		},
	})
}

// LogEnvironmentUpdate logs an environment update
func (s *AuditService) LogEnvironmentUpdate(ctx context.Context, userID uuid.UUID, before, after *domain.Environment) {
	changes := s.diffEnvironments(before, after)
	if len(changes) == 0 {
		return
	}

	s.log(ctx, domain.CreateAuditLogInput{
		ProjectID:  &after.ProjectID,
		UserID:     &userID,
		Action:     domain.AuditActionUpdate,
		EntityType: domain.AuditEntityEnvironment,
		EntityID:   after.ID,
		EntityName: after.Name,
		Changes:    changes,
	})
}

// LogEnvironmentDelete logs an environment deletion
func (s *AuditService) LogEnvironmentDelete(ctx context.Context, userID uuid.UUID, env *domain.Environment) {
	s.log(ctx, domain.CreateAuditLogInput{
		ProjectID:  &env.ProjectID,
		UserID:     &userID,
		Action:     domain.AuditActionDelete,
		EntityType: domain.AuditEntityEnvironment,
		EntityID:   env.ID,
		EntityName: env.Name,
		Changes: map[string]interface{}{
			"key":  env.Key,
			"name": env.Name,
		},
	})
}

// LogProjectCreate logs a project creation
func (s *AuditService) LogProjectCreate(ctx context.Context, userID uuid.UUID, project *domain.Project) {
	s.log(ctx, domain.CreateAuditLogInput{
		ProjectID:  &project.ID,
		UserID:     &userID,
		Action:     domain.AuditActionCreate,
		EntityType: domain.AuditEntityProject,
		EntityID:   project.ID,
		EntityName: project.Name,
		Changes: map[string]interface{}{
			"name": project.Name,
		},
	})
}

// LogProjectUpdate logs a project update
func (s *AuditService) LogProjectUpdate(ctx context.Context, userID uuid.UUID, before, after *domain.Project) {
	changes := s.diffProjects(before, after)
	if len(changes) == 0 {
		return
	}

	s.log(ctx, domain.CreateAuditLogInput{
		ProjectID:  &after.ID,
		UserID:     &userID,
		Action:     domain.AuditActionUpdate,
		EntityType: domain.AuditEntityProject,
		EntityID:   after.ID,
		EntityName: after.Name,
		Changes:    changes,
	})
}

// LogProjectDelete logs a project deletion
func (s *AuditService) LogProjectDelete(ctx context.Context, userID uuid.UUID, project *domain.Project) {
	s.log(ctx, domain.CreateAuditLogInput{
		ProjectID:  &project.ID,
		UserID:     &userID,
		Action:     domain.AuditActionDelete,
		EntityType: domain.AuditEntityProject,
		EntityID:   project.ID,
		EntityName: project.Name,
		Changes: map[string]interface{}{
			"name": project.Name,
		},
	})
}

// LogOrganizationCreate logs an organization creation
func (s *AuditService) LogOrganizationCreate(ctx context.Context, userID uuid.UUID, org *domain.Organization) {
	s.log(ctx, domain.CreateAuditLogInput{
		UserID:     &userID,
		Action:     domain.AuditActionCreate,
		EntityType: domain.AuditEntityOrganization,
		EntityID:   org.ID,
		EntityName: org.Name,
		Changes: map[string]interface{}{
			"name": org.Name,
			"slug": org.Slug,
		},
	})
}

// LogOrganizationUpdate logs an organization update
func (s *AuditService) LogOrganizationUpdate(ctx context.Context, userID uuid.UUID, before, after *domain.Organization) {
	changes := s.diffOrganizations(before, after)
	if len(changes) == 0 {
		return
	}

	s.log(ctx, domain.CreateAuditLogInput{
		UserID:     &userID,
		Action:     domain.AuditActionUpdate,
		EntityType: domain.AuditEntityOrganization,
		EntityID:   after.ID,
		EntityName: after.Name,
		Changes:    changes,
	})
}

// LogOrganizationDelete logs an organization deletion
func (s *AuditService) LogOrganizationDelete(ctx context.Context, userID uuid.UUID, org *domain.Organization) {
	s.log(ctx, domain.CreateAuditLogInput{
		UserID:     &userID,
		Action:     domain.AuditActionDelete,
		EntityType: domain.AuditEntityOrganization,
		EntityID:   org.ID,
		EntityName: org.Name,
		Changes: map[string]interface{}{
			"name": org.Name,
			"slug": org.Slug,
		},
	})
}

// LogOrganizationMemberAdd logs adding a member to an organization
func (s *AuditService) LogOrganizationMemberAdd(ctx context.Context, userID uuid.UUID, orgID uuid.UUID, orgName string, memberUserID uuid.UUID, role domain.OrganizationRole) {
	s.log(ctx, domain.CreateAuditLogInput{
		UserID:     &userID,
		Action:     "member_add",
		EntityType: domain.AuditEntityOrganization,
		EntityID:   orgID,
		EntityName: orgName,
		Changes: map[string]interface{}{
			"userId": memberUserID.String(),
			"role":   role,
		},
	})
}

// LogOrganizationMemberRoleUpdate logs updating a member's role
func (s *AuditService) LogOrganizationMemberRoleUpdate(ctx context.Context, userID uuid.UUID, orgID uuid.UUID, orgName string, memberUserID uuid.UUID, oldRole, newRole domain.OrganizationRole) {
	s.log(ctx, domain.CreateAuditLogInput{
		UserID:     &userID,
		Action:     "member_role_update",
		EntityType: domain.AuditEntityOrganization,
		EntityID:   orgID,
		EntityName: orgName,
		Changes: map[string]interface{}{
			"userId":  memberUserID.String(),
			"oldRole": oldRole,
			"newRole": newRole,
		},
	})
}

// LogOrganizationMemberRemove logs removing a member from an organization
func (s *AuditService) LogOrganizationMemberRemove(ctx context.Context, userID uuid.UUID, orgID uuid.UUID, orgName string, memberUserID uuid.UUID) {
	s.log(ctx, domain.CreateAuditLogInput{
		UserID:     &userID,
		Action:     "member_remove",
		EntityType: domain.AuditEntityOrganization,
		EntityID:   orgID,
		EntityName: orgName,
		Changes: map[string]interface{}{
			"userId": memberUserID.String(),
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
	if !reflect.DeepEqual(before.ServeValue, after.ServeValue) {
		changes = append(changes, domain.AuditChange{Field: "serveValue", OldValue: before.ServeValue, NewValue: after.ServeValue})
	}
	if before.Priority != after.Priority {
		changes = append(changes, domain.AuditChange{Field: "priority", OldValue: before.Priority, NewValue: after.Priority})
	}
	if !reflect.DeepEqual(before.SegmentIDs, after.SegmentIDs) {
		changes = append(changes, domain.AuditChange{Field: "segmentIds", OldValue: before.SegmentIDs, NewValue: after.SegmentIDs})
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
	if !reflect.DeepEqual(before.Rules, after.Rules) {
		changes = append(changes, domain.AuditChange{Field: "rules", OldValue: before.Rules, NewValue: after.Rules})
	}

	return changes
}

// diffEnvironments returns changes between two environments
func (s *AuditService) diffEnvironments(before, after *domain.Environment) domain.AuditChanges {
	var changes domain.AuditChanges

	if before.Name != after.Name {
		changes = append(changes, domain.AuditChange{Field: "name", OldValue: before.Name, NewValue: after.Name})
	}
	if before.Key != after.Key {
		changes = append(changes, domain.AuditChange{Field: "key", OldValue: before.Key, NewValue: after.Key})
	}

	return changes
}

// diffProjects returns changes between two projects
func (s *AuditService) diffProjects(before, after *domain.Project) domain.AuditChanges {
	var changes domain.AuditChanges

	if before.Name != after.Name {
		changes = append(changes, domain.AuditChange{Field: "name", OldValue: before.Name, NewValue: after.Name})
	}

	return changes
}

// diffOrganizations returns changes between two organizations
func (s *AuditService) diffOrganizations(before, after *domain.Organization) domain.AuditChanges {
	var changes domain.AuditChanges

	if before.Name != after.Name {
		changes = append(changes, domain.AuditChange{Field: "name", OldValue: before.Name, NewValue: after.Name})
	}
	if before.Slug != after.Slug {
		changes = append(changes, domain.AuditChange{Field: "slug", OldValue: before.Slug, NewValue: after.Slug})
	}

	return changes
}
