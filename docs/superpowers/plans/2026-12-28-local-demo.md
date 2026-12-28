# Local RSS Demo Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ship a clean checkout that runs a single shared RSS library without credentials.

**Architecture:** Keep the React client on relative /api routes proxied to cmd/server. SQLite persists the library. FastAPI is optional.

**Tech Stack:** Go 1.23+, Node 22.12+, Make, optional Python 3.11+ with uv.

**Spec:** [Approved design](../specs/2026-12-28-local-demo-design.md)

## Global Constraints

Bind to 127.0.0.1 on ports 8080 (API), 3000 (dev UI), 8000 (AI).
Keep backend/rss-reader.db and user 1. No authentication, Docker or hosting work.
Preserve user data, Apache license, Git history and visibility. Use no paid calls.

## Review Focus

- A custom PORT must preserve loopback.
- A forged X-User-ID must still see the same library.
- Vite preview must also stay local.
- An absent AI service should explain setup without blocking RSS.
- Cleanup must preserve a populated database.

---

### Task 1 — One Go API

**Files:** backend/cmd/server/main{,_test}.go, backend/internal/handler/handler_additional_test.go, backend/internal/ai/client.go. Retire backend/cmd/api and backend/internal/http.

**Interfaces:** Read PORT, DB_PATH and AI_SERVICE_URL. Produce serverAddress(port string) string and keep /api unchanged.

- [ ] Add TestServerAddress asserting `serverAddress("9080") == "127.0.0.1:9080"`. Extend TestFeedAndFolderRoutesCRUDAndListing with `createFeedReq.Header.Set("X-User-ID", "42")` and assert `createdFeed.UserID == 1` and the same feed ID in the unheaded list.
- [ ] Run `cd backend && go test ./...` and confirm the missing helper. The identity check should already pass.
- [ ] Use net.JoinHostPort for the listener and log. Default AI to http://127.0.0.1:8000 and restrict browser origins to the documented UI. Correct the AI client comment.
- [ ] Compare retired endpoint tests with active handler tests, transfer any missing supported behavior checks, then remove the alternate command and router.
- [ ] Run `cd backend && go test ./... && go vet ./... && go build ./...` expecting success.
- [ ] Commit scoped backend changes as "Keep one loopback-only RSS API".

### Task 2 — Local launch and data retention

**Files:** Makefile, frontend/vite.config.ts, frontend/src/local-config.test.ts, .env.example, ai-service/.env.example, .gitignore. Remove frontend/src/api.ts and frontend/src/styles.css.

**Interfaces:** Consume Task 1 via /api. Produce make install-core, backend, frontend, ai-service and clean.

- [ ] Add Vitest assertions for `config.server?.host` and `config.preview?.host` equal to `'127.0.0.1'` and proxy target `'http://127.0.0.1:8080'`.
- [ ] Run `cd frontend && npm ci && npm test -- local-config` expecting missing hosts. Check `make -n ai-service clean` for wildcard launch and database deletion without executing either.
- [ ] Set both hosts and proxy. Remove the unreferenced client and stylesheet. Align example variables with actual loading, keeping provider keys in ai-service/.env.example.
- [ ] Implement install-core with go mod download and npm ci. Keep full install with uv sync. Bind Uvicorn explicitly and remove database deletion. Ignore local env variants except examples, SQLite sidecars and generated binaries.
- [ ] Repeat Vitest expecting success. Assert `make -n ai-service | grep -F -- '--host 127.0.0.1 --port 8000'` and `make -n install-core` contains no uv call. Test cleanup on a disposable copy only in Task 4.
- [ ] Commit scoped launch changes as "Run locally without Python and preserve saved feeds".

### Task 3 — Optional services

**Files:** frontend/src/pages/{AIFeedPage,SearchPage,TodayPage}.tsx, frontend/src/pages/OptionalServices.test.tsx, frontend/src/components/ServiceNotice.tsx.

**Interfaces:** Consume existing api.search and api.createAIFeed via React Query. Produce ServiceNotice() with role="alert".

- [ ] Mock rejected searches and generation with renderWithProviders. After opening Explore or submitting either form assert `expect(await screen.findByRole('alert')).toHaveTextContent('make ai-service')`. Assert no alert on initial My Feed.
- [ ] Run `cd frontend && npm test -- OptionalServices` expecting missing guidance.
- [ ] Render the notice for explore.isError, results.isError and generate.isError. Suggest checking keys and service status without exposing raw errors.
- [ ] Run `cd frontend && npm test && npm run build` expecting passing tests and a production bundle.
- [ ] Commit as "Explain optional search and AI setup on failure".

### Task 4 — Public documentation and release checks

**Files:** README.md, SECURITY.md, AGENTS.md, ai-service/README.md. Remove MOCKUP_PARITY_PR_PLAN.md and consolidate useful agent.md guidance into AGENTS.md.

**Interfaces:** Document Tasks 1–3 and verify the commands below on a clean local clone.

- [ ] Check obsolete claims with `git grep -nE 'demo@example|Go 1.21|Node.js 18' -- '*.md'`. Expect matches before editing.
- [ ] Use the approved opening warning. Explain core setup, actual API routes, shared state, trusted URLs and OPML, outbound requests, paid calls, Tavily for search and Anthropic plus Tavily for generation. Document retired command and database location.
- [ ] Confirm stale claims are gone. Check `git check-ignore backend/rss-reader.db-wal .env.local ai-service/.env` matches all three and both example files remain tracked.
- [ ] Commit as "Document the single-user demo and trust boundaries".
- [ ] Run `gitleaks git --redact --log-opts="--all" .` and `gitleaks dir --redact .` on a clean clone before installation. Report any findings privately.
- [ ] In the clone run make install-core, then make backend and make frontend in separate sessions. Check `lsof -nP -iTCP -sTCP:LISTEN` for loopback only. POST a fixture URL served by a temporary loopback RSS server to /api/sources/website via port 3000. Restart Go and verify GET /api/feeds retains the ID.
- [ ] Start make ai-service without keys and verify loopback port 8000 and /openapi.json. Stop services. Run `cd ai-service && uv sync --extra dev && uv run pytest && uv run ruff check .` and record failures.
- [ ] In that stopped clone only, compare `shasum backend/rss-reader.db` before and after make clean. Require identical hashes. Report checks and any limitations.
