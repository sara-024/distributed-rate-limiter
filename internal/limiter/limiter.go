package limiter

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

//go:embed script.lua
var luaScript string

type Result struct {
	Allowed    bool
	Remaining  int
	RetryAfter time.Duration
}

type Config struct {
	Capacity   int     // Maximum burst size
	RefillRate float64 // Tokens added per second
	KeyPrefix  string
	FailOpen   bool // Allow traffic if Redis is unreachable
}

type TokenBucketLimiter struct {
	client *redis.Client
	script *redis.Script
	cfg    Config
}

func NewTokenBucketLimiter(client *redis.Client, cfg Config) *TokenBucketLimiter {
	if cfg.KeyPrefix == "" {
		cfg.KeyPrefix = "rl"
	}
	return &TokenBucketLimiter{
		client: client,
		script: redis.NewScript(luaScript),
		cfg:    cfg,
	}
}

func (l *TokenBucketLimiter) Allow(ctx context.Context, identifier string) (Result, error) {
	return l.AllowN(ctx, identifier, 1)
}

func (l *TokenBucketLimiter) AllowN(ctx context.Context, identifier string, n int) (Result, error) {
	key := fmt.Sprintf("%s:%s", l.cfg.KeyPrefix, identifier)
	nowMs := time.Now().UnixMilli()

	res, err := l.script.Run(ctx, l.client, []string{key},
		l.cfg.Capacity,
		l.cfg.RefillRate,
		nowMs,
		n,
	).Int64Slice()

	if err != nil {
		if l.cfg.FailOpen {
			return Result{Allowed: true, Remaining: l.cfg.Capacity}, nil
		}
		return Result{}, fmt.Errorf("redis script execution failed: %w", err)
	}

	if len(res) != 3 {
		return Result{}, fmt.Errorf("unexpected script return length: %d", len(res))
	}

	return Result{
		Allowed:    res[0] == 1,
		Remaining:  int(res[1]),
		RetryAfter: time.Duration(res[2]) * time.Millisecond,
	}, nil
}
