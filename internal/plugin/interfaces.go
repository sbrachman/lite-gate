// Package plugin provides the plugin architecture for LiteGate.
// It defines interfaces for extending LiteGate functionality without
// modifying core code.
package plugin

import (
	"context"

	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/repository"
)

// Plugin is the base interface that all plugins must implement.
type Plugin interface {
	// Name returns the unique name of the plugin.
	Name() string

	// Version returns the plugin version.
	Version() string

	// Init initializes the plugin with the given configuration.
	Init(config map[string]interface{}) error

	// Shutdown gracefully shuts down the plugin.
	Shutdown() error

	// Health returns the health status of the plugin.
	Health() HealthStatus
}

// HealthStatus represents the health status of a plugin.
type HealthStatus struct {
	Healthy bool   `json:"healthy"`
	Message string `json:"message,omitempty"`
}

// AuthProvider is an extension point for custom authentication providers.
// Implement this interface to add support for LDAP, SAML, OIDC, etc.
type AuthProvider interface {
	Plugin

	// Type returns the authentication type (e.g., "ldap", "saml", "oidc").
	Type() string

	// Authenticate authenticates a user with the given credentials.
	Authenticate(ctx context.Context, credentials Credentials) (*AuthResult, error)

	// GetAuthURL returns the URL to redirect to for OAuth/OIDC flows.
	// Returns empty string if not applicable.
	GetAuthURL(state string) string

	// HandleCallback processes the callback from OAuth/OIDC providers.
	HandleCallback(ctx context.Context, code, state string) (*AuthResult, error)
}

// Credentials represents authentication credentials.
type Credentials struct {
	Username string
	Password string
	Token    string
	Provider string
	Extra    map[string]interface{}
}

// AuthResult represents the result of authentication.
type AuthResult struct {
	User        *domain.User
	AccessToken string
	ExpiresIn   int
	Extra       map[string]interface{}
}

// StorageBackend is an extension point for custom storage backends.
// Implement this interface to add support for MySQL, MongoDB, etc.
type StorageBackend interface {
	Plugin

	// Type returns the storage type (e.g., "mysql", "mongodb").
	Type() string

	// FlagRepository returns a flag repository implementation.
	FlagRepository() repository.FlagRepository

	// RuleRepository returns a rule repository implementation.
	RuleRepository() repository.RuleRepository

	// SegmentRepository returns a segment repository implementation.
	SegmentRepository() repository.SegmentRepository

	// EnvironmentRepository returns an environment repository implementation.
	EnvironmentRepository() repository.EnvironmentRepository

	// ProjectRepository returns a project repository implementation.
	ProjectRepository() repository.ProjectRepository

	// UserRepository returns a user repository implementation.
	UserRepository() repository.UserRepository

	// AuditLogRepository returns an audit log repository implementation.
	AuditLogRepository() repository.AuditLogRepository
}

// NotificationChannel is an extension point for notification delivery.
// Implement this interface to add support for Slack, Teams, PagerDuty, etc.
type NotificationChannel interface {
	Plugin

	// Type returns the notification channel type (e.g., "slack", "teams").
	Type() string

	// Send sends a notification.
	Send(ctx context.Context, notification Notification) error
}

// Notification represents a notification to be sent.
type Notification struct {
	Title    string
	Message  string
	Severity string // info, warning, error
	Tags     map[string]string
	Extra    map[string]interface{}
}

// MetricsExporter is an extension point for metrics export.
// Implement this interface to add support for DataDog, CloudWatch, etc.
type MetricsExporter interface {
	Plugin

	// Type returns the metrics exporter type (e.g., "datadog", "cloudwatch").
	Type() string

	// Counter increments a counter metric.
	Counter(name string, value float64, tags map[string]string)

	// Gauge sets a gauge metric.
	Gauge(name string, value float64, tags map[string]string)

	// Histogram records a histogram metric.
	Histogram(name string, value float64, tags map[string]string)

	// Timer records a timer metric.
	Timer(name string, value float64, tags map[string]string)

	// Flush flushes any buffered metrics.
	Flush() error
}

// AuditDestination is an extension point for audit log destinations.
// Implement this interface to add support for S3, Elasticsearch, etc.
type AuditDestination interface {
	Plugin

	// Type returns the audit destination type (e.g., "s3", "elasticsearch").
	Type() string

	// Write writes an audit log entry.
	Write(ctx context.Context, entry domain.AuditLog) error

	// Flush flushes any buffered entries.
	Flush() error
}

// EvaluationHook is an extension point for hooking into flag evaluation.
// Implement this interface to add custom logic before/after evaluation.
type EvaluationHook interface {
	Plugin

	// BeforeEvaluation is called before flag evaluation.
	// It can modify the context or short-circuit evaluation.
	BeforeEvaluation(ctx context.Context, flagKey string, evalCtx map[string]interface{}) (map[string]interface{}, error)

	// AfterEvaluation is called after flag evaluation.
	// It can modify the result or perform side effects (logging, analytics).
	AfterEvaluation(ctx context.Context, flagKey string, result interface{}, reason string) (interface{}, error)
}
