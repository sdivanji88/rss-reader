## Architecture Philosophy

This codebase follows principles from John Ousterhout's *A Philosophy of Software Design*. The central goal is **complexity reduction**.

### 1. Prioritize Complexity Management

**Primary directive:** Reduce cognitive load for future developers.

- **Cognitive Load:** Minimize what a developer needs to know to complete a task
- **Change Amplification:** Reduce how many places must be modified for a single change

**When coding:**
- If a change requires modifications in multiple unrelated files, there is likely an **information leak**
- Consolidate related knowledge into a single module

### 2. Strategic Programming Over Tactical Programming

Do not prioritize speed of delivery over code quality.

- Allocate ~10-20% of effort to improving design
- Do not just "make it work"; make it **clean**
- Avoid being a "tactical tornado" who moves fast but leaves complexity behind

### 3. Build Deep Modules

Design modules that are **deep** rather than **shallow**.

- **Deep Modules:** Powerful functionality through a simple, narrow interface
  - Example: A file I/O module that hides complexity of buffering, error handling, and OS differences
- **Shallow Modules:** Complex interfaces for minimal internal logic (anti-pattern)

**Rule:** If a module's interface is nearly as complex as its implementation, it isn't providing enough abstraction.

### 4. Information Hiding vs. Information Leakage

The most important technique for achieving deep modules is **information hiding**.

- **Information Hiding:** Design modules so internal details are invisible to users
- **Information Leakage:** When a design decision is reflected in multiple modules (anti-pattern)

**When coding:**
- If changing one class requires changing another, identify and fix the leak
- Hide data structures, algorithms, and implementation details behind clean interfaces
- Do not expose internal complexity to callers

### 5. Define Errors Out of Existence

Exception handling is a major source of complexity.

**Prefer:** Define method behavior to eliminate the error condition
**Avoid:** Throwing exceptions for every edge case

**Example:**
- ❌ Bad: `delete_range()` throws an error if the range doesn't exist
- ✅ Good: Define `delete_range()` as "ensure this range does not exist" (if already gone, success)

### 6. Pull Complexity Downwards

When faced with where to handle complexity: push it into the module, not to callers.

**Rule:** Better for one module to be slightly more complex internally than for ten callers to handle that complexity.

**When coding:**
- Do not export complexity to callers
- Handle edge cases, defaults, and configuration internally when possible
- Make the common case trivially easy; hide the complex cases

### 7. Naming and Comments

#### Naming
- Names should be **intuitive** and **precise**
- If a name needs a comment to explain it, the name is poor
- Use consistent terminology across the codebase

#### Comments: Focus on the "Unknowns"

Comments document what is **not obvious** from the code.

**Do not:**
- Repeat the code (`i += 1  # Increment i` is useless)
- Describe mechanics obvious from reading the code

**Do:**
- Explain **intent** (the "why")
- Describe **results** and **side effects**
- Document **design decisions** and trade-offs
- Note **preconditions** and **constraints** (e.g., "input must be sorted", "not thread-safe")

#### Interface Comments

Write from the perspective of the **user** of the module.

- Describe high-level behavior, arguments, and return values
- Mention side effects and preconditions
- If a user must read implementation code to understand usage, the interface comment has failed

#### Document the "Why"

Code shows **what** the system does; comments should explain **why** it was built that way.

- Explain rationale behind non-obvious design choices
- Document trade-offs and algorithmic choices
- If using a workaround for a third-party bug, explain why so it isn't "cleaned up" later

#### Comment-First Development

Write comments **before** code as a design tool.

**Workflow:**
1. Write the interface comment for a method before implementing it
2. If the comment is difficult to write or feels wordy, the design is likely **shallow** or poorly structured
3. Use this as feedback to simplify the design before committing to implementation

#### Cross-Module Documentation

For design decisions affecting multiple files:
- Create central "design notes" documentation
- Document in the primary entry point
- Do not scatter fragments of the same explanation across multiple files

### 8. Comparison: Good vs. Bad Comments

| Feature | Bad Comment (Redundant) | Good Comment (Informative) |
|---------|-------------------------|---------------------------|
| **Focus** | Explains what the code does | Explains intent or constraints |
| **Clarity** | Uses same words as function name | Adds information not in signature |
| **Depth** | Shallow; describes the "how" | Deep; describes the "why" or "what if" |

## Core Data Models

The system uses **hybrid data models** that combine structured metadata with natural language content. This design provides type safety for programmatic operations while preserving the flexibility of LLM-based communication.

