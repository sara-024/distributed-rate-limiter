package tests

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/sara-024/distributed-rate-limiter/internal/limiter"
)

func setupTestLimiter(t *testing.T, capacity int, rate float64) (*limiter.TokenBucketLimiter, *miniredis.Miniredis) {
	mr, err := miniredis.Run()
	require.NoError(t, err)

	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	rl := limiter.NewTokenBucketLimiter(rdb, limiter.Config{
		Capacity:   capacity,
		RefillRate: rate,
		KeyPrefix:  "test",
		FailOpen:   false,
	})

	t.Cleanup(func() {
		_ = rdb.Close()
		mr.Close()
	})

	return rl, mr
}

func TestTokenBucket_BurstAndRefill(t *testing.T) {
	rl, _ := setupTestLimiter(t, 3, 10.0)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		res, err := rl.Allow(ctx, "client-1")
		require.NoError(t, err)
		assert.True(t, res.Allowed)
		assert.Equal(t, 2-i, res.Remaining)
	}

	res, err := rl.Allow(ctx, "client-1")
	require.NoError(t, err)
	assert.False(t, res.Allowed)
	assert.Greater(t, res.RetryAfter, time.Duration(0))

	time.Sleep(120 * time.Millisecond)

	res, err = rl.Allow(ctx, "client-1")
	require.NoError(t, err)
	assert.True(t, res.Allowed)
}

func TestTokenBucket_ConcurrentRaceSafety(t *testing.T) {
	capacity := 20
	rl, _ := setupTestLimiter(t, capacity, 0.1)
	ctx := context.Background()

	var allowedCount atomic.Int32
	var wg sync.WaitGroup
	totalRequests := 100

	for i := 0; i < totalRequests; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := rl.Allow(ctx, "concurrent-user")
			if err == nil && res.Allowed {
				allowedCount.Add(1)
			}
		}()
	}

	wg.Wait()
	assert.Equal(t, int32(capacity), allowedCount.Load(), "Exactly capacity tokens should be allowed under high concurrency")
}
