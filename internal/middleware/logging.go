// File: logging.go
// Purpose: Structured HTTP request logging middleware.
// Owner: Nella
// Expected: Log method, path, status, latency, and client IP without leaking secrets or passwords.
package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

// RequestLogger logs structured request metadata after each handler completes.
// Sensitive headers (Cookie, Authorization, X-CSRF-Token) and request bodies are never logged.
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path

		c.Next()

		slog.Info("http_request",
			"method", c.Request.Method,
			"path", path,
			"status", c.Writer.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
			"client_ip", c.ClientIP(),
		)
	}
}
