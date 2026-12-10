# CodeRush API Contract

Owner: **Athar** (API contract & response DTOs)

> **Note:** Changes to endpoint paths, request payloads, or response shapes must go through a PR approved by Athar (see `CONTRIBUTING.md`).

## Standard Error Format

All error responses return JSON with the following envelope:

```json
{
  "error": {
    "code": "not_implemented",
    "message": "TODO(Owner)"
  }
}
```

Common status codes:
- `400` (`bad_request`): validation failure or malformed JSON
- `401` (`unauthorized`): missing or expired session
- `403` (`forbidden`): insufficient role, failed ownership check, or invalid CSRF token
- `404` (`not_found`): resource does not exist
- `429` (`rate_limited`): too many requests
- `501` (`not_implemented`): scaffold placeholder endpoint

## Endpoints

### Public

| Method | Path | Access | Request Body | Response Shape | Owner |
| --- | --- | --- | --- | --- | --- |
| `GET` | `/healthz` | Public | — | `{"status":"ok"}` | Nella |
| `POST` | `/api/auth/register` | Public | `{"username","email","password"}` | `201` `{"user":{"id","username","email","role"}}` | Nella |
| `POST` | `/api/auth/login` | Public | `{"email","password"}` | `200` `{"user":{"id","username","email","role"}}` (sets session cookie) | Nella |

### Authenticated User (`RequireAuth`)

| Method | Path | Access | Request Body | Response Shape | Owner |
| --- | --- | --- | --- | --- | --- |
| `POST` | `/api/auth/logout` | User | — | `204` No Content (clears session cookie) | Nella |
| `GET` | `/api/me` | User | — | `200` `{"id","username","email","role","created_at"}` | Athar |
| `GET` | `/api/challenges/daily` | User | — | `200` `{"id","title","description","difficulty","publish_date","starter_code","sample_test_cases":[...]}` (excludes hidden test cases) | Nella / Athar |
| `POST` | `/api/submissions` | User | `{"challenge_id","language","source_code"}` | `201` `{"id","status","stdout","stderr","time_ms","memory_kb","points"}` | Nella |
| `GET` | `/api/submissions/:id` | User (owner or admin) | — | `200` `{"id","user_id","language","status","stdout","stderr","time_ms","memory_kb","created_at"}` | Athar |
| `GET` | `/api/quizzes` | User | — | `200` `[{"id","title","language","code_template","expected_output"}]` (omits `correct_answer`) | Athar |
| `POST` | `/api/quizzes/:id/answers` | User | `{"answer","session_id?"}` | `200` `{"correct":bool,"points":int,"explanation":string}` | Nella |
| `GET` | `/api/bug-questions` | User | — | `200` `[{"id","title","language","buggy_code","expected_output"}]` (omits `bug_line_number`, `fixed_line`) | Athar |
| `POST` | `/api/bug-questions/:id/attempts` | User | `{"line_number","elapsed_ms","session_id?"}` | `200` `{"correct":bool,"points":int,"bug_line_number":int,"fixed_line":string,"explanation":string}` | Nella |
| `GET` | `/api/leaderboard` | User | Query: `?mode=daily\|quiz\|bug` | `200` `[{"rank","user_id","username","total_points"}]` | Nella |

### Admin (`/api/admin`, `RequireAuth` + `RequireRole("admin")`)

| Method | Path | Access | Request Body | Response Shape | Owner |
| --- | --- | --- | --- | --- | --- |
| `GET` | `/api/admin/challenges` | Admin | — | `200` `[Challenge]` | Hussein |
| `POST` | `/api/admin/challenges` | Admin | `{"title","description","difficulty","publish_date","starter_code"}` | `201` `Challenge` | Hussein |
| `GET` | `/api/admin/challenges/:id` | Admin | — | `200` `Challenge` | Hussein |
| `PUT` | `/api/admin/challenges/:id` | Admin | `{"title","description","difficulty","publish_date","starter_code"}` | `200` `Challenge` | Hussein |
| `DELETE` | `/api/admin/challenges/:id` | Admin | — | `204` No Content | Hussein |
| `GET` | `/api/admin/challenges/:id/test-cases` | Admin | — | `200` `[TestCase]` (includes hidden test cases) | Hussein |
| `POST` | `/api/admin/challenges/:id/test-cases` | Admin | `{"input","expected_output","is_hidden","points_weight"}` | `201` `TestCase` | Hussein |
| `PUT` | `/api/admin/challenges/:id/test-cases/:testCaseId` | Admin | `{"input","expected_output","is_hidden","points_weight"}` | `200` `TestCase` | Hussein |
| `DELETE` | `/api/admin/challenges/:id/test-cases/:testCaseId` | Admin | — | `204` No Content | Hussein |
| `GET` | `/api/admin/quizzes` | Admin | — | `200` `[CodeQuiz]` (includes `correct_answer`) | Hussein |
| `POST` | `/api/admin/quizzes` | Admin | `{"title","language","code_template","expected_output","correct_answer","explanation"}` | `201` `CodeQuiz` | Hussein |
| `GET` | `/api/admin/quizzes/:id` | Admin | — | `200` `CodeQuiz` | Hussein |
| `PUT` | `/api/admin/quizzes/:id` | Admin | `{"title","language","code_template","expected_output","correct_answer","explanation"}` | `200` `CodeQuiz` | Hussein |
| `DELETE` | `/api/admin/quizzes/:id` | Admin | — | `204` No Content | Hussein |
| `GET` | `/api/admin/bug-questions` | Admin | — | `200` `[BugQuestion]` (includes `bug_line_number`, `fixed_line`) | Hussein |
| `POST` | `/api/admin/bug-questions` | Admin | `{"title","language","buggy_code","bug_line_number","fixed_line","expected_output","explanation"}` | `201` `BugQuestion` | Hussein |
| `GET` | `/api/admin/bug-questions/:id` | Admin | — | `200` `BugQuestion` | Hussein |
| `PUT` | `/api/admin/bug-questions/:id` | Admin | `{"title","language","buggy_code","bug_line_number","fixed_line","expected_output","explanation"}` | `200` `BugQuestion` | Hussein |
| `DELETE` | `/api/admin/bug-questions/:id` | Admin | — | `204` No Content | Hussein |
| `GET` | `/api/admin/users` | Admin | — | `200` `[{"id","username","email","role","created_at"}]` | Hussein |
| `PATCH` | `/api/admin/users/:id/role` | Admin | `{"role":"user"\|"admin"}` | `200` `{"id","username","email","role"}` | Athar |
