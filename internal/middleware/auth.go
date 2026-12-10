// Package middleware provides HTTP middleware for authentication, RBAC, and security hardening.
//
// File: auth.go
// Purpose: Require an authenticated user session before accessing protected routes.
// Owner: Athar (auth/ownership middleware), Nella (scs session setup)
// Expected: Validate session via alexedwards/scs, attach user ID and role to Gin context, or return 401.
package middleware

import (
	"github.com/alexedwards/scs/v2"
	"github.com/gin-gonic/gin"
)

// RequireAuth ensures the caller has an active authenticated session.
// TODO(Athar): Read user ID & role from scs.SessionManager, set on gin.Context, return 401 if unauthenticated.
func RequireAuth(_ *scs.SessionManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}
