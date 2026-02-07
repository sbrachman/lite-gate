package events

import (
	"context"
	"fmt"
	"sync"

	"github.com/litegate/lite-gate/internal/logger"
)

// Handler is a function that handles an event.
type Handler func(ctx context.Context, event Event) error

// Subscription represents a subscription to events.
type Subscription struct {
	id        string
	eventType EventType
	handler   Handler
}

// Bus defines the interface for an event bus.
type Bus interface {
	// Publish publishes an event to all subscribers.
	Publish(ctx context.Context, event Event) error

	// Subscribe registers a handler for a specific event type.
	// Returns a subscription ID that can be used to unsubscribe.
	Subscribe(eventType EventType, handler Handler) string

	// SubscribeAll registers a handler for all events.
	// Returns a subscription ID that can be used to unsubscribe.
	SubscribeAll(handler Handler) string

	// Unsubscribe removes a subscription by ID.
	Unsubscribe(subscriptionID string)

	// Close shuts down the event bus.
	Close() error
}

// InMemoryBus is an in-memory implementation of the event bus.
type InMemoryBus struct {
	mu            sync.RWMutex
	subscriptions map[string]*Subscription
	byType        map[EventType][]string // event type -> subscription IDs
	allHandlers   []string               // subscription IDs for all events
	nextID        int
	closed        bool

	// Async processing
	asyncEnabled bool
	eventQueue   chan eventWithContext
	wg           sync.WaitGroup
}

type eventWithContext struct {
	ctx   context.Context
	event Event
}

// BusOption is a function that configures an InMemoryBus.
type BusOption func(*InMemoryBus)

// WithAsyncProcessing enables asynchronous event processing.
func WithAsyncProcessing(queueSize int) BusOption {
	return func(b *InMemoryBus) {
		b.asyncEnabled = true
		b.eventQueue = make(chan eventWithContext, queueSize)
	}
}

// NewInMemoryBus creates a new in-memory event bus.
func NewInMemoryBus(opts ...BusOption) *InMemoryBus {
	b := &InMemoryBus{
		subscriptions: make(map[string]*Subscription),
		byType:        make(map[EventType][]string),
		allHandlers:   make([]string, 0),
	}

	for _, opt := range opts {
		opt(b)
	}

	if b.asyncEnabled {
		b.wg.Add(1)
		go b.processEvents()
	}

	return b
}

