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

type testQuizRepo struct{ items []models.CodeQuiz }

func (r *testQuizRepo) List(_ context.Context) ([]models.CodeQuiz, error) { return r.items, nil }
func (r *testQuizRepo) GetByID(_ context.Context, _ uint64) (*models.CodeQuiz, error) {
	return nil, repository.ErrNotFound
}
func (r *testQuizRepo) Create(_ context.Context, _ *models.CodeQuiz) error { return nil }
func (r *testQuizRepo) Update(_ context.Context, _ *models.CodeQuiz) error { return nil }
func (r *testQuizRepo) Delete(_ context.Context, _ uint64) error           { return nil }

type testBugRepo struct{ items []models.BugQuestion }

func (r *testBugRepo) List(_ context.Context) ([]models.BugQuestion, error) { return r.items, nil }
func (r *testBugRepo) GetByID(_ context.Context, _ uint64) (*models.BugQuestion, error) {
	return nil, repository.ErrNotFound
}
func (r *testBugRepo) Create(_ context.Context, _ *models.BugQuestion) error { return nil }
func (r *testBugRepo) Update(_ context.Context, _ *models.BugQuestion) error { return nil }
func (r *testBugRepo) Delete(_ context.Context, _ uint64) error              { return nil }

type testSubRepo struct{ sub *models.Submission }

func (r *testSubRepo) Create(_ context.Context, _ *models.Submission) error { return nil }
func (r *testSubRepo) GetByID(_ context.Context, id uint64) (*models.Submission, error) {
	if r.sub != nil && r.sub.ID == id {
		return r.sub, nil
	}
	return nil, repository.ErrNotFound
}
func (r *testSubRepo) ListByUserID(_ context.Context, _ uint64) ([]models.Submission, error) {
	return nil, nil
}
func (r *testSubRepo) UpdateResult(_ context.Context, _ *models.Submission) error { return nil }

func TestRBACAndDTORedaction(t *testing.T) {
	gin.SetMode(gin.TestMode)
	sm := scs.New()
	users := newFakeUserRepo()
	engine := router.New(router.Deps{
		SessionManager: sm,
		Users:          users,
		Quizzes: &testQuizRepo{items: []models.CodeQuiz{{
			ID: 1, Title: "Print", Language: "python", CodeTemplate: `___("hi")`,
			ExpectedOutput: "hi", CorrectAnswer: "SECRET_ANSWER", Explanation: "SECRET_EXPLANATION",
		}}},
		BugQuestions: &testBugRepo{items: []models.BugQuestion{{
			ID: 1, Title: "Bug", Language: "c", BuggyCode: "int x = 1",
			BugLineNumber: 1, FixedLine: "SECRET_FIX", ExpectedOutput: "1", Explanation: "SECRET_EXPLANATION",
		}}},
		Submissions: &testSubRepo{sub: &models.Submission{
			ID: 99, UserID: 2, Language: "python", Status: "accepted",
		}},
		WebDir: "../../web",
	})
	h := sm.LoadAndSave(engine)

	// Register regular user (ID 1).
	regRec := doJSON(h, http.MethodPost, "/api/auth/register", map[string]string{
		"username": "regular_user",
		"email":    "regular@example.com",
		"password": "validpassword123",
	}, nil)
	if regRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on register, got %d", regRec.Code)
	}
	userCookies := regRec.Result().Cookies()

	// 1. Regular user must get 403 on /api/admin/users and /admin.html.
	adminRec := doJSON(h, http.MethodGet, "/api/admin/users", nil, userCookies)
	if adminRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin on /api/admin/users, got %d", adminRec.Code)
	}
	adminPageRec := doJSON(h, http.MethodGet, "/admin.html", nil, userCookies)
	if adminPageRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin on /admin.html, got %d", adminPageRec.Code)
	}

	// 2. Regular user (ID 1) must get 403 on another user's (ID 2) submission.
	subRec := doJSON(h, http.MethodGet, "/api/submissions/99", nil, userCookies)
	if subRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when viewing another user's submission, got %d", subRec.Code)
	}

	// 3. /api/quizzes must strip correct_answer and explanation.
	quizRec := doJSON(h, http.MethodGet, "/api/quizzes", nil, userCookies)
	if quizRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/quizzes, got %d", quizRec.Code)
	}
	if strings.Contains(quizRec.Body.String(), "SECRET_ANSWER") || strings.Contains(quizRec.Body.String(), "SECRET_EXPLANATION") {
		t.Fatalf("/api/quizzes leaked answer key or explanation: %s", quizRec.Body.String())
	}

	// 4. /api/bug-questions must strip bug_line_number, fixed_line, and explanation.
	bugRec := doJSON(h, http.MethodGet, "/api/bug-questions", nil, userCookies)
	if bugRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/bug-questions, got %d", bugRec.Code)
	}
	if strings.Contains(bugRec.Body.String(), "bug_line_number") || strings.Contains(bugRec.Body.String(), "SECRET_FIX") || strings.Contains(bugRec.Body.String(), "SECRET_EXPLANATION") {
		t.Fatalf("/api/bug-questions leaked answer key or explanation: %s", bugRec.Body.String())
	}
}
