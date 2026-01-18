package plugin

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

// mockPlugin is a basic plugin implementation for testing
type mockPlugin struct {
	name    string
	version string
	healthy bool
	initErr error
}

func (p *mockPlugin) Name() string    { return p.name }
func (p *mockPlugin) Version() string { return p.version }
func (p *mockPlugin) Init(config map[string]interface{}) error {
	return p.initErr
}
func (p *mockPlugin) Shutdown() error { return nil }
func (p *mockPlugin) Health() HealthStatus {
	return HealthStatus{Healthy: p.healthy, Message: ""}
}

// mockNotificationChannel implements NotificationChannel
type mockNotificationChannel struct {
	mockPlugin
	channelType string
	sentCount   int
}

func (c *mockNotificationChannel) Type() string { return c.channelType }
func (c *mockNotificationChannel) Send(ctx context.Context, n Notification) error {
	c.sentCount++
	return nil
}

// mockMetricsExporter implements MetricsExporter
type mockMetricsExporter struct {
	mockPlugin
	exporterType string
	counters     map[string]float64
}

func (e *mockMetricsExporter) Type() string { return e.exporterType }
func (e *mockMetricsExporter) Counter(name string, value float64, tags map[string]string) {
	if e.counters == nil {
		e.counters = make(map[string]float64)
	}
	e.counters[name] += value
}
func (e *mockMetricsExporter) Gauge(name string, value float64, tags map[string]string)     {}
func (e *mockMetricsExporter) Histogram(name string, value float64, tags map[string]string) {}
func (e *mockMetricsExporter) Timer(name string, value float64, tags map[string]string)     {}
func (e *mockMetricsExporter) Flush() error                                                 { return nil }

// mockEvaluationHook implements EvaluationHook
type mockEvaluationHook struct {
	mockPlugin
	beforeCalled bool
	afterCalled  bool
}

func (h *mockEvaluationHook) BeforeEvaluation(ctx context.Context, flagKey string, evalCtx map[string]interface{}) (map[string]interface{}, error) {
	h.beforeCalled = true
	return evalCtx, nil
}
func (h *mockEvaluationHook) AfterEvaluation(ctx context.Context, flagKey string, result interface{}, reason string) (interface{}, error) {
	h.afterCalled = true
	return result, nil
}

func TestRegistry_RegisterAndGet(t *testing.T) {
	registry := NewRegistry()

	plugin := &mockPlugin{name: "test-plugin", version: "1.0.0", healthy: true}
	err := registry.Register(plugin)
	assert.NoError(t, err)

	retrieved, ok := registry.Get("test-plugin")
	assert.True(t, ok)
	assert.Equal(t, plugin, retrieved)
}

func TestRegistry_RegisterDuplicate(t *testing.T) {
	registry := NewRegistry()

	plugin1 := &mockPlugin{name: "test-plugin", version: "1.0.0"}
	plugin2 := &mockPlugin{name: "test-plugin", version: "2.0.0"}

	err := registry.Register(plugin1)
	assert.NoError(t, err)

	err = registry.Register(plugin2)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already registered")
}

func TestRegistry_GetNonExistent(t *testing.T) {
	registry := NewRegistry()

	_, ok := registry.Get("nonexistent")
	assert.False(t, ok)
}

func TestRegistry_Unregister(t *testing.T) {
	registry := NewRegistry()

	plugin := &mockPlugin{name: "test-plugin", version: "1.0.0"}
	_ = registry.Register(plugin)

	err := registry.Unregister("test-plugin")
	assert.NoError(t, err)

	_, ok := registry.Get("test-plugin")
	assert.False(t, ok)
}

