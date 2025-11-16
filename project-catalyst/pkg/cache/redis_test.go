package cache

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestRedis(t *testing.T) (*RedisCache, *miniredis.Miniredis) {
	t.Helper()

	// Start miniredis
	mr := miniredis.RunT(t)

	// Create cache instance
	cache, err := New(Config{
		URL:         "redis://" + mr.Addr(),
		Prefix:      "test",
		DefaultTTL:  5 * time.Minute,
		MaxRetries:  3,
		PoolSize:    10,
		MinIdleConns: 2,
		ConnMaxIdleTime: 5 * time.Minute,
	})
	require.NoError(t, err)

	return cache, mr
}

func TestRedisCache_SetAndGet(t *testing.T) {
	cache, _ := setupTestRedis(t)
	defer cache.Close()

	ctx := context.Background()

	type testData struct {
		Name  string
		Value int
	}

	data := testData{Name: "test", Value: 42}

	// Set value
	err := cache.Set(ctx, "key1", data)
	require.NoError(t, err)

	// Get value
	var result testData
	err = cache.Get(ctx, "key1", &result)
	require.NoError(t, err)

	assert.Equal(t, data.Name, result.Name)
	assert.Equal(t, data.Value, result.Value)
}

func TestRedisCache_CacheMiss(t *testing.T) {
	cache, _ := setupTestRedis(t)
	defer cache.Close()

	ctx := context.Background()

	var result string
	err := cache.Get(ctx, "nonexistent", &result)
	assert.ErrorIs(t, err, ErrCacheMiss)
}

func TestRedisCache_Delete(t *testing.T) {
	cache, _ := setupTestRedis(t)
	defer cache.Close()

	ctx := context.Background()

	// Set value
	err := cache.Set(ctx, "key1", "value1")
	require.NoError(t, err)

	// Verify it exists
	exists, err := cache.Exists(ctx, "key1")
	require.NoError(t, err)
	assert.True(t, exists)

	// Delete
	err = cache.Delete(ctx, "key1")
	require.NoError(t, err)

	// Verify it's gone
	exists, err = cache.Exists(ctx, "key1")
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestRedisCache_SetWithTTL(t *testing.T) {
	cache, mr := setupTestRedis(t)
	defer cache.Close()

	ctx := context.Background()

	// Set value with short TTL
	err := cache.SetWithTTL(ctx, "key1", "value1", 1*time.Second)
	require.NoError(t, err)

	// Verify it exists
	var result string
	err = cache.Get(ctx, "key1", &result)
	require.NoError(t, err)
	assert.Equal(t, "value1", result)

	// Fast forward time
	mr.FastForward(2 * time.Second)

	// Verify it's expired
	err = cache.Get(ctx, "key1", &result)
	assert.ErrorIs(t, err, ErrCacheMiss)
}

func TestRedisCache_Increment(t *testing.T) {
	cache, _ := setupTestRedis(t)
	defer cache.Close()

	ctx := context.Background()

	// Increment multiple times
	val1, err := cache.Increment(ctx, "counter")
	require.NoError(t, err)
	assert.Equal(t, int64(1), val1)

	val2, err := cache.Increment(ctx, "counter")
	require.NoError(t, err)
	assert.Equal(t, int64(2), val2)

	val3, err := cache.IncrementBy(ctx, "counter", 5)
	require.NoError(t, err)
	assert.Equal(t, int64(7), val3)
}

func TestRedisCache_SetNX(t *testing.T) {
	cache, _ := setupTestRedis(t)
	defer cache.Close()

	ctx := context.Background()

	// First SetNX should succeed
	set, err := cache.SetNX(ctx, "lock", "value1", 5*time.Minute)
	require.NoError(t, err)
	assert.True(t, set)

	// Second SetNX should fail (key exists)
	set, err = cache.SetNX(ctx, "lock", "value2", 5*time.Minute)
	require.NoError(t, err)
	assert.False(t, set)

	// Original value should be preserved
	var result string
	err = cache.Get(ctx, "lock", &result)
	require.NoError(t, err)
	assert.Equal(t, "value1", result)
}

func TestRedisCache_DeletePattern(t *testing.T) {
	cache, _ := setupTestRedis(t)
	defer cache.Close()

	ctx := context.Background()

	// Set multiple values
	err := cache.Set(ctx, "user:1", "Alice")
	require.NoError(t, err)
	err = cache.Set(ctx, "user:2", "Bob")
	require.NoError(t, err)
	err = cache.Set(ctx, "product:1", "Widget")
	require.NoError(t, err)

	// Delete all user keys
	err = cache.DeletePattern(ctx, "user:*")
	require.NoError(t, err)

	// Verify user keys are gone
	exists, err := cache.Exists(ctx, "user:1")
	require.NoError(t, err)
	assert.False(t, exists)

	// Verify product key still exists
	exists, err = cache.Exists(ctx, "product:1")
	require.NoError(t, err)
	assert.True(t, exists)
}

func TestRedisCache_Pipeline(t *testing.T) {
	cache, _ := setupTestRedis(t)
	defer cache.Close()

	ctx := context.Background()

	// Create pipeline
	pipe := cache.Pipeline()

	// Add multiple operations
	err := pipe.Set(ctx, "key1", "value1", 5*time.Minute)
	require.NoError(t, err)
	err = pipe.Set(ctx, "key2", "value2", 5*time.Minute)
	require.NoError(t, err)

	// Execute pipeline
	err = pipe.Exec(ctx)
	require.NoError(t, err)

	// Verify values
	var val1, val2 string
	err = cache.Get(ctx, "key1", &val1)
	require.NoError(t, err)
	assert.Equal(t, "value1", val1)

	err = cache.Get(ctx, "key2", &val2)
	require.NoError(t, err)
	assert.Equal(t, "value2", val2)
}

func TestRedisCache_TTL(t *testing.T) {
	cache, _ := setupTestRedis(t)
	defer cache.Close()

	ctx := context.Background()

	// Set value with TTL
	err := cache.SetWithTTL(ctx, "key1", "value1", 10*time.Minute)
	require.NoError(t, err)

	// Get TTL
	ttl, err := cache.TTL(ctx, "key1")
	require.NoError(t, err)
	assert.True(t, ttl > 9*time.Minute && ttl <= 10*time.Minute)
}

func BenchmarkRedisCache_Set(b *testing.B) {
	mr := miniredis.RunT(&testing.T{})
	defer mr.Close()

	cache, _ := New(Config{
		URL:        "redis://" + mr.Addr(),
		Prefix:     "bench",
		DefaultTTL: 5 * time.Minute,
	})
	defer cache.Close()

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = cache.Set(ctx, "key", "value")
	}
}

func BenchmarkRedisCache_Get(b *testing.B) {
	mr := miniredis.RunT(&testing.T{})
	defer mr.Close()

	cache, _ := New(Config{
		URL:        "redis://" + mr.Addr(),
		Prefix:     "bench",
		DefaultTTL: 5 * time.Minute,
	})
	defer cache.Close()

	ctx := context.Background()
	_ = cache.Set(ctx, "key", "value")

	var result string

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = cache.Get(ctx, "key", &result)
	}
}
