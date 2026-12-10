// Package handlers contains Gin HTTP handlers for the CodeRush API.
//
// File: auth.go
// Purpose: Authentication endpoints, current-user endpoint, health check, and shared error helpers.
// Owner: Nella (auth & sessions), Athar (DTOs & /api/me)
// Expected: Implement bcrypt registration/login, scs session lifecycle, and safe user DTO responses.
package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorEnvelope struct {
	Error apiError `json:"error"`
}

func respondNotImplemented(c *gin.Context, owner string) {
	c.JSON(http.StatusNotImplemented, errorEnvelope{
		Error: apiError{
			Code:    "not_implemented",
			Message: fmt.Sprintf("TODO(%s)", owner),
		},
	})
}

// Healthz reports whether the HTTP server is up.
func Healthz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// TODO(Nella): Validate input, hash password with bcrypt, insert user via UserRepository, and start session.
func Register(c *gin.Context) {
	respondNotImplemented(c, "Nella")
}

// TODO(Nella): Verify credentials against bcrypt hash, renew scs session token, and set user ID/role in session.
func Login(c *gin.Context) {
	respondNotImplemented(c, "Nella")
}

// TODO(Nella): Destroy the active scs session and clear session cookie.
func Logout(c *gin.Context) {
	respondNotImplemented(c, "Nella")
}

// TODO(Athar): Return the currently authenticated user's safe DTO (never expose password_hash).
func Me(c *gin.Context) {
	respondNotImplemented(c, "Athar")
}
