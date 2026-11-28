# Distributed Rate Limiter

High-throughput, distributed Token Bucket rate limiter implemented in **Go** and backed by **Redis** using atomic **Lua** scripting. Designed for API gateways and microservices requiring sub-millisecond latency and strict race-condition safety across multiple nodes.

## Architecture & Design Decisions

* **Atomic Execution via Lua:** State reads, time-delta token refills, and decrements execute inside a single Redis Lua script (`EVALSHA`), eliminating race conditions without distributed locks.
* **Lazy Refill Mechanism:** Eliminates background cron/ticker overhead by computing token regeneration on-demand per request using millisecond timestamps.
* **Automatic Memory Reclamation:** Dynamically sets key `TTL` proportional to full bucket refill duration (`2 * capacity / refill_rate`) to prevent Redis memory leaks from inactive clients.
* **Resilient Fail-Open Mode:** Configurable fallback allows traffic through if Redis experiences transient network partitions.

## Project Structure

```text
├── cmd/server/main.go          # HTTP server & graceful shutdown entrypoint
├── internal/
│   ├── limiter/
│   │   ├── limiter.go          # Core Token Bucket client wrapper
│   │   └── script.lua          # Atomic Redis Lua implementation
│   └── middleware/http.go      # Standard net/http middleware & RFC headers
├── tests/limiter_test.go       # Concurrency & burst unit tests
├── Dockerfile                  # Multi-stage distroless production image
└── docker-compose.yml          # Local Redis + Gateway stack
```

## Quick Start

### Run with Docker Compose
```bash
docker compose up --build
```

### Test Endpoints
```bash
# Send burst requests
for i in {1..12}; do
  curl -i -s http://localhost:8080/api/v1/resource | head -n 1
done
```

### Run Unit & Concurrency Tests
```bash
go test -v -race ./tests/...
```

## Configuration

| Environment Variable | Default | Description |
| :--- | :--- | :--- |
| `REDIS_ADDR` | `localhost:6379` | Redis instance address |
| `PORT` | `8080` | HTTP server listen port |
| `RATE_LIMIT_CAPACITY` | `10` | Maximum burst token capacity |
| `RATE_LIMIT_REFILL_RATE` | `2.0` | Tokens regenerated per second |