### Primary Models (defined in `models.py`)

#### `AgentTask`
Represents work to be done by an agent. Contains:
- `task_id`: Unique identifier
- `agent_type`: Which agent should handle this (enum-based for safety)
- `description`: Natural language task description
- `context`: Structured context from previous steps
- `max_results`: Constraint on result size

**Design rationale:** Simple interface hides task routing complexity. Agents receive clear instructions without needing to understand the full workflow.

#### `AgentResult`
Result returned after task execution. Contains:
- `status`: TaskStatus enum (PENDING, IN_PROGRESS, COMPLETED, FAILED)
- `content`: Natural language markdown result
- `sources`: List of Source objects (articles, web results)
- `metadata`: Extensible dict for agent-specific data
- `error`: Optional error message

**Design rationale:** Hybrid format allows orchestrator to route based on status while preserving rich natural language output for downstream consumption.

#### `Source`
Represents a citation (article, web page, feed item):
- `title`, `url`, `authors`, `publication_date`
- `source_type`: "article", "web", "rss", "reddit", etc.
- `relevance_score`: Optional 0.0-1.0 relevance metric
- `summary`: Optional excerpt or snippet
- `to_citation(style)`: Generates formatted citations

**Design rationale:** Hides complexity of different source types behind unified interface. Citation formatting logic pulled into the model rather than scattered across callers.

#### `Feed`
Represents a subscribed feed (RSS, Reddit, Google News):
- `url`, `title`, `source_type` (website | reddit | google_news)
- `folder_id`: Optional parent folder
- `user_id`: Owner

**Design rationale:** Single model for all feed types; source_type determines parsing and display behavior.

#### `Article`
Represents a feed item or discovered article:
- `feed_id`, `url`, `title`, `content`, `published_at`
- Used for My Feed aggregation, Read Later, Recently Read

### Enums for Type Safety

- **`AgentType`**: ORCHESTRATOR, RESEARCHER, SUMMARIZER
  - Prevents routing errors from typos
- **`TaskStatus`**: PENDING, IN_PROGRESS, COMPLETED, FAILED
  - Deliberately omits "CANCELLED" - we define cancellation out of existence

## Agent Workflow (AI Feed)

The system uses the **deepagents** framework for the **AI Feed** feature: user searches topics, filters by companies/technology/any topic, and receives an AI-synthesized summary.

### Main Orchestrator

The main agent receives user queries and coordinates the AI Feed workflow:
- Validates query is suitable for research/summarization
- Extracts topic, filters (companies, technology, etc.)
- Uses built-in `write_todos` to plan workflow steps
- Delegates to Researcher, then Summarizer via `task()` tool

### Workflow Steps

**1. Query Validation**
- Verify query is a research/summary request (topic, filters)
- Extract topic and optional filters (e.g., "AI news", "filter by: OpenAI, Anthropic")
- If invalid, politely explain and request a topic-based query

**2. Research** (via task() delegation)
- **Researcher Subagent**:
  - Tools: `internet_search`
  - Gathers articles from web search (Tavily/Serper)
  - Returns structured results with titles, URLs, snippets
  - Tracks sources for citation in final output

**3. Synthesis**
- **Summarizer Subagent**:
  - Tools: None (works with Researcher output)
  - Synthesizes gathered articles into coherent summary
  - Highlights key themes, trends, notable findings
  - Cites sources inline

**4. Delivery**
- Final summary presented to user with source citations

### Deepagents Features in Action

- **Context Isolation**: Each subagent operates independently; main agent only sees final results
- **Planning**: Main agent uses `write_todos` to track workflow steps
- **Clean Delegation**: Simple `task(name="researcher", task="description")` and `task(name="summarizer", task="description")` calls

**Design principle**: Orchestrator coordinates via delegation; Researcher gathers, Summarizer synthesizes. Reference: [stock-analysis research_orchestrator.py](~/github.com/sdivanji88/stock-analysis) for structure—adapt tools and prompts for RSS/feed use case.

### Rate Limit Management

Use strategic model selection to stay within Anthropic API rate limits:

1. **Main Orchestrator**: Sonnet (better reasoning for coordination)
2. **Subagents**: Haiku (faster, higher rate limits, cheaper)
3. **Token Budget**: Orchestrator 8192 max_tokens; subagents 2048 max_tokens

## System Evaluation

The project includes an **LLM-as-judge evaluation framework** in `examples/evaluate_system.py` to assess AI Feed quality.

### Running Evaluations

