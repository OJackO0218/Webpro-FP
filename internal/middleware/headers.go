// File: headers.go
// Purpose: Attach standard HTTP security response headers.
// Owner: Nella
// Expected: Set CSP, X-Content-Type-Options, X-Frame-Options, Referrer-Policy, and HSTS (in prod).
package middleware

import "github.com/gin-gonic/gin"

// SecurityHeaders sets defensive HTTP response headers on every response.
// TODO(Nella): Add Content-Security-Policy, X-Content-Type-Options, X-Frame-Options, Referrer-Policy.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}
