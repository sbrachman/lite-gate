package cache

import (
	"context"
	"testing"
	"time"
)

func TestMultiLevelCache_GetFromL1(t *testing.T) {
	ctx := context.Background()
	l1 := NewMemoryCache()
	l2 := NewMemoryCache()
	defer l1.Close()
	defer l2.Close()

	multi := NewMultiLevelCache(l1, l2, WithL1TTL(30*time.Second))

	// Set in L1 directly
	_ = l1.Set(ctx, "key1", "value1", 0)

	// Should get from L1
	val, ok := multi.Get(ctx, "key1")
	if !ok {
		t.Fatal("Expected to find key in L1")
	}
	if val != "value1" {
		t.Errorf("Expected value1, got %v", val)
	}
}

func TestMultiLevelCache_GetFromL2AndPopulateL1(t *testing.T) {
	ctx := context.Background()
	l1 := NewMemoryCache()
	l2 := NewMemoryCache()
	defer l1.Close()
	defer l2.Close()

	multi := NewMultiLevelCache(l1, l2, WithL1TTL(30*time.Second))

	// Set in L2 only
	_ = l2.Set(ctx, "key1", "value1", 0)

	// Verify not in L1
	_, ok := l1.Get(ctx, "key1")
	if ok {
		t.Fatal("Key should not be in L1 yet")
	}

	// Get from multi-level cache
	val, ok := multi.Get(ctx, "key1")
	if !ok {
		t.Fatal("Expected to find key in L2")
	}
	if val != "value1" {
		t.Errorf("Expected value1, got %v", val)
	}

	// Verify L1 is now populated
	val, ok = l1.Get(ctx, "key1")
	if !ok {
		t.Fatal("Expected L1 to be populated after L2 hit")
	}
	if val != "value1" {
		t.Errorf("Expected value1 in L1, got %v", val)
	}
}

func TestMultiLevelCache_Miss(t *testing.T) {
	ctx := context.Background()
	l1 := NewMemoryCache()
	l2 := NewMemoryCache()
	defer l1.Close()
	defer l2.Close()

	multi := NewMultiLevelCache(l1, l2)

	_, ok := multi.Get(ctx, "nonexistent")
	if ok {
		t.Error("Expected miss for nonexistent key")
	}
}

func TestMultiLevelCache_SetWritesToBothLevels(t *testing.T) {
	ctx := context.Background()
	l1 := NewMemoryCache()
	l2 := NewMemoryCache()
	defer l1.Close()
	defer l2.Close()

	multi := NewMultiLevelCache(l1, l2, WithL1TTL(30*time.Second))

	err := multi.Set(ctx, "key1", "value1", 5*time.Minute)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	// Verify in L1
	val, ok := l1.Get(ctx, "key1")
	if !ok {
		t.Fatal("Expected key in L1")
	}
	if val != "value1" {
		t.Errorf("Expected value1 in L1, got %v", val)
	}

	// Verify in L2
	val, ok = l2.Get(ctx, "key1")
	if !ok {
		t.Fatal("Expected key in L2")
	}
	if val != "value1" {
		t.Errorf("Expected value1 in L2, got %v", val)
	}
}

func TestMultiLevelCache_DeleteFromBothLevels(t *testing.T) {
	ctx := context.Background()
	l1 := NewMemoryCache()
	l2 := NewMemoryCache()
	defer l1.Close()
	defer l2.Close()

	multi := NewMultiLevelCache(l1, l2)

	_ = multi.Set(ctx, "key1", "value1", 0)

	// Verify exists
	_, ok := multi.Get(ctx, "key1")
	if !ok {
		t.Fatal("Expected key to exist")
	}

	// Delete
	err := multi.Delete(ctx, "key1")
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Verify gone from both levels
	_, ok = l1.Get(ctx, "key1")
	if ok {
		t.Error("Expected key to be deleted from L1")
	}
	_, ok = l2.Get(ctx, "key1")
	if ok {
		t.Error("Expected key to be deleted from L2")
	}
}

