// File: logging.go
// Purpose: Structured HTTP request logging middleware.
// Owner: Nella
// Expected: Log method, path, status, latency, and client IP without leaking secrets or passwords.
package middleware

import "github.com/gin-gonic/gin"

// RequestLogger logs basic request metadata after each handler completes.
// TODO(Nella): Emit structured request logs (method, path, status, duration) while redacting sensitive headers/bodies.
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}
