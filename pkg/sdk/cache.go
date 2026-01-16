package sdk

import (
	"sync"
	"time"
)

// FlagCache stores cached flag evaluations
type FlagCache struct {
	mu          sync.RWMutex
	flags       map[string]*CachedFlag
	lastRefresh time.Time
}

// CachedFlag represents a cached flag value
type CachedFlag struct {
	Key           string
	Value         interface{}
	VariationID   *string
	VariationName *string
	Reason        string
	CachedAt      time.Time
}

// NewFlagCache creates a new flag cache
func NewFlagCache() *FlagCache {
	return &FlagCache{
		flags: make(map[string]*CachedFlag),
	}
}

// Get retrieves a flag from cache
func (c *FlagCache) Get(key string) (*CachedFlag, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	flag, ok := c.flags[key]
	return flag, ok
}

// Set stores a flag in cache
func (c *FlagCache) Set(key string, flag *CachedFlag) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.flags[key] = flag
}

// SetAll replaces all flags in cache
func (c *FlagCache) SetAll(flags map[string]*CachedFlag) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.flags = flags
	c.lastRefresh = time.Now()
}

// Clear removes all flags from cache
func (c *FlagCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.flags = make(map[string]*CachedFlag)
}

// Size returns the number of cached flags
func (c *FlagCache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.flags)
}

// LastRefresh returns when the cache was last refreshed
func (c *FlagCache) LastRefresh() time.Time {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.lastRefresh
}

// All returns all cached flags
func (c *FlagCache) All() map[string]*CachedFlag {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make(map[string]*CachedFlag, len(c.flags))
	for k, v := range c.flags {
		result[k] = v
	}
	return result
}
