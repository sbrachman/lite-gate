package cache

import (
	"context"
	"log"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"
)

var testRedisClient *redis.Client

func TestMain(m *testing.M) {
	ctx := context.Background()

	// Start Redis Container
	redisContainer, err := tcredis.Run(ctx,
		"redis:7-alpine",
	)
	if err != nil {
		log.Fatalf("failed to start redis container: %v", err)
	}

	// Get Connection String
	connStr, err := redisContainer.ConnectionString(ctx)
	if err != nil {
		log.Fatalf("failed to get redis connection string: %v", err)
	}

	// Parse Redis options from connection string
	opts, err := redis.ParseURL(connStr)
	if err != nil {
		log.Fatalf("failed to parse redis URL: %v", err)
	}

	// Create Redis client
	testRedisClient = redis.NewClient(opts)

	// Wait for Redis to be ready
	for i := 0; i < 10; i++ {
		if err = testRedisClient.Ping(ctx).Err(); err == nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if err != nil {
		log.Fatalf("failed to ping redis after retries: %v", err)
	}

	// Run Tests
	code := m.Run()

	// Cleanup
	testRedisClient.Close()
	if err := redisContainer.Terminate(ctx); err != nil {
		log.Printf("failed to terminate redis container: %v", err)
	}

	os.Exit(code)
}

func flushRedis(t *testing.T) {
	t.Helper()
	err := testRedisClient.FlushAll(context.Background()).Err()
	require.NoError(t, err)
}

func TestRedisCache_Integration_GetSet(t *testing.T) {
	flushRedis(t)
	ctx := context.Background()

	cache := NewRedisCacheFromClient(testRedisClient)

	// Test Set
	err := cache.Set(ctx, "test-key", "test-value", 0)
	require.NoError(t, err)

	// Test Get
	val, ok := cache.Get(ctx, "test-key")
	assert.True(t, ok)
	assert.Equal(t, "test-value", val)
}

func TestRedisCache_Integration_GetMiss(t *testing.T) {
	flushRedis(t)
	ctx := context.Background()

	cache := NewRedisCacheFromClient(testRedisClient)

	val, ok := cache.Get(ctx, "nonexistent")
	assert.False(t, ok)
	assert.Nil(t, val)
}

func TestRedisCache_Integration_TTL(t *testing.T) {
	flushRedis(t)
	ctx := context.Background()

	cache := NewRedisCacheFromClient(testRedisClient)

	// Set with short TTL
	err := cache.Set(ctx, "ttl-key", "ttl-value", 100*time.Millisecond)
	require.NoError(t, err)

	// Should exist immediately
	val, ok := cache.Get(ctx, "ttl-key")
	assert.True(t, ok)
	assert.Equal(t, "ttl-value", val)

	// Wait for expiration
	time.Sleep(150 * time.Millisecond)

	// Should be gone
	val, ok = cache.Get(ctx, "ttl-key")
	assert.False(t, ok)
	assert.Nil(t, val)
}

func TestRedisCache_Integration_Delete(t *testing.T) {
	flushRedis(t)
	ctx := context.Background()

	cache := NewRedisCacheFromClient(testRedisClient)

	// Set and verify
	_ = cache.Set(ctx, "delete-key", "value", 0)
	val, ok := cache.Get(ctx, "delete-key")
	require.True(t, ok)
	require.Equal(t, "value", val)

	// Delete
	err := cache.Delete(ctx, "delete-key")
	assert.NoError(t, err)

	// Verify gone
	val, ok = cache.Get(ctx, "delete-key")
	assert.False(t, ok)
	assert.Nil(t, val)
}

func TestRedisCache_Integration_DeletePrefix(t *testing.T) {
	flushRedis(t)
	ctx := context.Background()

	cache := NewRedisCacheFromClient(testRedisClient)

	// Set multiple keys with same prefix
	_ = cache.Set(ctx, "prefix:key1", "value1", 0)
	_ = cache.Set(ctx, "prefix:key2", "value2", 0)
	_ = cache.Set(ctx, "prefix:key3", "value3", 0)
	_ = cache.Set(ctx, "other:key4", "value4", 0)

	// Delete by prefix
	err := cache.DeletePrefix(ctx, "prefix:")
	assert.NoError(t, err)

	// Verify prefix keys are gone
	_, ok := cache.Get(ctx, "prefix:key1")
	assert.False(t, ok)
	_, ok = cache.Get(ctx, "prefix:key2")
	assert.False(t, ok)
	_, ok = cache.Get(ctx, "prefix:key3")
	assert.False(t, ok)

	// Other key should still exist
	val, ok := cache.Get(ctx, "other:key4")
	assert.True(t, ok)
	assert.Equal(t, "value4", val)
}

func TestRedisCache_Integration_Clear(t *testing.T) {
	flushRedis(t)
	ctx := context.Background()

	cache := NewRedisCacheFromClient(testRedisClient)

	// Set multiple keys
	_ = cache.Set(ctx, "clear:key1", "value1", 0)
	_ = cache.Set(ctx, "clear:key2", "value2", 0)

	// Clear all
	err := cache.Clear(ctx)
	assert.NoError(t, err)

	// Verify all gone
	_, ok := cache.Get(ctx, "clear:key1")
	assert.False(t, ok)
	_, ok = cache.Get(ctx, "clear:key2")
	assert.False(t, ok)
}

func TestRedisCache_Integration_ComplexValues(t *testing.T) {
	flushRedis(t)
	ctx := context.Background()

	cache := NewRedisCacheFromClient(testRedisClient)

	// Test struct
	type TestStruct struct {
		Name  string `json:"name"`
		Count int    `json:"count"`
	}

	original := TestStruct{Name: "test", Count: 42}
	err := cache.Set(ctx, "struct-key", original, 0)
	require.NoError(t, err)

	val, ok := cache.Get(ctx, "struct-key")
	assert.True(t, ok)

	// Redis stores as JSON, so we get back a map
	resultMap, ok := val.(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "test", resultMap["name"])
	assert.Equal(t, float64(42), resultMap["count"]) // JSON numbers are float64
}

func TestRedisCache_Integration_MapValue(t *testing.T) {
	flushRedis(t)
	ctx := context.Background()

	cache := NewRedisCacheFromClient(testRedisClient)

	original := map[string]interface{}{
		"flag":    "test-flag",
		"enabled": true,
		"rollout": 50.5,
	}

	err := cache.Set(ctx, "map-key", original, 0)
	require.NoError(t, err)

	val, ok := cache.Get(ctx, "map-key")
	assert.True(t, ok)

	resultMap, ok := val.(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "test-flag", resultMap["flag"])
	assert.Equal(t, true, resultMap["enabled"])
	assert.Equal(t, 50.5, resultMap["rollout"])
}

func TestRedisCache_Integration_SliceValue(t *testing.T) {
	flushRedis(t)
	ctx := context.Background()

	cache := NewRedisCacheFromClient(testRedisClient)

	original := []string{"flag1", "flag2", "flag3"}

	err := cache.Set(ctx, "slice-key", original, 0)
	require.NoError(t, err)

	val, ok := cache.Get(ctx, "slice-key")
	assert.True(t, ok)

	// JSON unmarshals to []interface{}
	resultSlice, ok := val.([]interface{})
	require.True(t, ok)
	assert.Len(t, resultSlice, 3)
	assert.Equal(t, "flag1", resultSlice[0])
	assert.Equal(t, "flag2", resultSlice[1])
	assert.Equal(t, "flag3", resultSlice[2])
}

func TestRedisCache_Integration_Stats(t *testing.T) {
	flushRedis(t)
	ctx := context.Background()

	cache := NewRedisCacheFromClient(testRedisClient)

	// Get baseline stats
	baseStats := cache.Stats()
	baseHits := baseStats.Hits
	baseMisses := baseStats.Misses

	// Generate some hits and misses
	_ = cache.Set(ctx, "stats-key", "value", 0)

	_, _ = cache.Get(ctx, "stats-key") // hit
	_, _ = cache.Get(ctx, "stats-key") // hit
	_, _ = cache.Get(ctx, "miss1")     // miss
	_, _ = cache.Get(ctx, "miss2")     // miss
	_, _ = cache.Get(ctx, "miss3")     // miss

	stats := cache.Stats()
	// Check that hits/misses increased by expected amounts
	assert.Equal(t, int64(2), stats.Hits-baseHits, "Expected 2 additional hits")
	assert.Equal(t, int64(3), stats.Misses-baseMisses, "Expected 3 additional misses")
}

func TestRedisCache_Integration_Update(t *testing.T) {
	flushRedis(t)
	ctx := context.Background()

	cache := NewRedisCacheFromClient(testRedisClient)

	// Set initial value
	err := cache.Set(ctx, "update-key", "initial", 0)
	require.NoError(t, err)

	val, ok := cache.Get(ctx, "update-key")
	require.True(t, ok)
	require.Equal(t, "initial", val)

	// Update value
	err = cache.Set(ctx, "update-key", "updated", 0)
	require.NoError(t, err)

	val, ok = cache.Get(ctx, "update-key")
	assert.True(t, ok)
	assert.Equal(t, "updated", val)
}

func TestRedisCache_Integration_Keys(t *testing.T) {
	flushRedis(t)
	ctx := context.Background()

	cache := NewRedisCacheFromClient(testRedisClient)

	// Set multiple keys
	_ = cache.Set(ctx, "keys:a", "1", 0)
	_ = cache.Set(ctx, "keys:b", "2", 0)
	_ = cache.Set(ctx, "keys:c", "3", 0)
	_ = cache.Set(ctx, "other:d", "4", 0)

	// Get keys with pattern
	keys, err := cache.Keys(ctx, "keys:*")
	require.NoError(t, err)
	assert.Len(t, keys, 3)
}

func TestRedisCache_Integration_MultiLevelWithRedisL2(t *testing.T) {
	flushRedis(t)
	ctx := context.Background()

	l1 := NewMemoryCache()
	l2 := NewRedisCacheFromClient(testRedisClient)
	defer l1.Close()

	multi := NewMultiLevelCache(l1, l2, WithL1TTL(100*time.Millisecond))

	// Set through multi-level cache
	err := multi.Set(ctx, "multi-key", "multi-value", 5*time.Minute)
	require.NoError(t, err)

	// Should be in both L1 and L2
	l1Val, ok := l1.Get(ctx, "multi-key")
	assert.True(t, ok)
	assert.Equal(t, "multi-value", l1Val)

	l2Val, ok := l2.Get(ctx, "multi-key")
	assert.True(t, ok)
	assert.Equal(t, "multi-value", l2Val)

	// Wait for L1 to expire
	time.Sleep(150 * time.Millisecond)

	// L1 should be expired
	_, ok = l1.Get(ctx, "multi-key")
	assert.False(t, ok)

	// But multi should still get from L2 and repopulate L1
	val, ok := multi.Get(ctx, "multi-key")
	assert.True(t, ok)
	assert.Equal(t, "multi-value", val)

	// L1 should now be repopulated
	l1Val, ok = l1.Get(ctx, "multi-key")
	assert.True(t, ok)
	assert.Equal(t, "multi-value", l1Val)
}

func TestRedisCache_Integration_ConcurrentAccess(t *testing.T) {
	flushRedis(t)
	ctx := context.Background()

	cache := NewRedisCacheFromClient(testRedisClient)

	// Run concurrent writes and reads
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func(id int) {
			key := "concurrent-key"
			for j := 0; j < 100; j++ {
				_ = cache.Set(ctx, key, id*100+j, 0)
				_, _ = cache.Get(ctx, key)
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	// Should have some value set
	val, ok := cache.Get(ctx, "concurrent-key")
	assert.True(t, ok)
	assert.NotNil(t, val)
}

func TestRedisCache_Integration_LargeBatchDeletePrefix(t *testing.T) {
	flushRedis(t)
	ctx := context.Background()

	cache := NewRedisCacheFromClient(testRedisClient)

	// Set many keys with same prefix
	for i := 0; i < 100; i++ {
		key := KeyForEnvironment("test-env", "flag", i)
		_ = cache.Set(ctx, key, i, 0)
	}

	// Delete all env keys
	err := cache.DeletePrefix(ctx, "env:test-env:")
	assert.NoError(t, err)

	// Verify all gone
	keys, err := cache.Keys(ctx, "env:test-env:*")
	require.NoError(t, err)
	assert.Len(t, keys, 0)
}
