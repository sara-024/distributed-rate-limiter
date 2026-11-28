package middleware

import (
	"net"
	"net/http"
	"strconv"

	"github.com/sara-024/distributed-rate-limiter/internal/limiter"
)

type KeyExtractor func(r *http.Request) string

func IPKeyExtractor(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return xff
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func RateLimitMiddleware(rl *limiter.TokenBucketLimiter, maxCapacity int, extractor KeyExtractor) func(http.Handler) http.Handler {
	if extractor == nil {
		extractor = IPKeyExtractor
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := extractor(r)
			res, err := rl.Allow(r.Context(), key)
			if err != nil {
				http.Error(w, "Internal Rate Limiter Error", http.StatusInternalServerError)
				return
			}

			w.Header().Set("X-RateLimit-Limit", strconv.Itoa(maxCapacity))
			w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(res.Remaining))

			if !res.Allowed {
				retrySeconds := int(res.RetryAfter.Seconds())
				if retrySeconds < 1 {
					retrySeconds = 1
				}
				w.Header().Set("Retry-After", strconv.Itoa(retrySeconds))
				http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
