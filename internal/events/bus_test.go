package events

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestInMemoryBus_Subscribe(t *testing.T) {
	bus := NewInMemoryBus()
	defer bus.Close()

	var called int32
	bus.Subscribe(EventFlagCreated, func(ctx context.Context, event Event) error {
		atomic.AddInt32(&called, 1)
		return nil
	})

	ctx := context.Background()
	err := bus.Publish(ctx, NewEvent(EventFlagCreated, map[string]interface{}{"flagId": "test"}))
	if err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	if atomic.LoadInt32(&called) != 1 {
		t.Errorf("Expected handler to be called once, got %d", called)
	}
}

func TestInMemoryBus_SubscribeMultiple(t *testing.T) {
	bus := NewInMemoryBus()
	defer bus.Close()

	var called1, called2 int32

	bus.Subscribe(EventFlagCreated, func(ctx context.Context, event Event) error {
		atomic.AddInt32(&called1, 1)
		return nil
	})

	bus.Subscribe(EventFlagCreated, func(ctx context.Context, event Event) error {
		atomic.AddInt32(&called2, 1)
		return nil
	})

	ctx := context.Background()
	_ = bus.Publish(ctx, NewEvent(EventFlagCreated, nil))

	if atomic.LoadInt32(&called1) != 1 {
		t.Errorf("Expected handler1 to be called once, got %d", called1)
	}
	if atomic.LoadInt32(&called2) != 1 {
		t.Errorf("Expected handler2 to be called once, got %d", called2)
	}
}

func TestInMemoryBus_SubscribeAll(t *testing.T) {
	bus := NewInMemoryBus()
	defer bus.Close()

	var called int32
	bus.SubscribeAll(func(ctx context.Context, event Event) error {
		atomic.AddInt32(&called, 1)
		return nil
	})

	ctx := context.Background()
	_ = bus.Publish(ctx, NewEvent(EventFlagCreated, nil))
	_ = bus.Publish(ctx, NewEvent(EventFlagUpdated, nil))
	_ = bus.Publish(ctx, NewEvent(EventRuleCreated, nil))

	if atomic.LoadInt32(&called) != 3 {
		t.Errorf("Expected handler to be called 3 times, got %d", called)
	}
}

func TestInMemoryBus_DifferentEventTypes(t *testing.T) {
	bus := NewInMemoryBus()
	defer bus.Close()

	var flagCalled, ruleCalled int32

	bus.Subscribe(EventFlagCreated, func(ctx context.Context, event Event) error {
		atomic.AddInt32(&flagCalled, 1)
		return nil
	})

	bus.Subscribe(EventRuleCreated, func(ctx context.Context, event Event) error {
		atomic.AddInt32(&ruleCalled, 1)
		return nil
	})

	ctx := context.Background()
	_ = bus.Publish(ctx, NewEvent(EventFlagCreated, nil))
	_ = bus.Publish(ctx, NewEvent(EventFlagCreated, nil))
	_ = bus.Publish(ctx, NewEvent(EventRuleCreated, nil))

	if atomic.LoadInt32(&flagCalled) != 2 {
		t.Errorf("Expected flag handler to be called twice, got %d", flagCalled)
	}
	if atomic.LoadInt32(&ruleCalled) != 1 {
		t.Errorf("Expected rule handler to be called once, got %d", ruleCalled)
	}
}

func TestInMemoryBus_Unsubscribe(t *testing.T) {
	bus := NewInMemoryBus()
	defer bus.Close()

	var called int32
	subID := bus.Subscribe(EventFlagCreated, func(ctx context.Context, event Event) error {
		atomic.AddInt32(&called, 1)
		return nil
	})

	ctx := context.Background()
	_ = bus.Publish(ctx, NewEvent(EventFlagCreated, nil))

	if atomic.LoadInt32(&called) != 1 {
		t.Errorf("Expected handler to be called once, got %d", called)
	}

	bus.Unsubscribe(subID)

	_ = bus.Publish(ctx, NewEvent(EventFlagCreated, nil))

	if atomic.LoadInt32(&called) != 1 {
		t.Errorf("Expected handler to still be at 1 after unsubscribe, got %d", called)
	}
}

func TestInMemoryBus_EventData(t *testing.T) {
	bus := NewInMemoryBus()
	defer bus.Close()

	var receivedData map[string]interface{}
	bus.Subscribe(EventFlagCreated, func(ctx context.Context, event Event) error {
		receivedData = event.Data
		return nil
	})

	ctx := context.Background()
	data := map[string]interface{}{
		"flagId":    "test-flag",
		"projectId": "test-project",
	}
	_ = bus.Publish(ctx, NewEvent(EventFlagCreated, data))

	if receivedData["flagId"] != "test-flag" {
		t.Errorf("Expected flagId=test-flag, got %v", receivedData["flagId"])
	}
	if receivedData["projectId"] != "test-project" {
		t.Errorf("Expected projectId=test-project, got %v", receivedData["projectId"])
	}
}

