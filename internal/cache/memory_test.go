package cache

import (
	"context"
	"testing"
	"time"
)

func TestMemoryCache_GetSet(t *testing.T) {
	ctx := context.Background()
	cache := NewMemoryCache()
	defer cache.Close()

	// Test basic get/set
	err := cache.Set(ctx, "key1", "value1", 0)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	val, ok := cache.Get(ctx, "key1")
	if !ok {
		t.Fatal("Get returned not found")
	}
	if val != "value1" {
		t.Errorf("Expected value1, got %v", val)
	}

	// Test miss
	_, ok = cache.Get(ctx, "nonexistent")
	if ok {
		t.Error("Expected miss for nonexistent key")
	}
}

func TestMemoryCache_TTL(t *testing.T) {
	ctx := context.Background()
	cache := NewMemoryCache()
	defer cache.Close()

	// Set with TTL
	err := cache.Set(ctx, "key1", "value1", 50*time.Millisecond)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	// Should exist immediately
	val, ok := cache.Get(ctx, "key1")
	if !ok {
		t.Fatal("Get returned not found")
	}
	if val != "value1" {
		t.Errorf("Expected value1, got %v", val)
	}

	// Wait for expiration
	time.Sleep(60 * time.Millisecond)

	// Should be expired
	_, ok = cache.Get(ctx, "key1")
	if ok {
		t.Error("Expected key to be expired")
	}
}

func TestMemoryCache_Delete(t *testing.T) {
	ctx := context.Background()
	cache := NewMemoryCache()
	defer cache.Close()

	_ = cache.Set(ctx, "key1", "value1", 0)

	// Delete
	err := cache.Delete(ctx, "key1")
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Should be gone
	_, ok := cache.Get(ctx, "key1")
	if ok {
		t.Error("Expected key to be deleted")
	}
}

func TestMemoryCache_DeletePrefix(t *testing.T) {
	ctx := context.Background()
	cache := NewMemoryCache()
	defer cache.Close()

	_ = cache.Set(ctx, "prefix:key1", "value1", 0)
	_ = cache.Set(ctx, "prefix:key2", "value2", 0)
	_ = cache.Set(ctx, "other:key3", "value3", 0)

	// Delete prefix
	err := cache.DeletePrefix(ctx, "prefix:")
	if err != nil {
		t.Fatalf("DeletePrefix failed: %v", err)
	}

	// Prefix keys should be gone
	_, ok := cache.Get(ctx, "prefix:key1")
	if ok {
		t.Error("Expected prefix:key1 to be deleted")
	}
	_, ok = cache.Get(ctx, "prefix:key2")
	if ok {
		t.Error("Expected prefix:key2 to be deleted")
	}

	// Other key should remain
	_, ok = cache.Get(ctx, "other:key3")
	if !ok {
		t.Error("Expected other:key3 to exist")
	}
}

func TestMemoryCache_Clear(t *testing.T) {
	ctx := context.Background()
	cache := NewMemoryCache()
	defer cache.Close()

	_ = cache.Set(ctx, "key1", "value1", 0)
	_ = cache.Set(ctx, "key2", "value2", 0)

	err := cache.Clear(ctx)
	if err != nil {
		t.Fatalf("Clear failed: %v", err)
	}

	_, ok := cache.Get(ctx, "key1")
	if ok {
		t.Error("Expected key1 to be cleared")
	}
	_, ok = cache.Get(ctx, "key2")
	if ok {
		t.Error("Expected key2 to be cleared")
	}
}

func TestMemoryCache_LRUEviction(t *testing.T) {
	ctx := context.Background()
	cache := NewMemoryCache(WithMaxItems(3))
	defer cache.Close()

	// Add 3 items
	_ = cache.Set(ctx, "key1", "value1", 0)
	_ = cache.Set(ctx, "key2", "value2", 0)
	_ = cache.Set(ctx, "key3", "value3", 0)

	// Access key1 to make it recently used
	_, _ = cache.Get(ctx, "key1")

	// Add a 4th item - should evict key2 (least recently used)
	_ = cache.Set(ctx, "key4", "value4", 0)

	// key1 should exist (recently accessed)
	_, ok := cache.Get(ctx, "key1")
	if !ok {
		t.Error("Expected key1 to exist (recently accessed)")
	}

	// key2 should be evicted
	_, ok = cache.Get(ctx, "key2")
	if ok {
		t.Error("Expected key2 to be evicted (LRU)")
	}

	// key3 should exist
	_, ok = cache.Get(ctx, "key3")
	if !ok {
		t.Error("Expected key3 to exist")
	}

	// key4 should exist
	_, ok = cache.Get(ctx, "key4")
	if !ok {
		t.Error("Expected key4 to exist")
	}
}

func TestMemoryCache_Stats(t *testing.T) {
	ctx := context.Background()
	cache := NewMemoryCache()
	defer cache.Close()

	_ = cache.Set(ctx, "key1", "value1", 0)

	// Generate some hits and misses
	_, _ = cache.Get(ctx, "key1") // hit
	_, _ = cache.Get(ctx, "key1") // hit
	_, _ = cache.Get(ctx, "miss") // miss

	stats := cache.Stats()
	if stats.Hits != 2 {
		t.Errorf("Expected 2 hits, got %d", stats.Hits)
	}
	if stats.Misses != 1 {
		t.Errorf("Expected 1 miss, got %d", stats.Misses)
	}
	if stats.ItemCount != 1 {
		t.Errorf("Expected 1 item, got %d", stats.ItemCount)
	}
}

func TestMemoryCache_Update(t *testing.T) {
	ctx := context.Background()
	cache := NewMemoryCache()
	defer cache.Close()

	_ = cache.Set(ctx, "key1", "value1", 0)
	_ = cache.Set(ctx, "key1", "value2", 0)

	val, ok := cache.Get(ctx, "key1")
	if !ok {
		t.Fatal("Get returned not found")
	}
	if val != "value2" {
		t.Errorf("Expected value2, got %v", val)
	}
}

func TestMemoryCache_ComplexValues(t *testing.T) {
	ctx := context.Background()
	cache := NewMemoryCache()
	defer cache.Close()

	// Test with map
	mapVal := map[string]interface{}{
		"name":    "test",
		"enabled": true,
		"count":   42,
	}
	_ = cache.Set(ctx, "map", mapVal, 0)

	val, ok := cache.Get(ctx, "map")
	if !ok {
		t.Fatal("Get returned not found")
	}
	m, ok := val.(map[string]interface{})
	if !ok {
		t.Fatalf("Expected map, got %T", val)
	}
	if m["name"] != "test" {
		t.Errorf("Expected name=test, got %v", m["name"])
	}

	// Test with slice
	sliceVal := []string{"a", "b", "c"}
	_ = cache.Set(ctx, "slice", sliceVal, 0)

	val, ok = cache.Get(ctx, "slice")
	if !ok {
		t.Fatal("Get returned not found")
	}
	s, ok := val.([]string)
	if !ok {
		t.Fatalf("Expected slice, got %T", val)
	}
	if len(s) != 3 {
		t.Errorf("Expected 3 elements, got %d", len(s))
	}
}
