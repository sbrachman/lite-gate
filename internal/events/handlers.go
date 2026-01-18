package events

import (
	"context"

	"github.com/litegate/lite-gate/internal/cache"
	"github.com/litegate/lite-gate/internal/logger"
)

// CacheInvalidationHandler creates a handler that invalidates cache entries
// when relevant events occur.
func CacheInvalidationHandler(c cache.Cache) Handler {
	return func(ctx context.Context, event Event) error {
		switch event.Type {
		case EventFlagCreated, EventFlagUpdated, EventFlagDeleted, EventFlagToggled:
			return invalidateFlagCache(ctx, c, event)
		case EventRuleCreated, EventRuleUpdated, EventRuleDeleted, EventRulesOrdered:
			return invalidateRuleCache(ctx, c, event)
		case EventSegmentCreated, EventSegmentUpdated, EventSegmentDeleted:
			return invalidateSegmentCache(ctx, c, event)
		case EventEnvironmentUpdated, EventEnvironmentDeleted:
			return invalidateEnvironmentCache(ctx, c, event)
		}
		return nil
	}
}

func invalidateFlagCache(ctx context.Context, c cache.Cache, event Event) error {
	// Invalidate all flag definitions for affected environments
	if envID, ok := event.Data["environmentId"].(string); ok {
		key := cache.FlagDefinitionsKey(envID)
		if err := c.Delete(ctx, key); err != nil {
			logger.Error("Failed to invalidate flag cache", "key", key, "error", err)
			return err
		}
		logger.Debug("Invalidated flag cache", "key", key, "event", event.Type)
	}

	// For flag updates/deletes, we need to invalidate all environments
	// since we don't know which environments the flag belongs to
	if event.Type == EventFlagUpdated || event.Type == EventFlagDeleted {
		if err := c.DeletePrefix(ctx, cache.PrefixFlagDefinitions); err != nil {
			logger.Error("Failed to invalidate flag definitions cache", "error", err)
			return err
		}
		logger.Debug("Invalidated all flag definitions cache", "event", event.Type)
	}

	return nil
}

func invalidateRuleCache(ctx context.Context, c cache.Cache, event Event) error {
	flagID, hasFlag := event.Data["flagId"].(string)
	envID, hasEnv := event.Data["environmentId"].(string)

	if hasFlag && hasEnv {
		// Invalidate specific rules cache
		key := cache.RulesKey(flagID, envID)
		if err := c.Delete(ctx, key); err != nil {
			logger.Error("Failed to invalidate rules cache", "key", key, "error", err)
			return err
		}
		logger.Debug("Invalidated rules cache", "key", key, "event", event.Type)

		// Also invalidate flag definitions for this environment
		defKey := cache.FlagDefinitionsKey(envID)
		if err := c.Delete(ctx, defKey); err != nil {
			logger.Error("Failed to invalidate flag definitions cache", "key", defKey, "error", err)
		}
	}

	return nil
}

func invalidateSegmentCache(ctx context.Context, c cache.Cache, event Event) error {
	if segmentID, ok := event.Data["segmentId"].(string); ok {
		key := cache.SegmentKey(segmentID)
		if err := c.Delete(ctx, key); err != nil {
			logger.Error("Failed to invalidate segment cache", "key", key, "error", err)
			return err
		}
		logger.Debug("Invalidated segment cache", "key", key, "event", event.Type)
	}

	// Segment changes can affect flag evaluations, so invalidate flag definitions too
	if err := c.DeletePrefix(ctx, cache.PrefixFlagDefinitions); err != nil {
		logger.Error("Failed to invalidate flag definitions cache", "error", err)
	}

	return nil
}

func invalidateEnvironmentCache(ctx context.Context, c cache.Cache, event Event) error {
	if envID, ok := event.Data["environmentId"].(string); ok {
		// Invalidate environment-specific caches
		if err := c.Delete(ctx, cache.EnvironmentKey(envID)); err != nil {
			logger.Error("Failed to invalidate environment cache", "error", err)
		}
		if err := c.Delete(ctx, cache.FlagDefinitionsKey(envID)); err != nil {
			logger.Error("Failed to invalidate flag definitions cache", "error", err)
		}
		logger.Debug("Invalidated environment cache", "envId", envID, "event", event.Type)
	}

	return nil
}

// StreamingHandler creates a handler that sends events to connected SSE clients.
type StreamingHandler struct {
	subscribers map[string]chan Event
}

// NewStreamingHandler creates a new streaming handler.
func NewStreamingHandler() *StreamingHandler {
	return &StreamingHandler{
		subscribers: make(map[string]chan Event),
	}
}

// AddSubscriber adds a subscriber channel for an environment.
func (h *StreamingHandler) AddSubscriber(envID string, ch chan Event) {
	h.subscribers[envID] = ch
}

// RemoveSubscriber removes a subscriber channel.
func (h *StreamingHandler) RemoveSubscriber(envID string) {
	if ch, ok := h.subscribers[envID]; ok {
		close(ch)
		delete(h.subscribers, envID)
	}
}

// Handle processes events and sends them to relevant subscribers.
func (h *StreamingHandler) Handle(ctx context.Context, event Event) error {
	// Only stream flag, rule, and segment events
	switch event.Type {
	case EventFlagCreated, EventFlagUpdated, EventFlagDeleted, EventFlagToggled,
		EventRuleCreated, EventRuleUpdated, EventRuleDeleted, EventRulesOrdered,
		EventSegmentCreated, EventSegmentUpdated, EventSegmentDeleted:
		// Continue
	default:
		return nil
	}

	envID, ok := event.Data["environmentId"].(string)
	if !ok {
		// Broadcast to all subscribers if no specific environment
		for _, ch := range h.subscribers {
			select {
			case ch <- event:
			default:
				// Channel full, skip
			}
		}
		return nil
	}

	// Send to specific environment subscriber
	if ch, ok := h.subscribers[envID]; ok {
		select {
		case ch <- event:
		default:
			// Channel full, skip
		}
	}

	return nil
}
