package sdk

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// StreamEvent represents an SSE event from the server.
type StreamEvent struct {
	Type string                 `json:"type"`
	Data map[string]interface{} `json:"data"`
}

// StreamingClient handles SSE streaming for real-time flag updates.
type StreamingClient struct {
	sdkKey     string
	baseURL    string
	httpClient *http.Client
	logger     Logger

	onEvent func(StreamEvent)
	onError func(error)

	mu         sync.RWMutex
	connected  bool
	ctx        context.Context
	cancel     context.CancelFunc
	reconnects int
}

// StreamingOption configures the streaming client.
type StreamingOption func(*StreamingClient)

// WithStreamingLogger sets a custom logger for streaming events.
func WithStreamingLogger(logger Logger) StreamingOption {
	return func(c *StreamingClient) {
		c.logger = logger
	}
}

// WithOnEvent sets the callback for stream events.
func WithOnEvent(fn func(StreamEvent)) StreamingOption {
	return func(c *StreamingClient) {
		c.onEvent = fn
	}
}

// WithOnError sets the callback for stream errors.
func WithOnError(fn func(error)) StreamingOption {
	return func(c *StreamingClient) {
		c.onError = fn
	}
}

// NewStreamingClient creates a new streaming client for real-time updates.
func NewStreamingClient(sdkKey, baseURL string, opts ...StreamingOption) *StreamingClient {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	c := &StreamingClient{
		sdkKey:  sdkKey,
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 0, // No timeout for streaming
		},
		logger: &DefaultLogger{},
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

// Start begins listening for SSE events.
func (c *StreamingClient) Start(ctx context.Context) error {
	c.mu.Lock()
	if c.connected {
		c.mu.Unlock()
		return nil
	}
	c.ctx, c.cancel = context.WithCancel(ctx)
	c.mu.Unlock()

	go c.connectLoop()

	return nil
}

// Stop stops the streaming connection.
func (c *StreamingClient) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.cancel != nil {
		c.cancel()
	}
	c.connected = false
}

// IsConnected returns whether the streaming client is connected.
func (c *StreamingClient) IsConnected() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.connected
}

func (c *StreamingClient) connectLoop() {
	backoff := time.Second

	for {
		c.mu.RLock()
		ctx := c.ctx
		c.mu.RUnlock()

		select {
		case <-ctx.Done():
			return
		default:
		}

		err := c.connect(ctx)
		if err != nil {
			if c.onError != nil {
				c.onError(err)
			}
			c.logger.Printf("Stream connection error: %v, reconnecting in %v", err, backoff)
		}

		c.mu.Lock()
		c.connected = false
		c.reconnects++
		c.mu.Unlock()

		// Exponential backoff with max of 30 seconds
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}

		backoff = min(backoff*2, 30*time.Second)
	}
}

func (c *StreamingClient) connect(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/sdk/v1/stream", nil)
	if err != nil {
		return err
	}

	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("X-SDK-Key", c.sdkKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %s", resp.Status)
	}

	c.mu.Lock()
	c.connected = true
	c.reconnects = 0
	c.mu.Unlock()

	c.logger.Printf("Connected to stream")

	reader := bufio.NewReader(resp.Body)
	var event StreamEvent
	var data strings.Builder

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		line, err := reader.ReadString('\n')
		if err != nil {
			return err
		}

		line = strings.TrimSpace(line)

		if line == "" {
			// Empty line = end of event
			if data.Len() > 0 {
				if err := json.Unmarshal([]byte(data.String()), &event.Data); err == nil {
					if c.onEvent != nil {
						c.onEvent(event)
					}
				}
				event = StreamEvent{}
				data.Reset()
			}
			continue
		}

		if strings.HasPrefix(line, "event:") {
			event.Type = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		} else if strings.HasPrefix(line, "data:") {
			data.WriteString(strings.TrimSpace(strings.TrimPrefix(line, "data:")))
		}
	}
}

// LocalClientWithStreaming extends LocalClient with streaming support.
type LocalClientWithStreaming struct {
	*LocalClient
	streaming *StreamingClient
}

// NewLocalClientWithStreaming creates a LocalClient with SSE streaming enabled.
func NewLocalClientWithStreaming(sdkKey string, opts ...Option) (*LocalClientWithStreaming, error) {
	localClient, err := NewLocalClient(sdkKey, opts...)
	if err != nil {
		return nil, err
	}

	// Stop the polling refresh since we'll use streaming
	close(localClient.stopChan)
	localClient.stopChan = make(chan struct{})

	c := &LocalClientWithStreaming{
		LocalClient: localClient,
	}

	c.streaming = NewStreamingClient(sdkKey, localClient.baseURL,
		WithStreamingLogger(localClient.logger),
		WithOnEvent(func(event StreamEvent) {
			c.handleStreamEvent(event)
		}),
		WithOnError(func(err error) {
			localClient.logger.Printf("Stream error: %v", err)
		}),
	)

	return c, nil
}

// Start initializes the streaming connection.
func (c *LocalClientWithStreaming) Start(ctx context.Context) error {
	// Do initial fetch
	if err := c.LocalClient.refresh(); err != nil {
		c.LocalClient.logger.Printf("Initial fetch failed: %v", err)
	}

	// Start streaming
	return c.streaming.Start(ctx)
}

// Stop closes the streaming connection.
func (c *LocalClientWithStreaming) Stop() {
	c.streaming.Stop()
	close(c.LocalClient.stopChan)
}

func (c *LocalClientWithStreaming) handleStreamEvent(event StreamEvent) {
	switch event.Type {
	case "flag.updated", "flag.created", "flag.deleted", "flag.toggled",
		"rule.updated", "rule.created", "rule.deleted",
		"segment.updated", "segment.created", "segment.deleted":
		// Refresh definitions on any relevant change
		if err := c.LocalClient.refresh(); err != nil {
			c.LocalClient.logger.Printf("Failed to refresh after stream event: %v", err)
		} else {
			c.LocalClient.logger.Printf("Refreshed definitions after %s event", event.Type)
		}
	case "ping":
		// Keepalive, ignore
	default:
		c.LocalClient.logger.Printf("Unknown stream event: %s", event.Type)
	}
}
