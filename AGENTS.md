# Contributor guide

See [README](README.md) for setup and [SECURITY](SECURITY.md) for the local trust model. Keep launchers on 127.0.0.1. Start `make backend` before `make frontend`. The Vite UI (3000) proxies /api to Go (8080). Python (8000) is optional.

## Checks

Run from the repository root after `make install-core` with Go 1.23+, Node 22.12+ and Make.

```sh
(cd backend && go vet ./... && go test ./... && go build ./...)
(cd frontend && npm test && npm run build)
(cd ai-service && uv sync --extra dev && uv run pytest && uv run ruff check .)
```

The last command needs Python 3.11+ and uv. Use mocked providers in tests.

## Conventions

Keep HTTP handlers thin. Put persistence in the store, feed discovery in rss and provider protocols in their clients. Explain non-obvious constraints where they are enforced. Keep React requests in frontend/src/api/client.ts.

The server uses user 1 and ignores X-User-ID. Use a temporary DB_PATH for manual tests. Preserve the user's backend/rss-reader.db.
