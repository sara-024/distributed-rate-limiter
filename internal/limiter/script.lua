-- KEYS: rate limit key (e.g., "ratelimit:user_123")
-- ARGV: max burst capacity (tokens)
-- ARGV: refill rate (tokens per second)
-- ARGV: current unix timestamp in milliseconds
-- ARGV: requested tokens (usually 1)

local key = KEYS[1]
local capacity = tonumber(ARGV[1])
local rate = tonumber(ARGV[2])
local now = tonumber(ARGV[3])
local requested = tonumber(ARGV[4])

local bucket = redis.call("HMGET", key, "tokens", "last_refill")
local tokens = tonumber(bucket[1])
local last_refill = tonumber(bucket[2])

if tokens == nil then
    tokens = capacity
    last_refill = now
else
    local delta_ms = math.max(0, now - last_refill)
    local filled_tokens = (delta_ms / 1000.0) * rate
    tokens = math.min(capacity, tokens + filled_tokens)
    last_refill = now
end

local allowed = 0
local remaining = tokens
local retry_after_ms = 0

if tokens >= requested then
    allowed = 1
    remaining = tokens - requested
    tokens = remaining
else
    local deficit = requested - tokens
    retry_after_ms = math.ceil((deficit / rate) * 1000.0)
end

redis.call("HMSET", key, "tokens", tokens, "last_refill", last_refill)

-- Set TTL to automatically clean up idle keys (time to fully refill * 2)
local ttl_seconds = math.ceil((capacity / rate) * 2)
redis.call("EXPIRE", key, math.max(1, ttl_seconds))

return { allowed, math.floor(remaining), retry_after_ms }
