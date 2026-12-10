# Contributing to CodeRush

Follow these workflow rules so all three teammates can work in parallel without merge conflicts or regressions.

## Branching & Pull Requests

- **Branch naming:** `feature/<name>-<topic>` (for example, `feature/hussein-judge0-client`, `feature/athar-rbac-middleware`, `feature/nella-csrf`).
- **No direct pushes to `main`.** Open a Pull Request into `main` for every change.
- **Reviews:** Every PR requires at least **1 approving review** from a teammate before merging.
- **Schema & API contract changes:** Changes to `migrations/`, `internal/models/`, or `docs/api.md` must be proposed via PR and approved by the affected owner:
  - Schema / migrations / repositories: **Hussein**
  - API contract / DTOs / auth & RBAC middleware: **Athar**
  - Core server / config / sessions / security hardening: **Nella**

## Commit Message Convention

Use conventional prefixes:
- `feat:` new functionality
- `fix:` bug fix
- `docs:` documentation-only changes
- `chore:` scaffolding, tooling, formatting, or maintenance

Example: `feat: implement Judge0 batch submission client`

## Pre-PR Checklist

Before opening or updating a PR:
1. Run `make fmt` (or `gofmt -s -w .`) so `gofmt -l .` prints nothing.
2. Run `make vet` (`go vet ./...`).
3. Run `make test` (`go test -v ./...`) and `make build` (`go build ./...`).
4. Verify **no `.env` file, API tokens, database passwords, or real secrets** are staged or committed.
5. Update `docs/api.md` or `docs/security.md` if your PR changes routes or security controls.
