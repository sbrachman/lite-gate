package plugin

import (
	"context"
	"fmt"
	"sync"

	"github.com/litegate/lite-gate/internal/logger"
)

// Registry manages plugin registration and lifecycle.
type Registry struct {
	mu sync.RWMutex

	// Registered plugins by name
	plugins map[string]Plugin

	// Typed plugin registries
	authProviders        map[string]AuthProvider
	storageBackends      map[string]StorageBackend
	notificationChannels map[string]NotificationChannel
	metricsExporters     map[string]MetricsExporter
	auditDestinations    map[string]AuditDestination
	evaluationHooks      []EvaluationHook
}

// NewRegistry creates a new plugin registry.
func NewRegistry() *Registry {
	return &Registry{
		plugins:              make(map[string]Plugin),
		authProviders:        make(map[string]AuthProvider),
		storageBackends:      make(map[string]StorageBackend),
		notificationChannels: make(map[string]NotificationChannel),
		metricsExporters:     make(map[string]MetricsExporter),
		auditDestinations:    make(map[string]AuditDestination),
		evaluationHooks:      make([]EvaluationHook, 0),
	}
}

// Register registers a plugin with the registry.
func (r *Registry) Register(p Plugin) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	name := p.Name()
	if _, exists := r.plugins[name]; exists {
		return fmt.Errorf("plugin %q already registered", name)
	}

	r.plugins[name] = p

	// Register by type
	switch v := p.(type) {
	case AuthProvider:
		r.authProviders[v.Type()] = v
		logger.Info("Registered auth provider plugin", "name", name, "type", v.Type())
	case StorageBackend:
		r.storageBackends[v.Type()] = v
		logger.Info("Registered storage backend plugin", "name", name, "type", v.Type())
	case NotificationChannel:
		r.notificationChannels[v.Type()] = v
		logger.Info("Registered notification channel plugin", "name", name, "type", v.Type())
	case MetricsExporter:
		r.metricsExporters[v.Type()] = v
		logger.Info("Registered metrics exporter plugin", "name", name, "type", v.Type())
	case AuditDestination:
		r.auditDestinations[v.Type()] = v
		logger.Info("Registered audit destination plugin", "name", name, "type", v.Type())
	case EvaluationHook:
		r.evaluationHooks = append(r.evaluationHooks, v)
		logger.Info("Registered evaluation hook plugin", "name", name)
	default:
		logger.Info("Registered generic plugin", "name", name)
	}

	return nil
}

// Unregister removes a plugin from the registry.
func (r *Registry) Unregister(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	p, exists := r.plugins[name]
	if !exists {
		return fmt.Errorf("plugin %q not found", name)
	}

	// Remove from typed registries
	switch v := p.(type) {
	case AuthProvider:
		delete(r.authProviders, v.Type())
	case StorageBackend:
		delete(r.storageBackends, v.Type())
	case NotificationChannel:
		delete(r.notificationChannels, v.Type())
	case MetricsExporter:
		delete(r.metricsExporters, v.Type())
	case AuditDestination:
		delete(r.auditDestinations, v.Type())
	case EvaluationHook:
		hooks := make([]EvaluationHook, 0, len(r.evaluationHooks)-1)
		for _, h := range r.evaluationHooks {
			if h.Name() != name {
				hooks = append(hooks, h)
			}
		}
		r.evaluationHooks = hooks
	}

	delete(r.plugins, name)
	logger.Info("Unregistered plugin", "name", name)

	return nil
}

// Get returns a plugin by name.
func (r *Registry) Get(name string) (Plugin, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.plugins[name]
	return p, ok
}

// All returns all registered plugins.
func (r *Registry) All() []Plugin {
	r.mu.RLock()
	defer r.mu.RUnlock()

	plugins := make([]Plugin, 0, len(r.plugins))
	for _, p := range r.plugins {
		plugins = append(plugins, p)
	}
	return plugins
}

// AuthProvider returns an auth provider by type.
func (r *Registry) AuthProvider(providerType string) (AuthProvider, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.authProviders[providerType]
	return p, ok
}

// AuthProviders returns all registered auth providers.
func (r *Registry) AuthProviders() []AuthProvider {
	r.mu.RLock()
	defer r.mu.RUnlock()

	providers := make([]AuthProvider, 0, len(r.authProviders))
	for _, p := range r.authProviders {
		providers = append(providers, p)
	}
	return providers
}

// StorageBackend returns a storage backend by type.
func (r *Registry) StorageBackend(backendType string) (StorageBackend, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	b, ok := r.storageBackends[backendType]
	return b, ok
}

// NotificationChannel returns a notification channel by type.
func (r *Registry) NotificationChannel(channelType string) (NotificationChannel, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.notificationChannels[channelType]
	return c, ok
}

