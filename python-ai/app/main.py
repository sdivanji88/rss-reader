from __future__ import annotations

from fastapi import FastAPI

from .models import AIFeedRequest, AIFeedResponse, SearchRequest, SearchResult
from .orchestrator import run_ai_feed
from .search import internet_search

app = FastAPI(title="rss-reader-ai", version="0.1.0")


@app.get("/health")
async def health() -> dict[str, str]:
    return {"status": "ok"}


@app.get("/search")
async def search(q: str, max_results: int = 8) -> dict[str, list[SearchResult]]:
    results = await internet_search(q, max_results=max_results)
    return {"results": results}


@app.post("/search")
async def search_post(request: SearchRequest) -> dict[str, list[SearchResult]]:
    results = await internet_search(request.query, max_results=request.max_results)
    return {"results": results}


@app.post("/ai-feed", response_model=AIFeedResponse)
async def ai_feed(request: AIFeedRequest) -> AIFeedResponse:
    summary, results = await run_ai_feed(
        query=request.query,
        filters=request.filters,
        max_results=request.max_results,
    )
    return AIFeedResponse(query=request.query, summary=summary, articles=results)