func TestInMemoryBus_Async(t *testing.T) {
	bus := NewInMemoryBus(WithAsyncProcessing(100))
	defer bus.Close()

	var wg sync.WaitGroup
	var called int32

	wg.Add(1)
	bus.Subscribe(EventFlagCreated, func(ctx context.Context, event Event) error {
		atomic.AddInt32(&called, 1)
		wg.Done()
		return nil
	})

	ctx := context.Background()
	err := bus.Publish(ctx, NewEvent(EventFlagCreated, nil))
	if err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	// Wait for async handler
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Success
	case <-time.After(time.Second):
		t.Fatal("Timeout waiting for async handler")
	}

	if atomic.LoadInt32(&called) != 1 {
		t.Errorf("Expected handler to be called once, got %d", called)
	}
}

func TestInMemoryBus_Close(t *testing.T) {
	bus := NewInMemoryBus()

	var called int32
	bus.Subscribe(EventFlagCreated, func(ctx context.Context, event Event) error {
		atomic.AddInt32(&called, 1)
		return nil
	})

	err := bus.Close()
	if err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	// Publish after close should not panic and not call handler
	ctx := context.Background()
	_ = bus.Publish(ctx, NewEvent(EventFlagCreated, nil))

	if atomic.LoadInt32(&called) != 0 {
		t.Errorf("Expected handler not to be called after close, got %d", called)
	}
}

func TestFlagEventData_ToMap(t *testing.T) {
	data := FlagEventData{
		FlagID:    [16]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16},
		FlagKey:   "test-flag",
		ProjectID: [16]byte{16, 15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1},
	}

	m := data.ToMap()

	if m["flagKey"] != "test-flag" {
		t.Errorf("Expected flagKey=test-flag, got %v", m["flagKey"])
	}
	if m["flagId"] == "" {
		t.Error("Expected flagId to be set")
	}
	if m["projectId"] == "" {
		t.Error("Expected projectId to be set")
	}
}

func TestSubscriptionID_Uniqueness(t *testing.T) {
	bus := NewInMemoryBus()
	defer bus.Close()

	// Create 20+ subscriptions to test ID generation beyond single digits
	subscriptionIDs := make(map[string]bool)
	numSubscriptions := 25

	for i := 0; i < numSubscriptions; i++ {
		subID := bus.Subscribe(EventFlagCreated, func(ctx context.Context, event Event) error {
			return nil
		})

		// Check for duplicates
		if subscriptionIDs[subID] {
			t.Errorf("Duplicate subscription ID detected: %s", subID)
		}
		subscriptionIDs[subID] = true
	}

	// Verify we got the expected number of unique IDs
	if len(subscriptionIDs) != numSubscriptions {
		t.Errorf("Expected %d unique subscription IDs, got %d", numSubscriptions, len(subscriptionIDs))
	}
}

func TestDispatch_HandlerError_ContinuesOthers(t *testing.T) {
	bus := NewInMemoryBus()
	defer bus.Close()

	var handler1Called, handler2Called, handler3Called int32

	// First handler - succeeds
	bus.Subscribe(EventFlagCreated, func(ctx context.Context, event Event) error {
		atomic.AddInt32(&handler1Called, 1)
		return nil
	})

	// Second handler - returns error
	bus.Subscribe(EventFlagCreated, func(ctx context.Context, event Event) error {
		atomic.AddInt32(&handler2Called, 1)
		return fmt.Errorf("intentional error")
	})

	// Third handler - succeeds
	bus.Subscribe(EventFlagCreated, func(ctx context.Context, event Event) error {
		atomic.AddInt32(&handler3Called, 1)
		return nil
	})

	ctx := context.Background()
	err := bus.Publish(ctx, NewEvent(EventFlagCreated, nil))
	if err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	// Verify all three handlers were called despite the second one erroring
	if atomic.LoadInt32(&handler1Called) != 1 {
		t.Errorf("Expected handler1 to be called once, got %d", handler1Called)
	}
	if atomic.LoadInt32(&handler2Called) != 1 {
		t.Errorf("Expected handler2 to be called once, got %d", handler2Called)
	}
	if atomic.LoadInt32(&handler3Called) != 1 {
		t.Errorf("Expected handler3 to be called once, got %d", handler3Called)
	}
}

func TestAsyncDispatch_ErrorLogging(t *testing.T) {
	bus := NewInMemoryBus(WithAsyncProcessing(100))
	defer bus.Close()

	var wg sync.WaitGroup
	var handlerCalled int32

	wg.Add(1)
	bus.Subscribe(EventFlagCreated, func(ctx context.Context, event Event) error {
		atomic.AddInt32(&handlerCalled, 1)
		wg.Done()
		return fmt.Errorf("async handler error")
	})

	ctx := context.Background()
	err := bus.Publish(ctx, NewEvent(EventFlagCreated, nil))
	if err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	// Wait for async handler with timeout
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Success - handler was called without panic
	case <-time.After(time.Second):
		t.Fatal("Timeout waiting for async handler")
	}

	// Verify handler was called (error should be logged, not panic)
	if atomic.LoadInt32(&handlerCalled) != 1 {
		t.Errorf("Expected handler to be called once, got %d", handlerCalled)
	}

	// If we got here without panic, the test passed
}
