package cache

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisCache is a Redis-backed cache implementation.
type RedisCache struct {
	client    *redis.Client
	keyPrefix string
}

// RedisCacheOption is a function that configures a RedisCache.
type RedisCacheOption func(*RedisCache)

// WithKeyPrefix sets a prefix for all cache keys.
func WithKeyPrefix(prefix string) RedisCacheOption {
	return func(c *RedisCache) {
		c.keyPrefix = prefix
	}
}

// RedisConfig holds Redis connection configuration.
type RedisConfig struct {
	Addr         string
	Password     string
	DB           int
	PoolSize     int
	MinIdleConns int
	MaxRetries   int
	DialTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// DefaultRedisConfig returns a default Redis configuration.
func DefaultRedisConfig() RedisConfig {
	return RedisConfig{
		Addr:         "localhost:6379",
		Password:     "",
		DB:           0,
		PoolSize:     100,
		MinIdleConns: 10,
		MaxRetries:   3,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	}
}

// NewRedisCache creates a new Redis cache.
func NewRedisCache(cfg RedisConfig, opts ...RedisCacheOption) (*RedisCache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
		MaxRetries:   cfg.MaxRetries,
		DialTimeout:  cfg.DialTimeout,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	c := &RedisCache{
		client:    client,
		keyPrefix: "litegate:",
	}

	for _, opt := range opts {
		opt(c)
	}

	return c, nil
}

// NewRedisCacheFromClient creates a new Redis cache from an existing client.
func NewRedisCacheFromClient(client *redis.Client, opts ...RedisCacheOption) *RedisCache {
	c := &RedisCache{
		client:    client,
		keyPrefix: "litegate:",
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

func (c *RedisCache) prefixKey(key string) string {
	return c.keyPrefix + key
}

// Get retrieves a value from the cache.
func (c *RedisCache) Get(ctx context.Context, key string) (interface{}, bool) {
	data, err := c.client.Get(ctx, c.prefixKey(key)).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, false
		}
		return nil, false
	}

	var value interface{}
	if err := json.Unmarshal(data, &value); err != nil {
		return nil, false
	}

	return value, true
}

// GetTyped retrieves a typed value from the cache.
func (c *RedisCache) GetTyped(ctx context.Context, key string, dest interface{}) (bool, error) {
	data, err := c.client.Get(ctx, c.prefixKey(key)).Bytes()
	if err != nil {
		if err == redis.Nil {
			return false, nil
		}
		return false, err
	}

	if err := json.Unmarshal(data, dest); err != nil {
		return false, err
	}

	return true, nil
}

// Set stores a value in the cache.
func (c *RedisCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return c.client.Set(ctx, c.prefixKey(key), data, ttl).Err()
}

// Delete removes a value from the cache.
func (c *RedisCache) Delete(ctx context.Context, key string) error {
	return c.client.Del(ctx, c.prefixKey(key)).Err()
}

// DeletePrefix removes all values with keys matching the given prefix.
func (c *RedisCache) DeletePrefix(ctx context.Context, prefix string) error {
	pattern := c.prefixKey(prefix) + "*"

	var cursor uint64
	for {
		var keys []string
		var err error
		keys, cursor, err = c.client.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return err
		}

		if len(keys) > 0 {
			if err := c.client.Del(ctx, keys...).Err(); err != nil {
				return err
			}
		}

		if cursor == 0 {
			break
		}
	}

	return nil
}

// Clear removes all values from the cache (with the key prefix).
func (c *RedisCache) Clear(ctx context.Context) error {
	return c.DeletePrefix(ctx, "")
}

// Close releases any resources held by the cache.
func (c *RedisCache) Close() error {
	return c.client.Close()
}

// Stats returns cache statistics (limited for Redis).
func (c *RedisCache) Stats() Stats {
	ctx := context.Background()
	info, err := c.client.Info(ctx, "stats", "keyspace").Result()
	if err != nil {
		return Stats{}
	}

	stats := Stats{}

	// Parse hits and misses from INFO stats
	lines := strings.Split(info, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "keyspace_hits:") {
			val := strings.TrimPrefix(line, "keyspace_hits:")
			var hits int64
			if err := json.Unmarshal([]byte(val), &hits); err == nil {
				stats.Hits = hits
			}
		} else if strings.HasPrefix(line, "keyspace_misses:") {
			val := strings.TrimPrefix(line, "keyspace_misses:")
			var misses int64
			if err := json.Unmarshal([]byte(val), &misses); err == nil {
				stats.Misses = misses
			}
		}
	}

	// Calculate hit rate
	total := stats.Hits + stats.Misses
	if total > 0 {
		stats.HitRate = float64(stats.Hits) / float64(total)
	}

	// Get key count (approximate)
	dbSize, err := c.client.DBSize(ctx).Result()
	if err == nil {
		stats.ItemCount = dbSize
	}

	return stats
}

// Ping checks if the Redis connection is healthy.
func (c *RedisCache) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

// Keys returns all keys matching the pattern.
func (c *RedisCache) Keys(ctx context.Context, pattern string) ([]string, error) {
	var allKeys []string
	var cursor uint64

	fullPattern := c.prefixKey(pattern)

	for {
		var keys []string
		var err error
		keys, cursor, err = c.client.Scan(ctx, cursor, fullPattern, 100).Result()
		if err != nil {
			return nil, err
		}

		allKeys = append(allKeys, keys...)

		if cursor == 0 {
			break
		}
	}

	return allKeys, nil
}

// Client returns the underlying Redis client.
// Useful for sharing the client with other components like rate limiters.
func (c *RedisCache) Client() *redis.Client {
	return c.client
}
