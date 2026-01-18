package cache

import (
	"context"
	"fmt"
	"time"
)

// Cache defines the interface for caching operations.
// Implementations should be safe for concurrent use.
type Cache interface {
	// Get retrieves a value from the cache.
	// Returns the value and true if found, nil and false otherwise.
	Get(ctx context.Context, key string) (interface{}, bool)

	// Set stores a value in the cache with the given TTL.
	// A TTL of 0 means no expiration.
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error

	// Delete removes a value from the cache.
	Delete(ctx context.Context, key string) error

	// DeletePrefix removes all values with keys matching the given prefix.
	DeletePrefix(ctx context.Context, prefix string) error

	// Clear removes all values from the cache.
	Clear(ctx context.Context) error

	// Close releases any resources held by the cache.
	Close() error
}

// Stats holds cache statistics.
type Stats struct {
	Hits       int64 `json:"hits"`
	Misses     int64 `json:"misses"`
	Evictions  int64 `json:"evictions"`
	ItemCount  int64 `json:"itemCount"`
	SizeBytes  int64 `json:"sizeBytes"`
	HitRate    float64 `json:"hitRate"`
}

// StatsProvider is an optional interface for caches that provide statistics.
type StatsProvider interface {
	Stats() Stats
}

// Key helpers for generating cache keys
const (
	PrefixFlagDefinitions = "flagdefs:"
	PrefixRules           = "rules:"
	PrefixSegments        = "segments:"
	PrefixEnvironment     = "env:"
)

// FlagDefinitionsKey returns the cache key for flag definitions in an environment.
func FlagDefinitionsKey(envID string) string {
	return PrefixFlagDefinitions + envID
}

// RulesKey returns the cache key for rules of a flag in an environment.
func RulesKey(flagID, envID string) string {
	return PrefixRules + flagID + ":" + envID
}

// SegmentKey returns the cache key for a segment.
func SegmentKey(segmentID string) string {
	return PrefixSegments + segmentID
}

// SegmentsKey returns the cache key for multiple segments.
func SegmentsKey(segmentIDs []string) string {
	key := PrefixSegments + "multi:"
	for i, id := range segmentIDs {
		if i > 0 {
			key += ","
		}
		key += id
	}
	return key
}

// EnvironmentKey returns the cache key for environment data.
func EnvironmentKey(envID string) string {
	return PrefixEnvironment + envID
}

// KeyForEnvironment returns a cache key for an item scoped to an environment.
func KeyForEnvironment(envID, itemType string, itemID interface{}) string {
	return fmt.Sprintf("%s%s:%s:%v", PrefixEnvironment, envID, itemType, itemID)
}
