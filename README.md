# RSS Reader

Run RSS Reader on your own computer. **Everyone who can reach the API shares one library. There is no login.** Keep the services off shared networks and public tunnels. Read [the security notes](SECURITY.md) before importing feeds.

## Read your first feed

Install Go 1.23+, Node.js 22.12+ with npm, and Make. The core reader needs no Python installation or API keys. Run these commands from the repository root.

```sh
make install-core
make backend
```

Leave the Go API running. In another terminal, run `make frontend`. Open [RSS Reader](http://127.0.0.1:3000), select **Follow Sources → Websites**, enter a trusted website or RSS URL, and select **Add Source**. After articles load, open **Today → Following**. You can also import OPML, organize feeds in folders, star favorites and save articles for later.

## Where data goes

The React app uses Vite on `127.0.0.1:3000` to proxy `/api` to Go on `127.0.0.1:8080`. Go creates and migrates `backend/rss-reader.db` on startup. Subscriptions, reading history, saved articles and AI briefs persist across restarts. All requests use user 1. The API ignores `X-User-ID`.

Stop each service with Ctrl+C. Back up the database with the backend stopped. `make clean` removes frontend dependencies and build output, preserving your library. Run `make install-core` again afterward.

The supported server is `backend/cmd/server`. The old `cmd/api` command, unprefixed routes and `/health` have been retired. Its `rss_reader.db` is separate and is not imported automatically. See [.env.example](.env.example) for optional shell variables. Go does not load that file. Keep the default port unless you also update the Vite proxy.

## Optional search and AI

**Search** and **Today → Discover** send queries to Tavily. **AI Feed** uses Anthropic and Tavily and can fall back to a Tavily digest. Provider charges may apply. RSS subscriptions still work with these features disabled.

See [AI service setup](ai-service/README.md) for Python 3.11+, uv and API keys. Start it in a third terminal with `make ai-service`. The service listens on `127.0.0.1:8000`. To install all three layers at once, use `make install`.

## API endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET/POST | `/api/feeds` | List/create feeds |
| GET/PUT/DELETE | `/api/feeds/:id` | CRUD feed |
| GET | `/api/feeds/:id/articles` | Paginated articles |
| POST | `/api/feeds/:id/refresh` | Fetch new articles |
| GET | `/api/feeds/tree` | Hierarchical view |
| POST | `/api/sources/website` | Add website (auto-discovers RSS) |
| POST | `/api/sources/reddit` | Add subreddit |
| POST | `/api/sources/google-news` | Add Google News topic |
| GET | `/api/my-feed` | Recent articles from all feeds |
| POST | `/api/ai-feed` | Generate AI-summarized feed |
| GET | `/api/search?q=` | Web search |
| GET/POST | `/api/read-later` | List or save articles |
| GET/POST | `/api/recently-read` | Reading history |
| GET/POST | `/api/favorites` | List or add favorites |
| GET/POST | `/api/folders` | List or create folders |
| DELETE | `/api/folders/:id` | Delete folder |
| POST | `/api/sources/opml` | Import subscriptions |
| GET | `/api/ai-feeds` | List saved briefs |
| DELETE | `/api/read-later/:articleId` | Remove saved article |
| DELETE | `/api/favorites/:entityType/:entityId` | Remove favorite |

See [contributor instructions](AGENTS.md) for tests and builds. Licensed under [Apache 2.0](LICENSE).
