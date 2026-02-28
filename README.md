# RSS Reader

A lightweight RSS reader web app with AI-powered feed summarization.

## Architecture

| Layer | Stack | Port |
|-------|-------|------|
| **Frontend** | React + Tailwind CSS + React Router + React Query | 3000 |
| **Backend** | Go (Chi) + SQLite | 8080 |
| **AI Service** | Python (FastAPI) + deepagents + Tavily | 8000 |

## Quick Start

### Prerequisites

- Go 1.21+
- Node.js 18+
- Python 3.11+ with [uv](https://github.com/astral-sh/uv)
- API keys: `ANTHROPIC_API_KEY`, `TAVILY_API_KEY` (for AI features)

### Setup

```bash
# Copy environment config
cp .env.example .env
# Edit .env with your API keys

# Install dependencies
make install
```

### Run (three terminals)

```bash
# Terminal 1: Go backend
make backend

# Terminal 2: Python AI service
make ai-service

# Terminal 3: React frontend
make frontend
```

Open http://localhost:3000.

## Features

- **Today** — My Feed (subscribed articles) + Explore (trending web results)
- **Follow Sources** — Add websites, Reddit subreddits, Google News topics
- **AI Feed** — AI-researched and summarized topic feeds
- **Search** — Raw web search results
- **Read Later** — Bookmark articles
- **Recently Read** — Last 10 opened articles
- **Favorites** — Star feeds and folders
- **Feeds** — Hierarchical folder/feed tree view

## API Endpoints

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
| GET/POST/DELETE | `/api/read-later` | Read later CRUD |
| GET/POST | `/api/recently-read` | Reading history |
| GET/POST/DELETE | `/api/favorites` | Favorites CRUD |

## Notes

- SQLite schema auto-migrates on backend startup.
- A demo user is seeded with ID `1` (`demo@example.com`).
- API uses header `X-User-ID` (defaults to `1` if omitted).
