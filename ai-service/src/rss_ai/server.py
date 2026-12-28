"""
FastAPI server exposing the AI feed and search endpoints.

The Go backend calls these endpoints to provide AI-powered features.
Runs on port 8000 by default.
"""

import logging
import os
from contextlib import asynccontextmanager
from typing import Any

from dotenv import load_dotenv
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
from tavily import TavilyClient

load_dotenv()

logger = logging.getLogger(__name__)
logging.basicConfig(level=logging.INFO)

# Lazy-loaded AI agent (heavy initialization)
_agent = None
_tavily: TavilyClient | None = None


def _get_agent():
    global _agent
    if _agent is None:
        from rss_ai.orchestrator import create_rss_ai_agent
        _agent = create_rss_ai_agent()
    return _agent


def _get_tavily() -> TavilyClient:
    global _tavily
    if _tavily is None:
        api_key = os.getenv("TAVILY_API_KEY", "")
        if not api_key:
            raise RuntimeError("TAVILY_API_KEY not set")
        _tavily = TavilyClient(api_key=api_key)
    return _tavily


@asynccontextmanager
async def lifespan(app: FastAPI):
    logger.info("RSS AI service starting")
    yield
    logger.info("RSS AI service shutting down")


app = FastAPI(
    title="RSS AI Service",
    description="AI-powered feed summarization and web search",
    lifespan=lifespan,
)


class AIFeedRequest(BaseModel):
    query: str


class SearchRequest(BaseModel):
    query: str
    max_results: int = 10


class SearchResult(BaseModel):
    title: str
    url: str
    content: str
    score: float = 0.0


class AIFeedResponse(BaseModel):
    summary: str
    sources: list[SearchResult]
    query: str


@app.post("/ai/feed", response_model=AIFeedResponse)
async def create_ai_feed(req: AIFeedRequest) -> dict[str, Any]:
    """
    Generate an AI-summarized feed for a topic.

    Orchestrates researcher → summarizer pipeline via deepagents.
    Falls back to direct Tavily search + simple formatting if the
    agent framework is unavailable.
    """
    try:
        agent = _get_agent()
        result = await agent.ainvoke({"messages": [{"role": "user", "content": req.query}]})

        last_message = result["messages"][-1].content if result.get("messages") else ""

        # Extract sources from Tavily calls made during the agent run
        sources = _extract_sources_from_tavily(req.query)

        return {
            "summary": last_message,
            "sources": sources,
            "query": req.query,
        }
    except Exception as e:
        logger.warning(f"Agent-based AI feed failed, falling back to direct search: {e}")
        return await _fallback_ai_feed(req.query)


async def _fallback_ai_feed(query: str) -> dict[str, Any]:
    """Direct Tavily search when the agent framework is unavailable."""
    try:
        client = _get_tavily()
        result = client.search(query, max_results=8, topic="news")
        articles = result.get("results", [])

        sources = [
            {
                "title": a.get("title", ""),
                "url": a.get("url", ""),
                "content": a.get("content", ""),
                "score": a.get("score", 0.0),
            }
            for a in articles
        ]

        summary_parts = [f"## {query}\n"]
        summary_parts.append("### Key Articles\n")
        for i, a in enumerate(articles[:5], 1):
            title = a.get("title", "Untitled")
            url = a.get("url", "")
            content = a.get("content", "")[:200]
            summary_parts.append(f"{i}. [{title}]({url})\n   {content}\n")

        return {
            "summary": "\n".join(summary_parts),
            "sources": sources,
            "query": query,
        }
    except Exception as e:
        raise HTTPException(status_code=502, detail=f"Search failed: {e}") from e


def _extract_sources_from_tavily(query: str) -> list[dict[str, Any]]:
    """Perform a supplementary search to provide source data alongside the agent summary."""
    try:
        client = _get_tavily()
        result = client.search(query, max_results=5, topic="news")
        return [
            {
                "title": a.get("title", ""),
                "url": a.get("url", ""),
                "content": a.get("content", ""),
                "score": a.get("score", 0.0),
            }
            for a in result.get("results", [])
        ]
    except Exception:
        return []


@app.post("/search", response_model=list[SearchResult])
async def search(req: SearchRequest) -> list[dict[str, Any]]:
    """Raw web search without AI summarization."""
    try:
        client = _get_tavily()
        result = client.search(
            req.query,
            max_results=req.max_results,
            topic="general",
        )
        return [
            {
                "title": a.get("title", ""),
                "url": a.get("url", ""),
                "content": a.get("content", ""),
                "score": a.get("score", 0.0),
            }
            for a in result.get("results", [])
        ]
    except Exception as e:
        raise HTTPException(status_code=502, detail=f"Search failed: {e}") from e


@app.get("/health")
async def health():
    return {"status": "ok"}
