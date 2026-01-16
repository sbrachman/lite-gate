package sdk

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/litegate/lite-gate/internal/engine"
	"github.com/litegate/lite-gate/internal/evaluation"
)

// FlagDefinition - alias/wrapper.
// Ideally we use evaluation.FlagDefinition, but for SDK usage simplicity (if exposed) we might alias it.
// user asked not to delete features. If FlagDefinition was public, deleting it breaks API.
// It was not exported (internal to this file? No, it starts with Uppercase).
// It was exported. We should type alias it or embed it.

type FlagDefinition = evaluation.FlagDefinition

// LocalClient handles local evaluation of feature flags
type LocalClient struct {
	sdkKey          string
	baseURL         string
	httpClient      *http.Client
	definitions     map[string]evaluation.FlagDefinition
	evaluator       *evaluation.Evaluator
	refreshInterval time.Duration
	logger          Logger

	mu       sync.RWMutex
	closed   bool
	stopChan chan struct{}
}

// NewLocalClient creates a new LiteGate SDK client with local evaluation
func NewLocalClient(sdkKey string, opts ...Option) (*LocalClient, error) {
	if sdkKey == "" {
		return nil, fmt.Errorf("SDK key is required")
	}

	c := &LocalClient{
		sdkKey:          sdkKey,
		baseURL:         defaultBaseURL,
		httpClient:      &http.Client{Timeout: defaultTimeout},
		evaluator:       evaluation.NewEvaluator(engine.New()),
		refreshInterval: defaultRefreshInterval,
		logger:          &DefaultLogger{},
		stopChan:        make(chan struct{}),
		definitions:     make(map[string]evaluation.FlagDefinition),
	}

	// Apply options
	for _, opt := range opts {
		opt(c)
	}

	// Initial fetch
	if err := c.refresh(); err != nil {
		c.logger.Printf("Failed initial rules fetch: %v", err)
	}

	// Start background refresh
	if c.refreshInterval > 0 {
		go c.refreshLoop()
	}

	return c, nil
}

// BoolValue evaluates a boolean flag locally
func (c *LocalClient) BoolValue(ctx context.Context, flagKey string, defaultValue bool, evalCtx *EvalContext) bool {
	val, err := c.evaluate(ctx, flagKey, evalCtx)
	if err != nil {
		c.logger.Printf("Error evaluating flag %s: %v", flagKey, err)
		return defaultValue
	}
	if b, ok := val.(bool); ok {
		return b
	}
	return defaultValue
}

// StringValue evaluates a string flag locally
func (c *LocalClient) StringValue(ctx context.Context, flagKey string, defaultValue string, evalCtx *EvalContext) string {
	val, err := c.evaluate(ctx, flagKey, evalCtx)
	if err != nil {
		return defaultValue
	}
	if s, ok := val.(string); ok {
		return s
	}
	return defaultValue
}

// Other Value methods... (Int, Number, JSON)

func (c *LocalClient) evaluate(ctx context.Context, flagKey string, evalCtx *EvalContext) (interface{}, error) {
	c.mu.RLock()
	def, ok := c.definitions[flagKey]
	c.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("flag %s not found", flagKey)
	}

	// Determine environment ID from definitions
	var envIDStr string
	for eid := range def.Environments {
		envIDStr = eid
		break
	}

	envSettings, ok := def.Environments[envIDStr]
	if !ok || !envSettings.Enabled {
		return def.DefaultValue, nil
	}

	// Build Attributes
	attributes := c.evaluator.BuildAttributes(evalCtx.ToEvaluationContext())

	// Evaluate Rules using shared evaluator
	// Note: LocalClient currently doesn't support Segments, passing nil
	matchedRule, err := c.evaluator.EvaluateRules(ctx, def.Key, def.HashingAttribute, def.Rules, attributes, nil)
	if err != nil {
		// Log error?
		return def.DefaultValue, nil
	}

	if matchedRule != nil {
		// Find variation
		for _, v := range def.Variations {
			if v.ID == matchedRule.VariationID {
				return v.Value, nil
			}
		}
	}

	return def.DefaultValue, nil
}

func (c *LocalClient) refresh() error {
	req, err := http.NewRequest("GET", c.baseURL+"/sdk/v1/definitions", nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-SDK-Key", c.sdkKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to fetch definitions: %s", resp.Status)
	}

	var defs []evaluation.FlagDefinition
	if err := json.NewDecoder(resp.Body).Decode(&defs); err != nil {
		return err
	}

	newDefs := make(map[string]evaluation.FlagDefinition)
	for _, d := range defs {
		newDefs[d.Key] = d
	}

	c.mu.Lock()
	c.definitions = newDefs
	c.mu.Unlock()

	return nil
}

func (c *LocalClient) refreshLoop() {
	ticker := time.NewTicker(c.refreshInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := c.refresh(); err != nil {
				c.logger.Printf("Background refresh failed: %v", err)
			}
		case <-c.stopChan:
			return
		}
	}
}
