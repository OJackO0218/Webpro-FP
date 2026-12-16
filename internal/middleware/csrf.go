// File: csrf.go
// Purpose: Cross-Site Request Forgery (CSRF) protection middleware.
// Owner: Nella
// Expected: Issue CSRF token cookie/meta value and validate X-CSRF-Token header on state-changing requests.
package middleware

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	CSRFCookieName = "csrf_token"
	CSRFHeaderName = "X-CSRF-Token"
	csrfTokenBytes = 32
)

// CSRF implements double-submit cookie CSRF protection.
// Safe methods (GET, HEAD, OPTIONS) ensure a `csrf_token` cookie is set so frontend JS
// can read it and send it back in the `X-CSRF-Token` header on mutating requests.
func CSRF() gin.HandlerFunc {
	return func(c *gin.Context) {
		cookieToken, err := c.Cookie(CSRFCookieName)

		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			if err != nil || cookieToken == "" {
				token, genErr := generateCSRFToken()
				if genErr == nil {
					isSecure := c.Request.TLS != nil || strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https")
					http.SetCookie(c.Writer, &http.Cookie{
						Name:     CSRFCookieName,
						Value:    token,
						Path:     "/",
						HttpOnly: false, // Must be readable by same-origin JS (web/js/api.js & web/index.html)
						Secure:   isSecure,
						SameSite: http.SameSiteLaxMode,
					})
				}
			}
			c.Next()
			return
		}

		headerToken := c.GetHeader(CSRFHeaderName)
		if err != nil || cookieToken == "" || headerToken == "" ||
			subtle.ConstantTimeCompare([]byte(cookieToken), []byte(headerToken)) != 1 {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": gin.H{
					"code":    "forbidden",
					"message": "Invalid or missing CSRF token",
				},
			})
			return
		}

		c.Next()
	}
}

func generateCSRFToken() (string, error) {
	buf := make([]byte, csrfTokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