// Publish publishes an event to all subscribers.
func (b *InMemoryBus) Publish(ctx context.Context, event Event) error {
	b.mu.RLock()
	if b.closed {
		b.mu.RUnlock()
		return nil
	}
	b.mu.RUnlock()

	if b.asyncEnabled {
		select {
		case b.eventQueue <- eventWithContext{ctx: ctx, event: event}:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	return b.dispatch(ctx, event)
}

func (b *InMemoryBus) dispatch(ctx context.Context, event Event) error {
	b.mu.RLock()
	defer b.mu.RUnlock()

	// Get handlers for this event type
	subIDs := b.byType[event.Type]
	allSubIDs := b.allHandlers

	// Combine specific and all handlers
	handlers := make([]*Subscription, 0, len(subIDs)+len(allSubIDs))
	for _, id := range subIDs {
		if sub, ok := b.subscriptions[id]; ok {
			handlers = append(handlers, sub)
		}
	}
	for _, id := range allSubIDs {
		if sub, ok := b.subscriptions[id]; ok {
			handlers = append(handlers, sub)
		}
	}

	// Call handlers (errors are logged but don't stop other handlers)
	for _, sub := range handlers {
		if err := sub.handler(ctx, event); err != nil {
			logger.Error("Event handler failed", "eventType", event.Type, "subscriptionId", sub.id, "error", err)
			continue
		}
	}

	return nil
}

func (b *InMemoryBus) processEvents() {
	defer b.wg.Done()

	for e := range b.eventQueue {
		_ = b.dispatch(e.ctx, e.event)
	}
}

// Subscribe registers a handler for a specific event type.
func (b *InMemoryBus) Subscribe(eventType EventType, handler Handler) string {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.nextID++
	id := generateSubscriptionID(b.nextID)

	sub := &Subscription{
		id:        id,
		eventType: eventType,
		handler:   handler,
	}

	b.subscriptions[id] = sub
	b.byType[eventType] = append(b.byType[eventType], id)

	return id
}

// SubscribeAll registers a handler for all events.
func (b *InMemoryBus) SubscribeAll(handler Handler) string {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.nextID++
	id := generateSubscriptionID(b.nextID)

	sub := &Subscription{
		id:        id,
		eventType: "", // Empty means all events
		handler:   handler,
	}

	b.subscriptions[id] = sub
	b.allHandlers = append(b.allHandlers, id)

	return id
}

// Unsubscribe removes a subscription by ID.
func (b *InMemoryBus) Unsubscribe(subscriptionID string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	sub, ok := b.subscriptions[subscriptionID]
	if !ok {
		return
	}

	delete(b.subscriptions, subscriptionID)

	// Remove from byType or allHandlers
	if sub.eventType != "" {
		b.byType[sub.eventType] = removeFromSlice(b.byType[sub.eventType], subscriptionID)
	} else {
		b.allHandlers = removeFromSlice(b.allHandlers, subscriptionID)
	}
}

// Close shuts down the event bus.
func (b *InMemoryBus) Close() error {
	b.mu.Lock()
	b.closed = true
	b.mu.Unlock()

	if b.asyncEnabled {
		close(b.eventQueue)
		b.wg.Wait()
	}

	return nil
}

func generateSubscriptionID(n int) string {
	return fmt.Sprintf("sub_%d", n)
}

func removeFromSlice(slice []string, item string) []string {
	result := make([]string, 0, len(slice))
	for _, s := range slice {
		if s != item {
			result = append(result, s)
		}
	}
	return result
}

// PublishFlagCreated is a convenience method to publish a flag created event.
func (b *InMemoryBus) PublishFlagCreated(ctx context.Context, data FlagEventData) error {
	return b.Publish(ctx, NewEvent(EventFlagCreated, data.ToMap()))
}

// PublishFlagUpdated is a convenience method to publish a flag updated event.
func (b *InMemoryBus) PublishFlagUpdated(ctx context.Context, data FlagEventData) error {
	return b.Publish(ctx, NewEvent(EventFlagUpdated, data.ToMap()))
}

// PublishFlagDeleted is a convenience method to publish a flag deleted event.
func (b *InMemoryBus) PublishFlagDeleted(ctx context.Context, data FlagEventData) error {
	return b.Publish(ctx, NewEvent(EventFlagDeleted, data.ToMap()))
}

// PublishFlagToggled is a convenience method to publish a flag toggled event.
func (b *InMemoryBus) PublishFlagToggled(ctx context.Context, data FlagEventData) error {
	return b.Publish(ctx, NewEvent(EventFlagToggled, data.ToMap()))
}

// PublishRuleCreated is a convenience method to publish a rule created event.
func (b *InMemoryBus) PublishRuleCreated(ctx context.Context, data RuleEventData) error {
	return b.Publish(ctx, NewEvent(EventRuleCreated, data.ToMap()))
}

// PublishRuleUpdated is a convenience method to publish a rule updated event.
func (b *InMemoryBus) PublishRuleUpdated(ctx context.Context, data RuleEventData) error {
	return b.Publish(ctx, NewEvent(EventRuleUpdated, data.ToMap()))
}

// PublishRuleDeleted is a convenience method to publish a rule deleted event.
func (b *InMemoryBus) PublishRuleDeleted(ctx context.Context, data RuleEventData) error {
	return b.Publish(ctx, NewEvent(EventRuleDeleted, data.ToMap()))
}

// PublishSegmentUpdated is a convenience method to publish a segment updated event.
func (b *InMemoryBus) PublishSegmentUpdated(ctx context.Context, data SegmentEventData) error {
	return b.Publish(ctx, NewEvent(EventSegmentUpdated, data.ToMap()))
}
