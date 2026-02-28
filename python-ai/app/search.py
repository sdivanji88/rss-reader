from __future__ import annotations

import os
from typing import Any

import httpx

from .models import SearchResult


async def internet_search(query: str, max_results: int = 8) -> list[SearchResult]:
    """
    Use Tavily when configured; otherwise return deterministic fallback results.
    This keeps local development functional without API keys.
    """
    tavily_api_key = os.getenv("TAVILY_API_KEY")
    if not tavily_api_key:
        return [
            SearchResult(
                title=f"Sample result {i + 1} for {query}",
                url=f"https://example.com/{i + 1}",
                snippet="Configure TAVILY_API_KEY to use live search results.",
                source="mock",
            )
            for i in range(min(max_results, 5))
        ]

    payload: dict[str, Any] = {
        "api_key": tavily_api_key,
        "query": query,
        "max_results": max_results,
        "search_depth": "advanced",
    }
    async with httpx.AsyncClient(timeout=30.0) as client:
        response = await client.post("https://api.tavily.com/search", json=payload)
        response.raise_for_status()
        data = response.json()

    results: list[SearchResult] = []
    for item in data.get("results", []):
        results.append(
            SearchResult(
                title=item.get("title", "Untitled"),
                url=item.get("url", ""),
                snippet=item.get("content", ""),
                source="tavily",
            )
        )
    return results
