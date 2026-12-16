package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/OJackO0218/Webpro-FP/internal/middleware"
	"github.com/gin-gonic/gin"
)

func TestSecurityHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.SecurityHeaders())
	r.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	for _, header := range []string{
		"Content-Security-Policy",
		"X-Content-Type-Options",
		"X-Frame-Options",
		"Referrer-Policy",
		"Permissions-Policy",
	} {
		if rec.Header().Get(header) == "" {
			t.Errorf("expected security header %q to be set", header)
		}
	}
}

func TestCSRFDoubleSubmit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.CSRF())
	r.GET("/token", func(c *gin.Context) { c.Status(http.StatusOK) })
	r.POST("/mutate", func(c *gin.Context) { c.Status(http.StatusCreated) })

	// 1. GET issues csrf_token cookie.
	getRec := httptest.NewRecorder()
	r.ServeHTTP(getRec, httptest.NewRequest(http.MethodGet, "/token", nil))
	var csrfCookie *http.Cookie
	for _, ck := range getRec.Result().Cookies() {
		if ck.Name == middleware.CSRFCookieName {
			csrfCookie = ck
		}
	}
	if csrfCookie == nil || csrfCookie.Value == "" {
		t.Fatalf("expected GET to issue %s cookie", middleware.CSRFCookieName)
	}

	// 2. POST without token is rejected with 403.
	noTokenRec := httptest.NewRecorder()
	r.ServeHTTP(noTokenRec, httptest.NewRequest(http.MethodPost, "/mutate", nil))
	if noTokenRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without CSRF token, got %d", noTokenRec.Code)
	}

	// 3. POST with mismatched header is rejected with 403.
	badReq := httptest.NewRequest(http.MethodPost, "/mutate", nil)
	badReq.AddCookie(csrfCookie)
	badReq.Header.Set(middleware.CSRFHeaderName, "wrong-token")
	badRec := httptest.NewRecorder()
	r.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 with mismatched CSRF token, got %d", badRec.Code)
	}

	// 4. POST with matching cookie + header succeeds.
	okReq := httptest.NewRequest(http.MethodPost, "/mutate", nil)
	okReq.AddCookie(csrfCookie)
	okReq.Header.Set(middleware.CSRFHeaderName, csrfCookie.Value)
	okRec := httptest.NewRecorder()
	r.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 with valid CSRF token, got %d", okRec.Code)
	}
}

func TestRateLimitBurst(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.NewRateLimit(0.01, 2, 0.01, 2, 0.01, 2))
	r.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })

	for i := 0; i < 2; i++ {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.RemoteAddr = "203.0.113.10:12345"
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d expected 200, got %d", i+1, rec.Code)
		}
	}

	// 3rd immediate request exceeds burst=2 -> 429.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.RemoteAddr = "203.0.113.10:12345"
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 when rate limit exceeded, got %d", rec.Code)
	}
}
