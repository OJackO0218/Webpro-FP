# Webpro-FP

Requirements:
User Managemenet
Stack: Go
1. apply crud relational tables
2. read external api
3. provide secure api
4. apply security hardening

---

## CodeRush — Project Overview

**CodeRush** is a web-based programming game platform where users practise **C**, **C++**, and **Python** across three modes:

- **Mode A — Daily Coding Challenge:** Write code and run it against public and hidden test cases.
- **Mode B — Complete the Code:** Fill in a missing line or expression (`___`) and get auto-evaluated.
- **Mode C — Bug Bounty:** Shooting-gallery style game where players identify and "shoot" the buggy line of code; scored by accuracy and time.

Code execution is powered by the external **Judge0 CE** API. The platform also includes registration/login, role-based access control (`user`, `admin`), scoring, leaderboards, and an admin management panel.

## Tech Stack

- **Backend:** Go (`gin-gonic/gin`), `jmoiron/sqlx` + `go-sql-driver/mysql` (raw SQL with `?` placeholders), `joho/godotenv`, cookie sessions via `alexedwards/scs/v2`
- **Database:** MySQL 8 (Docker Compose + SQL migrations in `migrations/`)
- **External API:** Judge0 CE
- **Frontend:** Plain HTML5, CSS3, and vanilla JavaScript served from `/web` by the Go server

## Prerequisites

- Go 1.24+ (matching `go.mod`)
- Docker & Docker Compose (for local MySQL 8)
- `make`

## Quick Start

1. Clone the repository:
   ```bash
   git clone https://github.com/OJackO0218/Webpro-FP.git
   cd Webpro-FP
   ```
2. Copy the example environment file and adjust values as needed:
   ```bash
   cp .env.example .env
   ```
3. Start MySQL 8 via Docker Compose:
   ```bash
   make db-up
   ```
4. Apply the initial schema migration and seed demo data:
   ```bash
   make migrate-up
   make seed
   ```
5. Run the Go server:
   ```bash
   make run
   ```
   > **Frontend-only tip:** To start the server without MySQL running, set `SKIP_DB=true` in `.env` or run `SKIP_DB=true make run`.

The server listens on `http://localhost:8080` by default. Check `GET /healthz` to verify it is up.

## Folder Structure

```text
cmd/server/           Application entry point (config, DB, sessions, graceful shutdown)
internal/config/      Environment configuration loader
internal/db/          MySQL connection pool setup (sqlx)
internal/models/      Go structs matching database tables (one file per table)
internal/repository/  MySQL repository interfaces and stubs (raw SQL with ? placeholders)
internal/handlers/    Gin HTTP handler stubs
internal/middleware/  Auth, RBAC, CSRF, rate limit, security headers, logging middleware
internal/services/    Judge0 CE client, scoring, and gameplay orchestration
internal/validation/  Input validation helpers
internal/router/      Route registration, middleware order, and static file serving
migrations/           MySQL up/down migrations and demo seed data
web/                  Plain HTML pages, base CSS design system, and vanilla JS controllers
docs/                 API contract, security checklist, and wireframes
```

## Team Ownership

| Teammate | Ownership |
| --- | --- |
| **Hussein** | CRUD on relational tables (`migrations/`, `internal/repository/`, admin handlers & pages), external API client (`internal/services/judge0.go`), Frontend (`web/*.html`, `web/js/*.js`) |
| **Athar** | Secure API (`internal/middleware/auth.go`, `role.go`, ownership checks, response DTOs, `docs/api.md`), UI/UX (`web/css/main.css`, `docs/wireframes/`) |
| **Nella** | Backend core (`cmd/server/`, `internal/config/`, `internal/db/`, sessions, user management, `internal/services/gameplay.go`, `scoring.go`) and security hardening (`internal/validation/`, `ratelimit.go`, `csrf.go`, `headers.go`, `logging.go`, secrets) |

## API Endpoints

See the full endpoint table, access rules, request/response shapes, and standard error format in [docs/api.md](docs/api.md). Security controls are tracked in [docs/security.md](docs/security.md).

## Running Tests & Checks

```bash
make test   # go test -v ./...
make vet    # go vet ./...
make build  # go build -o bin/coderush-server ./cmd/server
make fmt    # gofmt -s -w .
```
