// File: role.go
// Purpose: Role-based access control (RBAC) middleware.
// Owner: Athar
// Expected: Check authenticated user's role in Gin context against required role; return 403 if forbidden.
package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequireRole ensures the authenticated user holds the specified role (e.g., "admin").
func RequireRole(required string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := GetUserRole(c)
		if role == "" || role != required {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": gin.H{
					"code":    "forbidden",
					"message": "Insufficient permissions",
				},
			})
			return
		}
		c.Next()
	}
}

// IsOwnerOrAdmin checks whether the current user owns the resource or is an admin.
func IsOwnerOrAdmin(c *gin.Context, ownerID int) bool {
	if GetUserRole(c) == "admin" {
		return true
	}
	uid, ok := GetUserID(c)
	return ok && uid == ownerID
}
