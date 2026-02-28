from __future__ import annotations

from typing import Any

from pydantic import BaseModel, Field


class SearchResult(BaseModel):
    title: str
    url: str
    snippet: str = ""
    source: str = "unknown"


class SearchRequest(BaseModel):
    query: str = Field(min_length=2)
    max_results: int = Field(default=8, ge=1, le=20)


class AIFeedRequest(BaseModel):
    query: str = Field(min_length=2)
    filters: dict[str, Any] = Field(default_factory=dict)
    max_results: int = Field(default=8, ge=1, le=20)


class AIFeedResponse(BaseModel):
    query: str
    summary: str
    articles: list[SearchResult]
