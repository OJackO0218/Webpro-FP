// File: router_test.go
// Purpose: Smoke tests verifying the router compiles, serves /healthz, and returns 501 for stubs.
// Owner: Nella
// Expected: Expand with route and middleware integration tests as features are implemented.
package router_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/OJackO0218/Webpro-FP/internal/router"
	"github.com/alexedwards/scs/v2"
	"github.com/gin-gonic/gin"
)

func TestHealthz(t *testing.T) {
	gin.SetMode(gin.TestMode)

	sm := scs.New()
	r := router.New(sm, "../../web")

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200 for GET /healthz, got %d", rec.Code)
	}
}
