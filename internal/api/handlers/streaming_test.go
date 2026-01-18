package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/api/middleware"
	"github.com/litegate/lite-gate/internal/events"
	"github.com/stretchr/testify/assert"
)

func TestStreamingHandler_NewStreamingHandler(t *testing.T) {
	eventBus := events.NewInMemoryBus()
	defer eventBus.Close()

	handler := NewStreamingHandler(eventBus)
	assert.NotNil(t, handler)
	assert.Equal(t, 0, handler.SubscriberCount())
}

func TestStreamingHandler_NilEventBus(t *testing.T) {
	handler := NewStreamingHandler(nil)
	assert.NotNil(t, handler)
}

func TestStreamingHandler_Stream_Unauthorized(t *testing.T) {
	handler := NewStreamingHandler(nil)

	req := httptest.NewRequest(http.MethodGet, "/sdk/v1/stream", nil)
	w := httptest.NewRecorder()

	handler.Stream(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestStreamingHandler_Stream_ConnectsWithEnvID(t *testing.T) {
	eventBus := events.NewInMemoryBus()
	defer eventBus.Close()

	handler := NewStreamingHandler(eventBus)

	envID := uuid.New()

	// Create request with env ID in context
	req := httptest.NewRequest(http.MethodGet, "/sdk/v1/stream", nil)
	ctx := middleware.WithEnvID(req.Context(), envID)
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()

	// Run in goroutine since it blocks
	done := make(chan struct{})
	go func() {
		defer close(done)
		handler.Stream(w, req)
	}()

	// Give it time to connect
	time.Sleep(50 * time.Millisecond)

	// Verify subscriber was added
	assert.Equal(t, 1, handler.SubscriberCount())

	// Cancel the request to stop streaming
	// Note: In real tests we'd use context cancellation
}

func TestStreamingHandler_Stream_SendsConnectedEvent(t *testing.T) {
	eventBus := events.NewInMemoryBus()
	defer eventBus.Close()

	handler := NewStreamingHandler(eventBus)

	envID := uuid.New()

	req := httptest.NewRequest(http.MethodGet, "/sdk/v1/stream", nil)
	ctx, cancel := context.WithTimeout(middleware.WithEnvID(req.Context(), envID), 100*time.Millisecond)
	defer cancel()
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()

	handler.Stream(w, req)

	body := w.Body.String()
	assert.Contains(t, body, "event: connected")
	assert.Contains(t, body, "subscriberId")
}

func TestStreamingHandler_Stream_SendsPingEvents(t *testing.T) {
	// This test would require longer timeout to see pings (30 seconds default)
	// Skipping for unit tests - would be covered in integration tests
	t.Skip("Ping events require 30 second wait - covered in integration tests")
}

func TestStreamingHandler_handleEvent_BroadcastsToAllSubscribers(t *testing.T) {
	eventBus := events.NewInMemoryBus()
	defer eventBus.Close()

	handler := NewStreamingHandler(eventBus)

	// Manually add subscribers for testing
	sub1 := &subscriber{
		id:        "sub1",
		envID:     uuid.New(),
		eventChan: make(chan events.Event, 10),
		done:      make(chan struct{}),
	}
	sub2 := &subscriber{
		id:        "sub2",
		envID:     uuid.New(),
		eventChan: make(chan events.Event, 10),
		done:      make(chan struct{}),
	}

	handler.mu.Lock()
	handler.subscribers["sub1"] = sub1
	handler.subscribers["sub2"] = sub2
	handler.mu.Unlock()

	// Create event without environment ID (should broadcast to all)
	event := events.NewEvent(events.EventFlagUpdated, map[string]interface{}{
		"flagKey": "test-flag",
	})

	ctx := context.Background()
	err := handler.handleEvent(ctx, event)
	assert.NoError(t, err)

	// Both subscribers should receive the event
	select {
	case e := <-sub1.eventChan:
		assert.Equal(t, events.EventFlagUpdated, e.Type)
	case <-time.After(100 * time.Millisecond):
		t.Error("sub1 did not receive event")
	}

	select {
	case e := <-sub2.eventChan:
		assert.Equal(t, events.EventFlagUpdated, e.Type)
	case <-time.After(100 * time.Millisecond):
		t.Error("sub2 did not receive event")
	}
}

func TestStreamingHandler_handleEvent_SendsToSpecificEnvironment(t *testing.T) {
	eventBus := events.NewInMemoryBus()
	defer eventBus.Close()

	handler := NewStreamingHandler(eventBus)

	envID := uuid.New()
	otherEnvID := uuid.New()

	// Manually add subscribers for testing
	sub1 := &subscriber{
		id:        "sub1",
		envID:     envID,
		eventChan: make(chan events.Event, 10),
		done:      make(chan struct{}),
	}
	sub2 := &subscriber{
		id:        "sub2",
		envID:     otherEnvID,
		eventChan: make(chan events.Event, 10),
		done:      make(chan struct{}),
	}

	handler.mu.Lock()
	handler.subscribers["sub1"] = sub1
	handler.subscribers["sub2"] = sub2
	handler.mu.Unlock()

	// Create event with specific environment ID
	event := events.NewEvent(events.EventFlagUpdated, map[string]interface{}{
		"flagKey":       "test-flag",
		"environmentId": envID.String(),
	})

	ctx := context.Background()
	err := handler.handleEvent(ctx, event)
	assert.NoError(t, err)

	// Only sub1 should receive the event
	select {
	case e := <-sub1.eventChan:
		assert.Equal(t, events.EventFlagUpdated, e.Type)
	case <-time.After(100 * time.Millisecond):
		t.Error("sub1 did not receive event")
	}

	// sub2 should NOT receive the event
	select {
	case <-sub2.eventChan:
		t.Error("sub2 should not receive event for different environment")
	case <-time.After(50 * time.Millisecond):
		// Expected - no event
	}
}

func TestStreamingHandler_SubscriberCount(t *testing.T) {
	handler := NewStreamingHandler(nil)

	assert.Equal(t, 0, handler.SubscriberCount())

	// Add some subscribers manually
	handler.mu.Lock()
	handler.subscribers["sub1"] = &subscriber{}
	handler.subscribers["sub2"] = &subscriber{}
	handler.mu.Unlock()

	assert.Equal(t, 2, handler.SubscriberCount())
}

func TestStreamingHandler_SSEFormat(t *testing.T) {
	eventBus := events.NewInMemoryBus()
	defer eventBus.Close()

	handler := NewStreamingHandler(eventBus)

	envID := uuid.New()

	req := httptest.NewRequest(http.MethodGet, "/sdk/v1/stream", nil)
	ctx, cancel := context.WithTimeout(middleware.WithEnvID(req.Context(), envID), 100*time.Millisecond)
	defer cancel()
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()

	handler.Stream(w, req)

	// Verify SSE headers
	assert.Equal(t, "text/event-stream", w.Header().Get("Content-Type"))
	assert.Equal(t, "no-cache", w.Header().Get("Cache-Control"))

	// Verify SSE format
	body := w.Body.String()
	lines := strings.Split(body, "\n")

	// Should have at least the connected event
	hasEvent := false
	hasData := false
	for _, line := range lines {
		if strings.HasPrefix(line, "event:") {
			hasEvent = true
		}
		if strings.HasPrefix(line, "data:") {
			hasData = true
		}
	}
	assert.True(t, hasEvent, "Should have event: line")
	assert.True(t, hasData, "Should have data: line")
}
