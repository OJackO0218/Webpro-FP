// File: router_test.go
// Purpose: HTTP integration tests verifying /healthz, scs session lifecycle, RequireAuth, and auth handlers.
// Owner: Nella
// Expected: Expand with route and middleware integration tests as features are implemented.
package router_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/OJackO0218/Webpro-FP/internal/models"
	"github.com/OJackO0218/Webpro-FP/internal/repository"
	"github.com/OJackO0218/Webpro-FP/internal/router"
	"github.com/alexedwards/scs/v2"
	"github.com/gin-gonic/gin"
)

type fakeUserRepo struct {
	nextID uint64
	byID   map[uint64]*models.User
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{
		nextID: 1,
		byID:   make(map[uint64]*models.User),
	}
}

func (f *fakeUserRepo) Create(_ context.Context, user *models.User) error {
	for _, existing := range f.byID {
		if existing.Email == user.Email || existing.Username == user.Username {
			return repository.ErrDuplicateEntry
		}
	}
	user.ID = f.nextID
	f.nextID++
	user.CreatedAt = time.Now().UTC()
	cp := *user
	f.byID[user.ID] = &cp
	return nil
}

func (f *fakeUserRepo) GetByID(_ context.Context, id uint64) (*models.User, error) {
	u, ok := f.byID[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	cp := *u
	return &cp, nil
}

func (f *fakeUserRepo) GetByEmail(_ context.Context, email string) (*models.User, error) {
	for _, u := range f.byID {
		if u.Email == email {
			cp := *u
			return &cp, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (f *fakeUserRepo) GetByUsername(_ context.Context, username string) (*models.User, error) {
	for _, u := range f.byID {
		if u.Username == username {
			cp := *u
			return &cp, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (f *fakeUserRepo) List(_ context.Context) ([]models.User, error) {
	out := make([]models.User, 0, len(f.byID))
	for _, u := range f.byID {
		out = append(out, *u)
	}
	return out, nil
}

func (f *fakeUserRepo) UpdateRole(_ context.Context, id uint64, role string) error {
	u, ok := f.byID[id]
	if !ok {
		return repository.ErrNotFound
	}
	u.Role = role
	return nil
}

func newTestServer() (http.Handler, *fakeUserRepo) {
	gin.SetMode(gin.TestMode)
	sm := scs.New()
	repo := newFakeUserRepo()
	engine := router.New(router.Deps{
		SessionManager: sm,
		Users:          repo,
		WebDir:         "../../web",
	})
	return sm.LoadAndSave(engine), repo
}

func doJSON(h http.Handler, method, path string, body any, cookies []*http.Cookie) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	for _, ck := range cookies {
		req.AddCookie(ck)
	}
	if method != http.MethodGet && method != http.MethodHead && method != http.MethodOptions {
		const testCSRFToken = "test-csrf-token-value"
		req.AddCookie(&http.Cookie{Name: "csrf_token", Value: testCSRFToken})
		req.Header.Set("X-CSRF-Token", testCSRFToken)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHealthz(t *testing.T) {
	h, _ := newTestServer()
	rec := doJSON(h, http.MethodGet, "/healthz", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200 for GET /healthz, got %d", rec.Code)
	}
}

func TestAuthSessionLifecycle(t *testing.T) {
	h, _ := newTestServer()

	// 1. Unauthenticated request to protected route must fail with 401 (Athar's RequireAuth).
	rec := doJSON(h, http.MethodGet, "/api/me", nil, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 unauthenticated on /api/me, got %d", rec.Code)
	}

	// 2. Register a new user.
	regRec := doJSON(h, http.MethodPost, "/api/auth/register", map[string]string{
		"username": "nella_dev",
		"email":    "nella@example.com",
		"password": "supersecretpassword",
	}, nil)
	if regRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on register, got %d: %s", regRec.Code, regRec.Body.String())
	}
	if strings.Contains(regRec.Body.String(), "password_hash") {
		t.Fatalf("register response must never expose password_hash")
	}
	cookies := regRec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatalf("expected session cookie to be set on register")
	}

	// 3. Authenticated request with session cookie should pass RequireAuth and return 200 on /api/me.
	meRec := doJSON(h, http.MethodGet, "/api/me", nil, cookies)
	if meRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/me, got %d", meRec.Code)
	}
	if strings.Contains(meRec.Body.String(), "password_hash") {
		t.Fatalf("/api/me response must never expose password_hash")
	}

	// 4. Logout destroys the session.
	logoutRec := doJSON(h, http.MethodPost, "/api/auth/logout", nil, cookies)
	if logoutRec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 on logout, got %d", logoutRec.Code)
	}

	// 5. Previous session cookie is no longer valid.
	meAfterLogout := doJSON(h, http.MethodGet, "/api/me", nil, cookies)
	if meAfterLogout.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 after logout, got %d", meAfterLogout.Code)
	}

	// 6. Login with valid credentials creates a fresh session.
	loginRec := doJSON(h, http.MethodPost, "/api/auth/login", map[string]string{
		"email":    "nella@example.com",
		"password": "supersecretpassword",
	}, nil)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on login, got %d: %s", loginRec.Code, loginRec.Body.String())
	}
	loginCookies := loginRec.Result().Cookies()
	if len(loginCookies) == 0 {
		t.Fatalf("expected session cookie on login")
	}

	meAfterLogin := doJSON(h, http.MethodGet, "/api/me", nil, loginCookies)
	if meAfterLogin.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/me after login, got %d", meAfterLogin.Code)
	}
}

func TestAuthErrorCases(t *testing.T) {
	h, _ := newTestServer()

	// Short password rejected with 400.
	shortRec := doJSON(h, http.MethodPost, "/api/auth/register", map[string]string{
		"username": "alice",
		"email":    "alice@example.com",
		"password": "short",
	}, nil)
	if shortRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for short password, got %d", shortRec.Code)
	}

	// Valid registration.
	okRec := doJSON(h, http.MethodPost, "/api/auth/register", map[string]string{
		"username": "alice",
		"email":    "alice@example.com",
		"password": "validpassword123",
	}, nil)
	if okRec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", okRec.Code)
	}

	// Duplicate email rejected with 409.
	dupRec := doJSON(h, http.MethodPost, "/api/auth/register", map[string]string{
		"username": "alice2",
		"email":    "alice@example.com",
		"password": "validpassword123",
	}, nil)
	if dupRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate email, got %d", dupRec.Code)
	}

	// Wrong password rejected with 401.
	badLogin := doJSON(h, http.MethodPost, "/api/auth/login", map[string]string{
		"email":    "alice@example.com",
		"password": "wrongpassword123",
	}, nil)
	if badLogin.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong password, got %d", badLogin.Code)
	}
}
