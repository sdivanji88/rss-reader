# Public repository, local RSS demo

A new contributor should be able to read RSS feeds on one trusted computer without Python, API keys, or an account. Publishing the source does not involve hosting a running instance.

## Approaches

A minimal pass would fix listener addresses and documentation quickly but leave two incompatible APIs and two sets of defaults. The owner chose the polished demo. It adds cleanup and fresh-clone verification at the cost of retiring an undocumented server command.

## Supported experience

The README opens with the following guidance.

> Run RSS Reader on your own computer. Everyone who can reach the API shares one library. There is no login. Keep the services off shared networks and public tunnels.

Recommend Go 1.23+, Node 22.12+ and Make. Provide a core install target that skips Python. Start the Go backend and then Vite in separate terminals. Open http://127.0.0.1:3000 and follow a feed. Explain where SQLite stores the library. Keep ordinary build cleanup from deleting it.

Document Python 3.11+, uv and optional keys separately. Explain which providers receive requests for Explore, Search and AI Feed. Show a useful setup message when those features are unavailable. Feed retrieval still contacts external sites.

## Implementation boundaries

- Bind Go, Vite dev and preview, and the documented Uvicorn launcher to 127.0.0.1. Align proxy targets, allowed origins, AI URL defaults and examples with that address. Keep ports 8080, 3000 and 8000 for the API, dev UI and AI service.
- Keep cmd/server, the /api routes, the active React client and backend/rss-reader.db. Retire cmd/api and its separate internal/http implementation, including its header-based identity and /health route. Preserve relevant test coverage in the supported stack. Leave existing databases untouched.
- Explain in README and SECURITY.md that the API uses user 1, ignores X-User-ID and provides no access control. Local processes can change data or trigger paid calls. Use trusted feed and OPML sources. Exclude authentication, multi-user support, Docker and production deployment.
- Remove unused frontend files and obsolete planning notes. Retain accurate contributor instructions and the Apache license. Ignore local secrets, database artifacts and build outputs while keeping example configs tracked.

## Release checks

Check tracked files and locally available Git history for sensitive material. Report findings privately without exposing values. Do not rewrite history or change repository visibility as part of preparation.

Add regression checks for local listeners and fixed identity. Run service tests, lint and builds, reporting any failures. Verify the README from a clean checkout with an isolated database and no keys. Confirm actual listening addresses, a proxied feed import and persisted library state after restart. Check optional startup separately without paid calls. Test tooling and fixture choice are left to implementation.