func TestRegistry_UnregisterNonExistent(t *testing.T) {
	registry := NewRegistry()

	err := registry.Unregister("nonexistent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestRegistry_All(t *testing.T) {
	registry := NewRegistry()

	plugin1 := &mockPlugin{name: "plugin1", version: "1.0.0"}
	plugin2 := &mockPlugin{name: "plugin2", version: "1.0.0"}

	_ = registry.Register(plugin1)
	_ = registry.Register(plugin2)

	all := registry.All()
	assert.Len(t, all, 2)
}

func TestRegistry_NotificationChannel(t *testing.T) {
	registry := NewRegistry()

	slack := &mockNotificationChannel{
		mockPlugin:  mockPlugin{name: "slack-plugin", version: "1.0.0"},
		channelType: "slack",
	}

	err := registry.Register(slack)
	assert.NoError(t, err)

	channel, ok := registry.NotificationChannel("slack")
	assert.True(t, ok)
	assert.Equal(t, slack, channel)

	channels := registry.NotificationChannels()
	assert.Len(t, channels, 1)
}

func TestRegistry_MetricsExporter(t *testing.T) {
	registry := NewRegistry()

	datadog := &mockMetricsExporter{
		mockPlugin:   mockPlugin{name: "datadog-plugin", version: "1.0.0"},
		exporterType: "datadog",
	}

	err := registry.Register(datadog)
	assert.NoError(t, err)

	exporter, ok := registry.MetricsExporter("datadog")
	assert.True(t, ok)
	assert.Equal(t, datadog, exporter)

	exporters := registry.MetricsExporters()
	assert.Len(t, exporters, 1)
}

func TestRegistry_EvaluationHooks(t *testing.T) {
	registry := NewRegistry()

	hook := &mockEvaluationHook{
		mockPlugin: mockPlugin{name: "audit-hook", version: "1.0.0"},
	}

	err := registry.Register(hook)
	assert.NoError(t, err)

	hooks := registry.EvaluationHooks()
	assert.Len(t, hooks, 1)
}

func TestRegistry_RunBeforeEvaluation(t *testing.T) {
	registry := NewRegistry()

	hook := &mockEvaluationHook{
		mockPlugin: mockPlugin{name: "test-hook", version: "1.0.0"},
	}
	_ = registry.Register(hook)

	ctx := context.Background()
	evalCtx := map[string]interface{}{"user": "test"}

	result, err := registry.RunBeforeEvaluation(ctx, "test-flag", evalCtx)
	assert.NoError(t, err)
	assert.Equal(t, evalCtx, result)
	assert.True(t, hook.beforeCalled)
}

func TestRegistry_RunAfterEvaluation(t *testing.T) {
	registry := NewRegistry()

	hook := &mockEvaluationHook{
		mockPlugin: mockPlugin{name: "test-hook", version: "1.0.0"},
	}
	_ = registry.Register(hook)

	ctx := context.Background()

	result, err := registry.RunAfterEvaluation(ctx, "test-flag", true, "rule_match")
	assert.NoError(t, err)
	assert.Equal(t, true, result)
	assert.True(t, hook.afterCalled)
}

func TestRegistry_SendNotification(t *testing.T) {
	registry := NewRegistry()

	slack := &mockNotificationChannel{
		mockPlugin:  mockPlugin{name: "slack", version: "1.0.0"},
		channelType: "slack",
	}
	teams := &mockNotificationChannel{
		mockPlugin:  mockPlugin{name: "teams", version: "1.0.0"},
		channelType: "teams",
	}

	_ = registry.Register(slack)
	_ = registry.Register(teams)

	ctx := context.Background()
	notification := Notification{
		Title:   "Test",
		Message: "Hello",
	}

	err := registry.SendNotification(ctx, notification)
	assert.NoError(t, err)
	assert.Equal(t, 1, slack.sentCount)
	assert.Equal(t, 1, teams.sentCount)
}

func TestRegistry_ExportMetrics(t *testing.T) {
	registry := NewRegistry()

	exporter := &mockMetricsExporter{
		mockPlugin:   mockPlugin{name: "metrics", version: "1.0.0"},
		exporterType: "custom",
	}
	_ = registry.Register(exporter)

	registry.ExportMetrics("test.counter", 1.0, nil, "counter")
	registry.ExportMetrics("test.counter", 2.0, nil, "counter")

	assert.Equal(t, 3.0, exporter.counters["test.counter"])
}

func TestRegistry_InitAll(t *testing.T) {
	registry := NewRegistry()

	plugin1 := &mockPlugin{name: "plugin1", version: "1.0.0"}
	plugin2 := &mockPlugin{name: "plugin2", version: "1.0.0"}

	_ = registry.Register(plugin1)
	_ = registry.Register(plugin2)

	configs := map[string]map[string]interface{}{
		"plugin1": {"key": "value1"},
		"plugin2": {"key": "value2"},
	}

	err := registry.InitAll(configs)
	assert.NoError(t, err)
}

func TestRegistry_ShutdownAll(t *testing.T) {
	registry := NewRegistry()

	plugin1 := &mockPlugin{name: "plugin1", version: "1.0.0"}
	plugin2 := &mockPlugin{name: "plugin2", version: "1.0.0"}

	_ = registry.Register(plugin1)
	_ = registry.Register(plugin2)

	err := registry.ShutdownAll()
	assert.NoError(t, err)
}

func TestRegistry_Health(t *testing.T) {
	registry := NewRegistry()

	plugin1 := &mockPlugin{name: "healthy", version: "1.0.0", healthy: true}
	plugin2 := &mockPlugin{name: "unhealthy", version: "1.0.0", healthy: false}

	_ = registry.Register(plugin1)
	_ = registry.Register(plugin2)

	health := registry.Health()
	assert.True(t, health["healthy"].Healthy)
	assert.False(t, health["unhealthy"].Healthy)
}

func TestRegistry_UnregisterTypedPlugin(t *testing.T) {
	registry := NewRegistry()

	channel := &mockNotificationChannel{
		mockPlugin:  mockPlugin{name: "slack", version: "1.0.0"},
		channelType: "slack",
	}
	_ = registry.Register(channel)

	// Verify registered
	_, ok := registry.NotificationChannel("slack")
	assert.True(t, ok)

	// Unregister
	_ = registry.Unregister("slack")

	// Verify removed from typed registry
	_, ok = registry.NotificationChannel("slack")
	assert.False(t, ok)

	channels := registry.NotificationChannels()
	assert.Len(t, channels, 0)
}
