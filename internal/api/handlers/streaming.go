package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/api/middleware"
	"github.com/litegate/lite-gate/internal/events"
	"github.com/litegate/lite-gate/internal/logger"
)

// StreamingHandler handles SSE streaming for real-time flag updates.
type StreamingHandler struct {
	eventBus events.Bus

	mu          sync.RWMutex
	subscribers map[string]*subscriber
}

type subscriber struct {
	id        string
	envID     uuid.UUID
	eventChan chan events.Event
	done      chan struct{}
}

// NewStreamingHandler creates a new streaming handler.
func NewStreamingHandler(eventBus events.Bus) *StreamingHandler {
	h := &StreamingHandler{
		eventBus:    eventBus,
		subscribers: make(map[string]*subscriber),
	}

	// Subscribe to all relevant events
	if eventBus != nil {
		eventBus.SubscribeAll(h.handleEvent)
	}

	return h
}

// Stream handles SSE streaming connections.
func (h *StreamingHandler) Stream(w http.ResponseWriter, r *http.Request) {
	// Get environment ID from context
	envID, ok := middleware.GetEnvID(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no") // Disable nginx buffering

	// Create subscriber
	sub := &subscriber{
		id:        uuid.New().String(),
		envID:     envID,
		eventChan: make(chan events.Event, 100),
		done:      make(chan struct{}),
	}

	h.mu.Lock()
	h.subscribers[sub.id] = sub
	h.mu.Unlock()

	defer func() {
		h.mu.Lock()
		delete(h.subscribers, sub.id)
		h.mu.Unlock()
		close(sub.done)
	}()

	// Flush immediately to establish connection
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}

	logger.Debug("SSE client connected", "envId", envID, "subId", sub.id)

	// Send initial connected event
	fmt.Fprintf(w, "event: connected\ndata: {\"subscriberId\":\"%s\"}\n\n", sub.id)
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}

	// Ping ticker for keepalive
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			logger.Debug("SSE client disconnected", "subId", sub.id)
			return

		case event := <-sub.eventChan:
			data, err := json.Marshal(event.Data)
			if err != nil {
				continue
			}
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event.Type, string(data))
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}

		case <-ticker.C:
			fmt.Fprintf(w, "event: ping\ndata: {\"time\":\"%s\"}\n\n", time.Now().UTC().Format(time.RFC3339))
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}
		}
	}
}

func (h *StreamingHandler) handleEvent(ctx context.Context, event events.Event) error {
	h.mu.RLock()
	defer h.mu.RUnlock()

	// Get environment ID from event data
	envIDStr, _ := event.Data["environmentId"].(string)

	for _, sub := range h.subscribers {
		// If event has environment ID, only send to matching subscribers
		if envIDStr != "" && envIDStr != sub.envID.String() {
			continue
		}

		// Non-blocking send
		select {
		case sub.eventChan <- event:
		default:
			// Channel full, skip this event for this subscriber
			logger.Warn("SSE channel full, dropping event", "subId", sub.id, "event", event.Type)
		}
	}

	return nil
}

// SubscriberCount returns the number of active subscribers.
func (h *StreamingHandler) SubscriberCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.subscribers)
}
