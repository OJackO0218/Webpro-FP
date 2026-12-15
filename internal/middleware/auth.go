// Package middleware provides HTTP middleware for authentication, RBAC, and security hardening.
//
// File: auth.go
// Purpose: Require an authenticated user session before accessing protected routes.
// Owner: Athar (auth/ownership middleware), Nella (scs session setup)
// Expected: Validate session via alexedwards/scs, attach user ID and role to Gin context, or return 401.
package middleware

import (
	"net/http"

	"github.com/alexedwards/scs/v2"
	"github.com/gin-gonic/gin"
)

const (
	ContextUserIDKey = "user_id"
	ContextRoleKey   = "user_role"
)

// RequireAuth ensures the caller has an active authenticated session.
func RequireAuth(sm *scs.SessionManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		if sm == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{
					"code":    "unauthorized",
					"message": "Authentication required",
				},
			})
			return
		}

		userID := sm.GetInt(c.Request.Context(), "user_id")
		if userID <= 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{
					"code":    "unauthorized",
					"message": "Authentication required",
				},
			})
			return
		}

		role := sm.GetString(c.Request.Context(), "role")
		if role == "" {
			role = "user"
		}

		c.Set(ContextUserIDKey, userID)
		c.Set(ContextRoleKey, role)
		c.Next()
	}
}

// GetUserID returns the authenticated user's ID from Gin context.
func GetUserID(c *gin.Context) (int, bool) {
	v, ok := c.Get(ContextUserIDKey)
	if !ok {
		return 0, false
	}
	id, ok := v.(int)
	return id, ok && id > 0
}

// GetUserRole returns the authenticated user's role from Gin context.
func GetUserRole(c *gin.Context) string {
	v, ok := c.Get(ContextRoleKey)
	if !ok {
		return ""
	}
	role, _ := v.(string)
	return role
}