```bash
uv run python examples/evaluate_system.py

# Results: evaluation_report.md, evaluation_data.json, EVALUATION_SUMMARY.md, EVALUATION_QUICKSTART.md
```

### Evaluation Metrics

**Quantitative Metrics:**
- **Execution time** - End-to-end AI Feed response time
- **Source count** - Number of articles/sources retrieved
- **Deduplication rate** - How effectively duplicate sources are consolidated

**Qualitative Metrics (LLM-as-Judge):**
- **Summary quality** (1-5 scale):
  - Accuracy: Correctness of information
  - Completeness: Coverage of key points from sources
  - Coherence: Logical flow and organization
  - Relevance: Alignment with user query/topic
  - Source usage: Citation quality and integration

**Quality Thresholds:**
- Summary quality: ≥4.0 average, no dimension <3.5

### Why Evaluation-First?

- Objective quality assessment prevents "ship it and see" mentality
- Automated evaluation enables confident refactoring
- Metrics guide architectural decisions with data

**Design note:** Evaluation is a first-class concern. Include evaluation tooling from the start to enforce quality gates throughout development.

## Code Quality Standards

- **Line length:** 100 characters (configured in Ruff)
- **Type hints:** Required (enforced by mypy strict mode)
- **Testing:** All new modules require corresponding tests
- **Async:** Use `async`/`await` for I/O operations with the Anthropic API

## Design Principles Summary

> **Core Directive:** "Minimize the amount of information a developer must have in their head at any given time to understand the system."

When writing code in this repository:
1. Hide complexity, don't export it
2. Build deep modules with simple interfaces
3. Eliminate errors through design, not exception handling
4. Write comments that explain "why", not "what"
5. Use comment-first development for better module design
6. Consolidate knowledge; avoid information leakage
7. Strategic programming: invest in design quality

---

## RSS Reader Build Instructions

This section documents how to build a lightweight RSS reader web app. The Agent Workflow and Core Data Models above define the AI Feed multi-agent system.

### Project Overview and Tech Stack

- **Backend:** Go (Chi or Echo) for REST APIs
- **AI Layer:** Python with LangChain deepagents for agentic features (AI Feed, summarization)
- **Frontend:** React with Material UI or Tailwind CSS
- **Data:** SQLite initially; design for easy migration to PostgreSQL
- **Web Search:** Tavily (primary) or Serper (2,500 free queries/month), DuckDuckGo via Apify

### Feature Specifications

#### 1. Today

- **My Feed tab:** Recent articles from subscribed feeds (RSS aggregation)
- **Explore tab:** Trending articles from the internet (web search)
- **Web search:** Use Tavily/Serper for Explore; integrate via Go calling Python service or direct HTTP to search API

#### 2. Follow Sources

- **Websites tab:** Add by topic, website URL, or RSS link; discover RSS from URL via `link rel="alternate" type="application/rss+xml"`
- **Reddit tab:** Add subreddits by name (e.g., `r/dataisbeautiful`, `r/LocalLLaMA`); RSS: `https://www.reddit.com/r/{subreddit}.rss` or `https://www.reddit.com/r/{subreddit}/hot/.rss`
- **Google News tab:** Add topics by name; RSS: `https://news.google.com/rss/search?q={topic}&hl=en-US&gl=US&ceid=US:en` or topic sections (WORLD, TECHNOLOGY, etc.)

#### 3. Create AI Feed

- User searches topics; filters by companies, technology, or any topic
- **Orchestrator + Researcher + Summarizer** (see Agent Workflow above):
  - **Orchestrator:** Validates query, plans, delegates to researcher then summarizer
  - **Researcher subagent:** Uses `internet_search` (Tavily/Serper) to gather articles
  - **Summarizer subagent:** Synthesizes results into a coherent summary with citations
- Use deepagents `create_deep_agent` with `task()` for delegation

#### 4. Search

- Same as AI Feed but **no AI summary**; return raw web search results
- Reuse web search tool; Go or Python endpoint returns structured results

#### 5. Read Later

- Bookmark articles; store in SQLite (user_id, article_url, title, added_at)
- Simple CRUD API

#### 6. Recently Read

- Track last 10 articles opened by user; FIFO eviction
- Store: user_id, article_url, title, read_at; limit 10 per user

#### 7. Favorites

- Favorite topics/folders; display favorited topics
- Store: user_id, favorited_entity (topic_id or folder_id), entity_type

#### 8. Feeds (Hierarchical View)

