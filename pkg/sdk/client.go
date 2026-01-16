package sdk

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

const (
	defaultBaseURL         = "http://localhost:8080"
	defaultRefreshInterval = 30 * time.Second
	defaultTimeout         = 10 * time.Second
)

// RemoteClient is the LiteGate SDK client for client-side/remote evaluation
type RemoteClient struct {
	sdkKey          string
	baseURL         string
	httpClient      *http.Client
	cache           *FlagCache
	refreshInterval time.Duration
	logger          Logger
	evalCtx         *EvalContext

	mu       sync.RWMutex
	closed   bool
	stopChan chan struct{}
}

// NewRemoteClient creates a new LiteGate SDK client with remote evaluation
func NewRemoteClient(sdkKey string, evalCtx *EvalContext, opts ...Option) (*RemoteClient, error) {
	if sdkKey == "" {
		return nil, fmt.Errorf("SDK key is required")
	}

	c := &RemoteClient{
		sdkKey:          sdkKey,
		baseURL:         defaultBaseURL,
		httpClient:      &http.Client{Timeout: defaultTimeout},
		cache:           NewFlagCache(),
		refreshInterval: defaultRefreshInterval,
		logger:          &DefaultLogger{},
		evalCtx:         evalCtx,
		stopChan:        make(chan struct{}),
	}

	// Apply options
	for _, opt := range opts {
		opt(c)
	}

	// Initial fetch
	if err := c.refresh(); err != nil {
		c.logger.Printf("Failed initial flags fetch: %v", err)
	}

	// Start background refresh
	if c.refreshInterval > 0 {
		go c.refreshLoop()
	}

	return c, nil
}

// BoolValue returns a boolean flag value from internal cache
func (c *RemoteClient) BoolValue(flagKey string, defaultValue bool) bool {
	if cached, ok := c.cache.Get(flagKey); ok {
		if b, ok := cached.Value.(bool); ok {
			return b
		}
	}
	return defaultValue
}

// StringValue returns a string flag value from internal cache
func (c *RemoteClient) StringValue(flagKey string, defaultValue string) string {
	if cached, ok := c.cache.Get(flagKey); ok {
		if s, ok := cached.Value.(string); ok {
			return s
		}
	}
	return defaultValue
}

// NumberValue returns a numeric flag value from internal cache
func (c *RemoteClient) NumberValue(flagKey string, defaultValue float64) float64 {
	if cached, ok := c.cache.Get(flagKey); ok {
		switch v := cached.Value.(type) {
		case float64:
			return v
		case int:
			return float64(v)
		case int64:
			return float64(v)
		}
	}
	return defaultValue
}

// Refresh forces a refresh of cached flags using the current context
func (c *RemoteClient) Refresh() error {
	return c.refresh()
}

func (c *RemoteClient) refresh() error {
	body, err := json.Marshal(c.evalCtx)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", c.baseURL+"/sdk/v1/flags", bytes.NewReader(body))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-SDK-Key", c.sdkKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API error: %s", resp.Status)
	}

	var results map[string]struct {
		Value interface{} `json:"value"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return err
	}

	cached := make(map[string]*CachedFlag)
	now := time.Now()
	for key, res := range results {
		cached[key] = &CachedFlag{
			Key:      key,
			Value:    res.Value,
			CachedAt: now,
		}
	}
	c.cache.SetAll(cached)

	return nil
}

func (c *RemoteClient) refreshLoop() {
	ticker := time.NewTicker(c.refreshInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := c.refresh(); err != nil {
				c.logger.Printf("Failed to refresh flags: %v", err)
			}
		case <-c.stopChan:
			return
		}
	}
}
