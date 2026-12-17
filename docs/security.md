# CodeRush Security Checklist

Owners: **Nella** (security hardening & core backend), **Athar** (auth/role/ownership middleware & DTOs), **Hussein** (parameterized SQL, Judge0 client & XSS-safe frontend)

All security controls below are implemented and verified.

| Security Measure | Owner | Where Implemented | How Tested | Status |
| --- | --- | --- | --- | --- |
| Password hashing (bcrypt, cost >= 12) | Nella | `internal/handlers/auth.go` | `TestAuthSessionLifecycle` & `TestAuthErrorCases` | Implemented |
| Prepared statements (`?` placeholders via `sqlx`, zero SQL string concatenation) | Hussein | `internal/repository/*.go` | Code review across all 8 repositories (100% `?` placeholders) | Implemented |
| Cookie sessions (`alexedwards/scs` with `HttpOnly`, `SameSite=Lax`, `Secure` in prod, token renewal on login) | Nella / Athar | `cmd/server/main.go`, `internal/handlers/auth.go`, `internal/middleware/auth.go` | `TestAuthSessionLifecycle` (register, cookie auth, logout invalidation, login) | Implemented |
| RBAC & resource ownership checks (`RequireRole("admin")`, submission ownership) | Athar | `internal/middleware/role.go`, `internal/handlers/submissions.go`, `internal/handlers/admin.go` | `TestRBACAndDTORedaction` (non-admin gets `403` on `/api/admin/*` and other users' submissions) | Implemented |
| Input validation (language allow-list, payload size limits, field bounds) | Nella | `internal/validation/validation.go` | `TestValidateLanguage`, `TestValidateSourceCode`, `TestValidateFields` | Implemented |
| Rate limiting (global + stricter limits on `/api/auth/*` and `/api/submissions`) | Nella | `internal/middleware/ratelimit.go` | `TestRateLimitBurst` (verifies `429 Too Many Requests`) | Implemented |
| CSRF protection (`X-CSRF-Token` validation on mutating routes) | Nella | `internal/middleware/csrf.go`, `web/js/api.js`, `web/index.html` | `TestCSRFDoubleSubmit` (verifies missing/bad token returns `403`) | Implemented |
| Security headers (CSP, `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`) | Nella | `internal/middleware/headers.go` | `TestSecurityHeaders` | Implemented |
| Secrets in `.env` / environment only (never committed; `.env` in `.gitignore`, prod validation) | Nella | `internal/config/config.go`, `.gitignore`, `.env.example` | `TestConfigValidateProduction` + `git status` | Implemented |
| Judge0 sandbox limits (CPU time, memory limit, HTTP timeout, bounded batch polling, no user-controlled URLs) | Hussein | `internal/services/judge0.go`, `internal/services/gameplay.go` | `TestJudge0SandboxLimitsAndCompileOutput` | Implemented |
| Data protection (DTOs strip `password_hash`, `correct_answer`, `bug_line_number`, `fixed_line`, hidden test cases; frontend uses `textContent` only) | Athar / Hussein | `internal/models/*.go`, `internal/handlers/*.go`, `web/js/*.js` | `TestRBACAndDTORedaction` + `web/js/` `innerHTML` audit | Implemented |