// NotificationChannels returns all registered notification channels.
func (r *Registry) NotificationChannels() []NotificationChannel {
	r.mu.RLock()
	defer r.mu.RUnlock()

	channels := make([]NotificationChannel, 0, len(r.notificationChannels))
	for _, c := range r.notificationChannels {
		channels = append(channels, c)
	}
	return channels
}

// MetricsExporter returns a metrics exporter by type.
func (r *Registry) MetricsExporter(exporterType string) (MetricsExporter, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.metricsExporters[exporterType]
	return e, ok
}

// MetricsExporters returns all registered metrics exporters.
func (r *Registry) MetricsExporters() []MetricsExporter {
	r.mu.RLock()
	defer r.mu.RUnlock()

	exporters := make([]MetricsExporter, 0, len(r.metricsExporters))
	for _, e := range r.metricsExporters {
		exporters = append(exporters, e)
	}
	return exporters
}

// AuditDestination returns an audit destination by type.
func (r *Registry) AuditDestination(destType string) (AuditDestination, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	d, ok := r.auditDestinations[destType]
	return d, ok
}

// AuditDestinations returns all registered audit destinations.
func (r *Registry) AuditDestinations() []AuditDestination {
	r.mu.RLock()
	defer r.mu.RUnlock()

	destinations := make([]AuditDestination, 0, len(r.auditDestinations))
	for _, d := range r.auditDestinations {
		destinations = append(destinations, d)
	}
	return destinations
}

// EvaluationHooks returns all registered evaluation hooks.
func (r *Registry) EvaluationHooks() []EvaluationHook {
	r.mu.RLock()
	defer r.mu.RUnlock()

	hooks := make([]EvaluationHook, len(r.evaluationHooks))
	copy(hooks, r.evaluationHooks)
	return hooks
}

// InitAll initializes all registered plugins with their configurations.
func (r *Registry) InitAll(configs map[string]map[string]interface{}) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for name, p := range r.plugins {
		config := configs[name]
		if config == nil {
			config = make(map[string]interface{})
		}

		if err := p.Init(config); err != nil {
			return fmt.Errorf("failed to initialize plugin %q: %w", name, err)
		}
		logger.Info("Initialized plugin", "name", name)
	}

	return nil
}

// ShutdownAll gracefully shuts down all registered plugins.
func (r *Registry) ShutdownAll() error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var errs []error
	for name, p := range r.plugins {
		if err := p.Shutdown(); err != nil {
			errs = append(errs, fmt.Errorf("plugin %q: %w", name, err))
			logger.Error("Failed to shutdown plugin", "name", name, "error", err)
		} else {
			logger.Info("Shutdown plugin", "name", name)
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("errors during shutdown: %v", errs)
	}
	return nil
}

// Health returns the health status of all plugins.
func (r *Registry) Health() map[string]HealthStatus {
	r.mu.RLock()
	defer r.mu.RUnlock()

	status := make(map[string]HealthStatus)
	for name, p := range r.plugins {
		status[name] = p.Health()
	}
	return status
}

// RunBeforeEvaluation runs all evaluation hooks before evaluation.
func (r *Registry) RunBeforeEvaluation(
	ctx context.Context,
	flagKey string,
	evalCtx map[string]interface{},
) (map[string]interface{}, error) {
	r.mu.RLock()
	hooks := r.evaluationHooks
	r.mu.RUnlock()

	result := evalCtx
	for _, hook := range hooks {
		var err error
		result, err = hook.BeforeEvaluation(ctx, flagKey, result)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}

// RunAfterEvaluation runs all evaluation hooks after evaluation.
func (r *Registry) RunAfterEvaluation(
	ctx context.Context,
	flagKey string,
	value interface{},
	reason string,
) (interface{}, error) {
	r.mu.RLock()
	hooks := r.evaluationHooks
	r.mu.RUnlock()

	result := value
	for _, hook := range hooks {
		var err error
		result, err = hook.AfterEvaluation(ctx, flagKey, result, reason)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}

// SendNotification sends a notification through all registered channels.
func (r *Registry) SendNotification(ctx context.Context, notification Notification) error {
	r.mu.RLock()
	channels := r.notificationChannels
	r.mu.RUnlock()

	var errs []error
	for name, channel := range channels {
		if err := channel.Send(ctx, notification); err != nil {
			errs = append(errs, fmt.Errorf("channel %q: %w", name, err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("notification errors: %v", errs)
	}
	return nil
}

// ExportMetrics exports metrics through all registered exporters.
func (r *Registry) ExportMetrics(name string, value float64, tags map[string]string, metricType string) {
	r.mu.RLock()
	exporters := r.metricsExporters
	r.mu.RUnlock()

	for _, exporter := range exporters {
		switch metricType {
		case "counter":
			exporter.Counter(name, value, tags)
		case "gauge":
			exporter.Gauge(name, value, tags)
		case "histogram":
			exporter.Histogram(name, value, tags)
		case "timer":
			exporter.Timer(name, value, tags)
		}
	}
}
