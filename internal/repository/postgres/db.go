package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/litegate/lite-gate/internal/repository"
)

// DB wraps a PostgreSQL connection pool and providing transaction support
type DB struct {
	Pool     *pgxpool.Pool
	Executor repository.DBExecutor
}

// New creates a new database connection pool
func New(ctx context.Context, databaseURL string) (*DB, error) {
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database URL: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Test the connection
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &DB{
		Pool:     pool,
		Executor: pool,
	}, nil
}

// Transaction executes the given function within a database transaction.
func (db *DB) Transaction(ctx context.Context, fn func(txExecutor repository.DBExecutor) error) error {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if err := fn(tx); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// Close closes the database connection pool
func (db *DB) Close() {
	db.Pool.Close()
}

// Repositories holds all repository implementations
type Repositories struct {
	DB               *DB
	Projects         repository.ProjectRepository
	Environments     repository.EnvironmentRepository
	Flags            repository.FlagRepository
	Rules            repository.RuleRepository
	Segments         repository.SegmentRepository
	Users            repository.UserRepository
	AuditLogs        repository.AuditLogRepository
	Organizations    repository.OrganizationRepository
	ProjectMembers   repository.ProjectMemberRepository
	Permissions      repository.PermissionRepository
	FlagVersions     repository.FlagVersionRepository
	ScheduledChanges repository.ScheduledChangeRepository
	Webhooks         repository.WebhookRepository
	Analytics        repository.AnalyticsRepository
}

// NewRepositories creates all repositories
func NewRepositories(db *DB) *Repositories {
	return &Repositories{
		DB:               db,
		Projects:         NewProjectRepository(db),
		Environments:     NewEnvironmentRepository(db),
		Flags:            NewFlagRepository(db),
		Rules:            NewRuleRepository(db),
		Segments:         NewSegmentRepository(db),
		Users:            NewUserRepository(db),
		AuditLogs:        NewAuditLogRepository(db),
		Organizations:    NewOrganizationRepository(db),
		ProjectMembers:   NewProjectMemberRepository(db),
		Permissions:      NewPermissionRepository(db),
		FlagVersions:     NewFlagVersionRepository(db),
		ScheduledChanges: NewScheduledChangeRepository(db),
		Webhooks:         NewWebhookRepository(db),
		Analytics:        NewAnalyticsRepository(db),
	}
}
