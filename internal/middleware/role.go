// File: role.go
// Purpose: Role-based access control (RBAC) middleware.
// Owner: Athar
// Expected: Check authenticated user's role in Gin context against required role; return 403 if forbidden.
package middleware

import "github.com/gin-gonic/gin"

// RequireRole ensures the authenticated user holds the specified role (e.g., "admin").
// TODO(Athar): Inspect user role from gin.Context and abort with 403 Forbidden if it does not match.
func RequireRole(_ string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}