- **Structure:** All Feeds → Folder → Topic
- **Hover actions** at folder and topic level: Add to favorites, Create AI feed, Move to, Delete
- Tree or nested list UI component

### Architecture

```mermaid
flowchart TB
    subgraph Frontend [Frontend]
        React[React App]
    end

    subgraph Backend [Backend]
        GoAPI[Go REST API]
        PythonAI[Python AI Service]
    end

    subgraph Data [Data]
        SQLite[(SQLite)]
    end

    React -->|HTTP| GoAPI
    GoAPI -->|CRUD| SQLite
    GoAPI -->|AI requests| PythonAI
    PythonAI -->|web_search| Tavily[Tavily/Serper]
```

**AI Feed flow:**

```mermaid
flowchart LR
    User[User Query] --> Orch[Orchestrator]
    Orch -->|task| Researcher[Researcher]
    Researcher -->|internet_search| WebSearch[Web Search]
    Researcher -->|results| Orch
    Orch -->|task| Summarizer[Summarizer]
    Summarizer -->|summary| Orch
    Orch --> Response[Response to User]
```

### Deepagents Setup (AI Feed)

- `create_deep_agent` with `tools=[internet_search]`, `subagents=[researcher, summarizer]`
- Orchestrator system prompt: validate query, delegate to researcher, then summarizer
- Researcher: `internet_search` with topic/company filters; returns articles with citations
- Summarizer: no tools; synthesizes researcher output into coherent summary
- Use `write_todos` for planning; `task()` for delegation
- LangGraph deployment: `langgraph.json` with graph entry point
- Environment: `ANTHROPIC_API_KEY`, `TAVILY_API_KEY` (or `SERPER_API_KEY`)

### Data Models (SQLite)

| Table | Key Columns |
|-------|-------------|
| `users` | id, email, created_at |
| `feeds` | id, url, title, source_type (website\|reddit\|google_news), folder_id, user_id |
| `folders` | id, name, parent_id, user_id |
| `articles` | id, feed_id, url, title, content, published_at |
| `read_later` | user_id, article_id, added_at |
| `recently_read` | user_id, article_id, read_at (limit 10 per user) |
| `favorites` | user_id, entity_type, entity_id |
| `ai_feeds` | id, user_id, query, filters, created_at (optional) |

Design for easy Postgres migration: avoid SQLite-specific features; use parameterized queries.

### API Design (Go)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET, POST | `/feeds` | List, create feeds |
| GET, PUT, DELETE | `/feeds/:id` | Get, update, delete feed |
| GET | `/feeds/:id/articles` | Paginated articles |
| POST | `/sources/website`, `/sources/reddit`, `/sources/google-news` | Add sources |
| POST | `/ai-feed` | Call Python AI service |
| GET | `/search` | Raw web search (no AI) |
| GET, POST, DELETE | `/read-later` | Read later CRUD |
| GET, POST | `/recently-read` | List, record read |
| GET, POST, DELETE | `/favorites` | Favorites CRUD |
| GET | `/feeds/tree` | Hierarchical view |

### Frontend Structure

- **UI Framework:** Material UI or Tailwind (choose one)
- **Routing:** React Router
- **State:** React Query for server state; Context or Zustand for UI state
- **Pages:** Today (My Feed, Explore), Follow Sources (Websites, Reddit, Google News), AI Feed, Search, Read Later, Recently Read, Favorites, Feeds (tree view)
- **Figma:** [RSS feeder mockup](https://www.figma.com/make/Ob0sGjbSo3NY4dKEpENQ5c/RSS-feeder-mockup?fullscreen=1&t=pK4o6mMar4ZzwvkP-1&preview-route=%2Ffeeds) — UI reference (Figma Make; open in browser; `preview-route=/feeds` indicates Feeds view)

### Development Setup

```bash
# Go
go mod init rss-reader
# Use Chi or Echo for routing

# Python (uv)
uv init
uv add deepagents tavily-python langchain-anthropic

# React
npm create vite@latest frontend -- --template react
cd frontend && npm install
```

**Run:**
- Go API: port 8080
- Python LangGraph: port 2024 (`langgraph dev`)
- React dev server: port 3000

### Web Search Alternatives

| Provider | Free Tier | Notes |
|----------|-----------|-------|
| Tavily | Dev: 100 req/min | Primary; AI-optimized |
| Serper | 2,500 queries/month | Google results, no credit card |
| DuckDuckGo (Apify) | Pay-per-use | Privacy-focused, JSON output |
