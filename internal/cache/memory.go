package cache

import (
	"container/list"
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// MemoryCache is an in-memory LRU cache with TTL support.
type MemoryCache struct {
	mu       sync.RWMutex
	items    map[string]*list.Element
	eviction *list.List
	maxItems int

	// Statistics
	hits      int64
	misses    int64
	evictions int64

	// Cleanup
	cleanupInterval time.Duration
	stopCleanup     chan struct{}
}

type cacheItem struct {
	key       string
	value     interface{}
	expiresAt time.Time
}

// MemoryCacheOption is a function that configures a MemoryCache.
type MemoryCacheOption func(*MemoryCache)

// WithMaxItems sets the maximum number of items in the cache.
func WithMaxItems(n int) MemoryCacheOption {
	return func(c *MemoryCache) {
		c.maxItems = n
	}
}

// WithCleanupInterval sets the interval for cleaning up expired items.
func WithCleanupInterval(d time.Duration) MemoryCacheOption {
	return func(c *MemoryCache) {
		c.cleanupInterval = d
	}
}

// NewMemoryCache creates a new in-memory LRU cache.
func NewMemoryCache(opts ...MemoryCacheOption) *MemoryCache {
	c := &MemoryCache{
		items:           make(map[string]*list.Element),
		eviction:        list.New(),
		maxItems:        10000, // Default: 10k items
		cleanupInterval: time.Minute,
		stopCleanup:     make(chan struct{}),
	}

	for _, opt := range opts {
		opt(c)
	}

	// Start cleanup goroutine
	go c.cleanupLoop()

	return c
}

// Get retrieves a value from the cache.
func (c *MemoryCache) Get(ctx context.Context, key string) (interface{}, bool) {
	// Use write lock throughout to prevent race condition between
	// checking existence and moving to front
	c.mu.Lock()
	defer c.mu.Unlock()

	elem, exists := c.items[key]
	if !exists {
		atomic.AddInt64(&c.misses, 1)
		return nil, false
	}

	item := elem.Value.(*cacheItem)
	if !item.expiresAt.IsZero() && time.Now().After(item.expiresAt) {
		// Item expired, remove it (already holding lock)
		c.removeElement(elem)
		atomic.AddInt64(&c.misses, 1)
		return nil, false
	}

	// Move to front (most recently used)
	c.eviction.MoveToFront(elem)

	atomic.AddInt64(&c.hits, 1)
	return item.value, true
}

// Set stores a value in the cache.
func (c *MemoryCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	var expiresAt time.Time
	if ttl > 0 {
		expiresAt = time.Now().Add(ttl)
	}

	item := &cacheItem{
		key:       key,
		value:     value,
		expiresAt: expiresAt,
	}

	// Check if key already exists
	if elem, exists := c.items[key]; exists {
		c.eviction.MoveToFront(elem)
		elem.Value = item
		return nil
	}

	// Evict if necessary
	for c.eviction.Len() >= c.maxItems {
		c.evictOldest()
	}

	// Add new item
	elem := c.eviction.PushFront(item)
	c.items[key] = elem

	return nil
}

// Delete removes a value from the cache.
func (c *MemoryCache) Delete(ctx context.Context, key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if elem, exists := c.items[key]; exists {
		c.removeElement(elem)
	}

	return nil
}

// DeletePrefix removes all values with keys matching the given prefix.
func (c *MemoryCache) DeletePrefix(ctx context.Context, prefix string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	var toDelete []*list.Element
	for key, elem := range c.items {
		if strings.HasPrefix(key, prefix) {
			toDelete = append(toDelete, elem)
		}
	}

	for _, elem := range toDelete {
		c.removeElement(elem)
	}

	return nil
}

// Clear removes all values from the cache.
func (c *MemoryCache) Clear(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items = make(map[string]*list.Element)
	c.eviction.Init()

	return nil
}

// Close releases any resources held by the cache.
func (c *MemoryCache) Close() error {
	close(c.stopCleanup)
	return nil
}

// Stats returns cache statistics.
func (c *MemoryCache) Stats() Stats {
	c.mu.RLock()
	itemCount := int64(len(c.items))
	c.mu.RUnlock()

	hits := atomic.LoadInt64(&c.hits)
	misses := atomic.LoadInt64(&c.misses)
	evictions := atomic.LoadInt64(&c.evictions)

	var hitRate float64
	total := hits + misses
	if total > 0 {
		hitRate = float64(hits) / float64(total)
	}

	return Stats{
		Hits:      hits,
		Misses:    misses,
		Evictions: evictions,
		ItemCount: itemCount,
		HitRate:   hitRate,
	}
}

// evictOldest removes the least recently used item.
// Must be called with lock held.
func (c *MemoryCache) evictOldest() {
	elem := c.eviction.Back()
	if elem != nil {
		c.removeElement(elem)
		atomic.AddInt64(&c.evictions, 1)
	}
}

// removeElement removes an element from the cache.
// Must be called with lock held.
func (c *MemoryCache) removeElement(elem *list.Element) {
	c.eviction.Remove(elem)
	item := elem.Value.(*cacheItem)
	delete(c.items, item.key)
}

// cleanupLoop periodically removes expired items.
func (c *MemoryCache) cleanupLoop() {
	ticker := time.NewTicker(c.cleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.cleanupExpired()
		case <-c.stopCleanup:
			return
		}
	}
}

// cleanupExpired removes all expired items from the cache.
func (c *MemoryCache) cleanupExpired() {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	var toDelete []*list.Element

	for elem := c.eviction.Back(); elem != nil; elem = elem.Prev() {
		item := elem.Value.(*cacheItem)
		if !item.expiresAt.IsZero() && now.After(item.expiresAt) {
			toDelete = append(toDelete, elem)
		}
	}

	for _, elem := range toDelete {
		c.removeElement(elem)
	}
}
