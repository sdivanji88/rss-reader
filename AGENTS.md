## Cursor Cloud specific instructions

### Overview

RSS Reader: a three-tier web app (React frontend, Go backend, Python AI service). See `README.md` for architecture and API docs.

### Services

| Service | Dir | Port | Run command |
|---------|-----|------|-------------|
| Go Backend | `backend/` | 8080 | `make backend` |
| React Frontend | `frontend/` | 3000 | `make frontend` |
| AI Service (optional) | `ai-service/` | 8000 | `make ai-service` |

Start backend before frontend (frontend proxies `/api` to `localhost:8080`). AI service is optional; only needed for AI Feed and Search features (requires `ANTHROPIC_API_KEY` and `TAVILY_API_KEY`).

### Dependencies

- **Go 1.23+** required (installed at `/usr/local/go`). Ensure `PATH` includes `/usr/local/go/bin`.
- **Node.js 18+** (nvm-managed; already available).
- **Python 3.11+** with **uv** (`~/.local/bin/uv`). Ensure `PATH` includes `$HOME/.local/bin`.
- `make install` runs all three dependency installs. Use `--extra dev` with `uv sync` for Python lint/test tools.

### Lint / Test / Build

- **Go**: `go vet ./...` (lint), `go test ./...` (tests), `go build ./cmd/server` (build)
- **Frontend**: `npx vite build` (build). `tsc --noEmit` has pre-existing type errors (missing Vite client types) — does not affect Vite builds.
- **Python**: `uv run ruff check .` (lint, 2 pre-existing B904 warnings), `uv run pytest` (tests)

### Gotchas

- The SQLite database (`rss_reader.db`) auto-creates and auto-migrates on backend startup. Delete it to reset state.
- A demo user (ID `1`, `demo@example.com`) is seeded automatically. API uses `X-User-ID` header (defaults to `1`).
- `frontend/src/main.tsx` had pre-existing bugs using `ReactDOM.createRoot` / `React.StrictMode` without proper imports (should be `createRoot` / `StrictMode`), and `App.tsx` had duplicate `BrowserRouter`/`QueryClientProvider` wrappers. These were fixed during initial setup.
