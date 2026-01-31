package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/litegate/lite-gate/internal/domain"
)

// DBExecutor defines common database operations for both Pool and Tx
type DBExecutor interface {
	Exec(ctx context.Context, sql string, arguments ...interface{}) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row
}

// Transactor defines the interface for database transactions
type Transactor interface {
	Transaction(ctx context.Context, fn func(tx DBExecutor) error) error
}

// ProjectRepository defines the interface for project persistence
type ProjectRepository interface {
	Create(ctx context.Context, input domain.CreateProjectInput) (*domain.Project, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error)
	GetByKey(ctx context.Context, key string) (*domain.Project, error)
	List(ctx context.Context) ([]domain.Project, error)
	ListByOrganization(ctx context.Context, orgID uuid.UUID) ([]domain.Project, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Project, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateProjectInput) (*domain.Project, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// EnvironmentRepository defines the interface for environment persistence
type EnvironmentRepository interface {
	Create(ctx context.Context, input domain.CreateEnvironmentInput) (*domain.Environment, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Environment, error)
	GetBySDKKey(ctx context.Context, sdkKey string) (*domain.Environment, error)
	GetByClientKey(ctx context.Context, clientKey string) (*domain.Environment, error)
	ListByProject(ctx context.Context, projectID uuid.UUID) ([]domain.Environment, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateEnvironmentInput) (*domain.Environment, error)
	RotateSDKKey(ctx context.Context, id uuid.UUID) (*domain.Environment, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// FlagRepository defines the interface for flag persistence
type FlagRepository interface {
	Create(ctx context.Context, input domain.CreateFlagInput) (*domain.Flag, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Flag, error)
	GetByKey(ctx context.Context, projectID uuid.UUID, key string) (*domain.Flag, error)
	ListByProject(ctx context.Context, projectID uuid.UUID) ([]domain.Flag, error)
	ListByProjectPaginated(ctx context.Context, projectID uuid.UUID, pagination domain.PaginationInput, includeDeleted bool) (domain.PaginatedResult[domain.Flag], error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateFlagInput) (*domain.Flag, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Restore(ctx context.Context, id uuid.UUID) error
	ListByProjectWithFilter(ctx context.Context, projectID uuid.UUID, includeDeleted bool) ([]domain.Flag, error)

	// Environment-specific operations
	GetFlagEnvironment(ctx context.Context, flagID, envID uuid.UUID) (*domain.FlagEnvironment, error)
	SetFlagEnabled(ctx context.Context, flagID, envID uuid.UUID, enabled bool) error
	SetRolloutPercentage(ctx context.Context, flagID, envID uuid.UUID, percentage *int) error

	// For SDK - get all flags for an environment
	ListByEnvironment(ctx context.Context, envID uuid.UUID) ([]domain.FlagWithEnvironment, error)
	GetFlagsWithRules(ctx context.Context, envID uuid.UUID) ([]domain.FlagWithRules, error)
}

// RuleRepository defines the interface for rule persistence
type RuleRepository interface {
	Create(ctx context.Context, input domain.CreateRuleInput) (*domain.Rule, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Rule, error)
	ListByFlagAndEnv(ctx context.Context, flagID, envID uuid.UUID) ([]domain.Rule, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateRuleInput) (*domain.Rule, error)
	Reorder(ctx context.Context, flagID, envID uuid.UUID, ruleIDs []uuid.UUID) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// SegmentRepository defines the interface for segment persistence
type SegmentRepository interface {
	Create(ctx context.Context, input domain.CreateSegmentInput) (*domain.Segment, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Segment, error)
	GetByKey(ctx context.Context, projectID uuid.UUID, key string) (*domain.Segment, error)
	ListByProject(ctx context.Context, projectID uuid.UUID) ([]domain.Segment, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateSegmentInput) (*domain.Segment, error)
	Delete(ctx context.Context, id uuid.UUID) error
	GetByIDs(ctx context.Context, ids []uuid.UUID) ([]domain.Segment, error)
}

// UserRepository defines the interface for user persistence
type UserRepository interface {
	Create(ctx context.Context, input domain.CreateUserInput) (*domain.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByEmailWithPassword(ctx context.Context, email string) (*domain.User, error)
	GetByProvider(ctx context.Context, provider, providerID string) (*domain.User, error)
	CreateWithPassword(ctx context.Context, email, name, passwordHash string) (*domain.User, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateUserInput) (*domain.User, error)
	UpdateLastLogin(ctx context.Context, id uuid.UUID) error
	WithTransaction(tx DBExecutor) UserRepository
}

// AuditLogRepository defines the interface for audit log persistence
type AuditLogRepository interface {
	Create(ctx context.Context, input domain.CreateAuditLogInput) (*domain.AuditLog, error)
	ListByEntity(ctx context.Context, entityType domain.AuditEntityType, entityID uuid.UUID, limit int) ([]domain.AuditLog, error)
	ListByFlag(ctx context.Context, flagID uuid.UUID, limit int) ([]domain.AuditLog, error)
	ListByProject(ctx context.Context, projectID uuid.UUID, limit int) ([]domain.AuditLog, error)
	ListRecent(ctx context.Context, limit int) ([]domain.AuditLog, error)
}

// OrganizationRepository defines the interface for organization persistence
type OrganizationRepository interface {
	Create(ctx context.Context, input domain.CreateOrganizationInput) (*domain.Organization, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Organization, error)
	GetBySlug(ctx context.Context, slug string) (*domain.Organization, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Organization, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateOrganizationInput) (*domain.Organization, error)
	Delete(ctx context.Context, id uuid.UUID) error

	// Member management
	AddMember(ctx context.Context, orgID uuid.UUID, input domain.AddOrganizationMemberInput) (*domain.OrganizationMember, error)
	GetMember(ctx context.Context, orgID, userID uuid.UUID) (*domain.OrganizationMember, error)
	ListMembers(ctx context.Context, orgID uuid.UUID) ([]domain.OrganizationMember, error)
	UpdateMemberRole(ctx context.Context, orgID, userID uuid.UUID, role domain.OrganizationRole) error
	RemoveMember(ctx context.Context, orgID, userID uuid.UUID) error
	GetUserRole(ctx context.Context, orgID, userID uuid.UUID) (*domain.OrganizationRole, error)
	WithTransaction(tx DBExecutor) OrganizationRepository
}

// ProjectMemberRepository defines the interface for project member persistence
type ProjectMemberRepository interface {
	AddMember(ctx context.Context, projectID uuid.UUID, input domain.AddProjectMemberInput) (*domain.ProjectMember, error)
	GetMember(ctx context.Context, projectID, userID uuid.UUID) (*domain.ProjectMember, error)
	ListMembers(ctx context.Context, projectID uuid.UUID) ([]domain.ProjectMember, error)
	UpdateMemberRole(ctx context.Context, projectID, userID uuid.UUID, role domain.ProjectRole) error
	RemoveMember(ctx context.Context, projectID, userID uuid.UUID) error
	GetUserRole(ctx context.Context, projectID, userID uuid.UUID) (*domain.ProjectRole, error)
}

// PermissionRepository defines the interface for permission checking
type PermissionRepository interface {
	GetUserPermissions(ctx context.Context, userID, orgID uuid.UUID, projectID *uuid.UUID) (*domain.UserPermissions, error)
	CanAccessOrganization(ctx context.Context, userID, orgID uuid.UUID) (bool, error)
	CanAccessProject(ctx context.Context, userID, projectID uuid.UUID) (bool, error)
}

// FlagVersionRepository defines the interface for flag version persistence
type FlagVersionRepository interface {
	Create(ctx context.Context, input domain.CreateFlagVersionInput) (*domain.FlagVersion, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.FlagVersion, error)
	GetByVersion(ctx context.Context, flagID uuid.UUID, version int) (*domain.FlagVersion, error)
	GetLatestVersion(ctx context.Context, flagID uuid.UUID) (int, error)
	ListByFlag(ctx context.Context, flagID uuid.UUID, limit int) ([]domain.FlagVersion, error)
}

// ScheduledChangeRepository defines the interface for scheduled change persistence
type ScheduledChangeRepository interface {
	Create(ctx context.Context, input domain.CreateScheduledChangeInput) (*domain.ScheduledChange, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.ScheduledChange, error)
	ListByFlag(ctx context.Context, flagID uuid.UUID, limit int) ([]domain.ScheduledChange, error)
	ListPending(ctx context.Context, before time.Time) ([]domain.ScheduledChange, error)
	Cancel(ctx context.Context, id uuid.UUID) error
	MarkExecuted(ctx context.Context, id uuid.UUID) error
	MarkFailed(ctx context.Context, id uuid.UUID, errorMsg string) error
}

// WebhookRepository defines the interface for webhook persistence
type WebhookRepository interface {
	Create(ctx context.Context, input domain.CreateWebhookInput) (*domain.Webhook, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Webhook, error)
	ListByProject(ctx context.Context, projectID uuid.UUID) ([]domain.Webhook, error)
	ListByProjectAndEvent(ctx context.Context, projectID uuid.UUID, event domain.WebhookEventType) ([]domain.Webhook, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateWebhookInput) (*domain.Webhook, error)
	Delete(ctx context.Context, id uuid.UUID) error

	// Delivery tracking
	CreateDelivery(ctx context.Context, delivery *domain.WebhookDelivery) error
	UpdateDelivery(ctx context.Context, id uuid.UUID, status int, body string, success bool) error
	ListDeliveries(ctx context.Context, webhookID uuid.UUID, limit int) ([]domain.WebhookDelivery, error)
}

// AnalyticsRepository defines the interface for analytics persistence
type AnalyticsRepository interface {
	// UpsertSummary upserts an aggregated summary
	UpsertSummary(ctx context.Context, flagID, envID uuid.UUID, periodStart time.Time, periodType domain.PeriodType, evaluations int64, variation string, reason string) error

	// BatchUpsertSummaries upserts multiple aggregated summaries
	BatchUpsertSummaries(ctx context.Context, rows []domain.SummaryRow) error

	// GetFlagStats returns aggregated statistics for a flag
	GetFlagStats(ctx context.Context, flagID, envID uuid.UUID, startTime, endTime time.Time) (*domain.EvaluationStats, error)

	// GetProjectSummary returns a summary for a project (optionally filtered by environment)
	GetProjectSummary(ctx context.Context, projectID uuid.UUID, envID *uuid.UUID, startTime, endTime time.Time) (*domain.AnalyticsSummary, error)

	// GetTopFlags returns top flags by usage (optionally filtered by environment)
	GetTopFlags(ctx context.Context, projectID uuid.UUID, envID *uuid.UUID, startTime, endTime time.Time, limit int) ([]domain.FlagUsage, error)

	// GetEvaluationTimeSeries returns evaluation counts over time
	GetEvaluationTimeSeries(ctx context.Context, flagID, envID uuid.UUID, startTime, endTime time.Time, granularity domain.PeriodType) ([]domain.TimeSeriesPoint, error)

	// DeleteOldSummaries deletes summaries older than the retention period
	DeleteOldSummaries(ctx context.Context, before time.Time) (int64, error)

	// AggregateHourlyToDaily rolls up hourly summaries into daily summaries
	AggregateHourlyToDaily(ctx context.Context, before time.Time) error
}
