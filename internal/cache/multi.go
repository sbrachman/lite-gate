package cache

import (
	"context"
	"time"

	"github.com/litegate/lite-gate/internal/logger"
)

// MultiLevelCache is a cache that uses multiple cache backends in order.
// It provides a write-through strategy where writes go to all caches,
// and reads check L1 first, then L2, populating L1 on L2 hits.
type MultiLevelCache struct {
	l1    Cache // Usually in-memory
	l2    Cache // Usually Redis
	l1TTL time.Duration
}

// MultiLevelOption is a function that configures a MultiLevelCache.
type MultiLevelOption func(*MultiLevelCache)

// WithL1TTL sets the TTL for L1 cache entries.
// This should typically be shorter than the L2 TTL.
func WithL1TTL(ttl time.Duration) MultiLevelOption {
	return func(c *MultiLevelCache) {
		c.l1TTL = ttl
	}
}

// NewMultiLevelCache creates a new multi-level cache.
func NewMultiLevelCache(l1, l2 Cache, opts ...MultiLevelOption) *MultiLevelCache {
	c := &MultiLevelCache{
		l1:    l1,
		l2:    l2,
		l1TTL: 30 * time.Second, // Default: short L1 TTL
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

// Get retrieves a value from the cache.
// It first checks L1, then L2, populating L1 on L2 hits.
func (c *MultiLevelCache) Get(ctx context.Context, key string) (interface{}, bool) {
	// Check L1 first
	if value, ok := c.l1.Get(ctx, key); ok {
		return value, true
	}

	// Check L2
	if value, ok := c.l2.Get(ctx, key); ok {
		// Populate L1 with the value
		if err := c.l1.Set(ctx, key, value, c.l1TTL); err != nil {
			logger.Warn("Failed to repopulate L1 cache from L2 hit", "key", key, "error", err)
		}
		return value, true
	}

	return nil, false
}

// Set stores a value in both cache levels.
func (c *MultiLevelCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	// Set in L1 with shorter TTL
	l1TTL := c.l1TTL
	if ttl > 0 && ttl < l1TTL {
		l1TTL = ttl
	}
	if err := c.l1.Set(ctx, key, value, l1TTL); err != nil {
		return err
	}

	// Set in L2 with full TTL
	return c.l2.Set(ctx, key, value, ttl)
}

// Delete removes a value from both cache levels.
func (c *MultiLevelCache) Delete(ctx context.Context, key string) error {
	// Delete from L1
	if err := c.l1.Delete(ctx, key); err != nil {
		return err
	}

	// Delete from L2
	return c.l2.Delete(ctx, key)
}

// DeletePrefix removes all values with keys matching the given prefix from both levels.
func (c *MultiLevelCache) DeletePrefix(ctx context.Context, prefix string) error {
	// Delete from L1
	if err := c.l1.DeletePrefix(ctx, prefix); err != nil {
		return err
	}

	// Delete from L2
	return c.l2.DeletePrefix(ctx, prefix)
}

// Clear removes all values from both cache levels.
func (c *MultiLevelCache) Clear(ctx context.Context) error {
	// Clear L1
	if err := c.l1.Clear(ctx); err != nil {
		return err
	}

	// Clear L2
	return c.l2.Clear(ctx)
}

// Close releases any resources held by both caches.
func (c *MultiLevelCache) Close() error {
	// Close L1
	if err := c.l1.Close(); err != nil {
		return err
	}

	// Close L2
	return c.l2.Close()
}

// Stats returns combined statistics from both cache levels.
func (c *MultiLevelCache) Stats() Stats {
	var stats Stats

	if sp, ok := c.l1.(StatsProvider); ok {
		l1Stats := sp.Stats()
		stats.Hits += l1Stats.Hits
		stats.Misses += l1Stats.Misses
	}

	if sp, ok := c.l2.(StatsProvider); ok {
		l2Stats := sp.Stats()
		// L2 hits/misses are only counted when L1 misses
		stats.ItemCount = l2Stats.ItemCount
	}

	total := stats.Hits + stats.Misses
	if total > 0 {
		stats.HitRate = float64(stats.Hits) / float64(total)
	}

	return stats
}

// L1 returns the L1 cache.
func (c *MultiLevelCache) L1() Cache {
	return c.l1
}

// L2 returns the L2 cache.
func (c *MultiLevelCache) L2() Cache {
	return c.l2
}
