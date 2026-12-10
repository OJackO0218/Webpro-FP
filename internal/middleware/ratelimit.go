// File: ratelimit.go
// Purpose: Request rate limiting middleware to prevent brute-force and Judge0 abuse.
// Owner: Nella
// Expected: Enforce per-IP and per-user rate limits (stricter on /api/auth/* and /api/submissions), return 429.
package middleware

import "github.com/gin-gonic/gin"

// RateLimit throttles excessive requests from a single client.
// TODO(Nella): Implement token-bucket rate limiter and return HTTP 429 when exceeded.
func RateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}
