package middleware

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"notes-api/internal/platform/apperror"

	"github.com/gin-gonic/gin"
)

// rateLimiter allows each key at most limit requests in any window of time.
// It lives in memory, which is enough for a single server.
type rateLimiter struct {
	limit  int
	window time.Duration
	now    func() time.Time // replaced in tests

	mu        sync.Mutex // requests run concurrently and share the map
	hits      map[string][]time.Time
	lastSweep time.Time
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	return &rateLimiter{
		limit:  limit,
		window: window,
		now:    time.Now,
		hits:   make(map[string][]time.Time),
	}
}

// allow records a request and reports whether it is within the limit. When it
// is not, it also returns how long to wait.
func (l *rateLimiter) allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	cutoff := now.Add(-l.window)

	// Once per window, forget clients that have gone quiet.
	if now.Sub(l.lastSweep) >= l.window {
		for k, times := range l.hits {
			if !times[len(times)-1].After(cutoff) {
				delete(l.hits, k)
			}
		}
		l.lastSweep = now
	}

	times := l.hits[key]
	for len(times) > 0 && !times[0].After(cutoff) {
		times = times[1:]
	}

	if len(times) >= l.limit {
		l.hits[key] = times
		return false, times[0].Sub(cutoff)
	}

	l.hits[key] = append(times, now)

	return true, 0
}

// RateLimit allows each client IP at most limit requests per window. Every
// call creates its own counter.
func RateLimit(limit int, window time.Duration) gin.HandlerFunc {
	limiter := newRateLimiter(limit, window)

	return func(c *gin.Context) {
		allowed, wait := limiter.allow(c.ClientIP())
		if allowed {
			c.Next()
			return
		}

		c.Header("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
		c.Error(apperror.New(http.StatusTooManyRequests, "RATE_LIMITED",
			"Too many requests, please try again later"))
		c.Abort()
	}
}
