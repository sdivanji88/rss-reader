from __future__ import annotations

from dataclasses import dataclass

from .models import SearchResult
from .search import internet_search


@dataclass
class ResearchPlan:
    queries: list[str]
    focus_areas: list[str]
    constraints: dict[str, str]


def plan_research(query: str, filters: dict[str, object]) -> ResearchPlan:
    focus_areas = ["industry context", "recent news", "key entities"]
    if filters:
        focus_areas.append("filters")
    return ResearchPlan(
        queries=[query],
        focus_areas=focus_areas,
        constraints={k: str(v) for k, v in filters.items()},
    )


async def researcher(plan: ResearchPlan, max_results: int) -> list[SearchResult]:
    if not plan.queries:
        return []
    return await internet_search(plan.queries[0], max_results=max_results)


def summarizer(query: str, results: list[SearchResult]) -> str:
    if not results:
        return f"No high-confidence results found for '{query}'."

    top = results[:3]
    bullets = "\n".join(f"- {item.title}: {item.snippet[:180]}" for item in top)
    return (
        f"AI Feed Summary for '{query}'\n\n"
        "Key developments from current sources:\n"
        f"{bullets}\n\n"
        "Use this as a starting point and open the articles for full context."
    )


async def run_ai_feed(query: str, filters: dict[str, object], max_results: int) -> tuple[str, list[SearchResult]]:
    plan = plan_research(query, filters)
    results = await researcher(plan, max_results=max_results)
    summary = summarizer(query, results)
    return summary, results