func TestMultiLevelCache_DeletePrefix(t *testing.T) {
	ctx := context.Background()
	l1 := NewMemoryCache()
	l2 := NewMemoryCache()
	defer l1.Close()
	defer l2.Close()

	multi := NewMultiLevelCache(l1, l2)

	_ = multi.Set(ctx, "prefix:key1", "value1", 0)
	_ = multi.Set(ctx, "prefix:key2", "value2", 0)
	_ = multi.Set(ctx, "other:key3", "value3", 0)

	err := multi.DeletePrefix(ctx, "prefix:")
	if err != nil {
		t.Fatalf("DeletePrefix failed: %v", err)
	}

	// Verify prefix keys gone from both levels
	_, ok := l1.Get(ctx, "prefix:key1")
	if ok {
		t.Error("Expected prefix:key1 to be deleted from L1")
	}
	_, ok = l2.Get(ctx, "prefix:key2")
	if ok {
		t.Error("Expected prefix:key2 to be deleted from L2")
	}

	// Other key should remain
	_, ok = multi.Get(ctx, "other:key3")
	if !ok {
		t.Error("Expected other:key3 to exist")
	}
}

func TestMultiLevelCache_Clear(t *testing.T) {
	ctx := context.Background()
	l1 := NewMemoryCache()
	l2 := NewMemoryCache()
	defer l1.Close()
	defer l2.Close()

	multi := NewMultiLevelCache(l1, l2)

	_ = multi.Set(ctx, "key1", "value1", 0)
	_ = multi.Set(ctx, "key2", "value2", 0)

	err := multi.Clear(ctx)
	if err != nil {
		t.Fatalf("Clear failed: %v", err)
	}

	_, ok := multi.Get(ctx, "key1")
	if ok {
		t.Error("Expected key1 to be cleared")
	}
	_, ok = multi.Get(ctx, "key2")
	if ok {
		t.Error("Expected key2 to be cleared")
	}
}

func TestMultiLevelCache_L1TTLShorterThanL2(t *testing.T) {
	ctx := context.Background()
	l1 := NewMemoryCache()
	l2 := NewMemoryCache()
	defer l1.Close()
	defer l2.Close()

	multi := NewMultiLevelCache(l1, l2, WithL1TTL(50*time.Millisecond))

	_ = multi.Set(ctx, "key1", "value1", 5*time.Minute)

	// Should exist in both
	_, ok := l1.Get(ctx, "key1")
	if !ok {
		t.Fatal("Expected key in L1")
	}

	// Wait for L1 to expire
	time.Sleep(60 * time.Millisecond)

	// L1 should be expired
	_, ok = l1.Get(ctx, "key1")
	if ok {
		t.Error("Expected L1 to be expired")
	}

	// But multi-level should still work (fetches from L2)
	val, ok := multi.Get(ctx, "key1")
	if !ok {
		t.Fatal("Expected to get value from L2")
	}
	if val != "value1" {
		t.Errorf("Expected value1, got %v", val)
	}

	// And L1 should be re-populated
	_, ok = l1.Get(ctx, "key1")
	if !ok {
		t.Error("Expected L1 to be re-populated")
	}
}

func TestMultiLevelCache_Stats(t *testing.T) {
	ctx := context.Background()
	l1 := NewMemoryCache()
	l2 := NewMemoryCache()
	defer l1.Close()
	defer l2.Close()

	multi := NewMultiLevelCache(l1, l2)

	_ = multi.Set(ctx, "key1", "value1", 0)

	// Generate some hits and misses
	_, _ = multi.Get(ctx, "key1") // L1 hit
	_, _ = multi.Get(ctx, "miss") // miss

	stats := multi.Stats()
	if stats.Hits < 1 {
		t.Errorf("Expected at least 1 hit, got %d", stats.Hits)
	}
	if stats.Misses < 1 {
		t.Errorf("Expected at least 1 miss, got %d", stats.Misses)
	}
}

func TestMultiLevelCache_AccessL1L2Directly(t *testing.T) {
	l1 := NewMemoryCache()
	l2 := NewMemoryCache()
	defer l1.Close()
	defer l2.Close()

	multi := NewMultiLevelCache(l1, l2)

	// Verify we can access underlying caches
	if multi.L1() != l1 {
		t.Error("L1() should return the L1 cache")
	}
	if multi.L2() != l2 {
		t.Error("L2() should return the L2 cache")
	}
}
