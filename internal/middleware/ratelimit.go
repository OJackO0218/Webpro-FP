// File: ratelimit.go
// Purpose: Request rate limiting middleware to prevent brute-force and Judge0 abuse.
// Owner: Nella
// Expected: Enforce per-IP and per-user rate limits (stricter on /api/auth/* and /api/submissions), return 429.
package middleware

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type tokenBucket struct {
	tokens   float64
	lastSeen time.Time
}

type ipLimiter struct {
	mu      sync.Mutex
	rate    float64 // tokens refilled per second
	burst   float64 // max tokens
	buckets map[string]*tokenBucket
}

func newIPLimiter(ratePerSec, burst float64) *ipLimiter {
	return &ipLimiter{
		rate:    ratePerSec,
		burst:   burst,
		buckets: make(map[string]*tokenBucket),
	}
}

func (l *ipLimiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	// Evict stale entries occasionally to keep memory bounded.
	if len(l.buckets) > 1000 {
		cutoff := now.Add(-10 * time.Minute)
		for k, b := range l.buckets {
			if b.lastSeen.Before(cutoff) {
				delete(l.buckets, k)
			}
		}
	}

	b, ok := l.buckets[key]
	if !ok {
		l.buckets[key] = &tokenBucket{
			tokens:   l.burst - 1,
			lastSeen: now,
		}
		return true
	}

	elapsed := now.Sub(b.lastSeen).Seconds()
	b.lastSeen = now
	b.tokens += elapsed * l.rate
	if b.tokens > l.burst {
		b.tokens = l.burst
	}
	if b.tokens < 1 {
		return false
	}
	b.tokens -= 1
	return true
}

// RateLimit throttles excessive requests per client IP, with stricter limits on
// /api/auth/* (brute-force protection) and /api/submissions (Judge0 quota protection).
func RateLimit() gin.HandlerFunc {
	return NewRateLimit(
		2.0, 30, // global: 120 req/min, burst 30
		20.0/60.0, 10, // auth: 20 req/min, burst 10
		15.0/60.0, 5, // submissions: 15 req/min, burst 5
	)
}

// NewRateLimit constructs a configurable rate-limiting middleware (useful for tests).
func NewRateLimit(globalRate, globalBurst, authRate, authBurst, subRate, subBurst float64) gin.HandlerFunc {
	globalLimiter := newIPLimiter(globalRate, globalBurst)
	authLimiter := newIPLimiter(authRate, authBurst)
	subLimiter := newIPLimiter(subRate, subBurst)

	return func(c *gin.Context) {
		ip := c.ClientIP()
		path := c.Request.URL.Path
		now := time.Now()

		allowed := globalLimiter.allow(ip, now)
		if allowed && strings.HasPrefix(path, "/api/auth/") {
			allowed = authLimiter.allow(ip, now)
		}
		if allowed && strings.HasPrefix(path, "/api/submissions") && c.Request.Method == http.MethodPost {
			allowed = subLimiter.allow(ip, now)
		}

		if !allowed {
			c.Header("Retry-After", "10")
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": gin.H{
					"code":    "rate_limited",
					"message": "Too many requests; please try again later",
				},
			})
			return
		}

		c.Next()
	}
}
