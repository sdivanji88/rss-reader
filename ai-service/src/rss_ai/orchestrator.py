"""
RSS AI Orchestrator — coordinates researcher and summarizer subagents.

Follows the deepagents pattern from stock-analysis: a main orchestrator
delegates research to a researcher subagent (with web search tools), then
passes results to a summarizer subagent for synthesis.

The orchestrator is exposed via FastAPI for the Go backend to call.
"""

import logging
import os
from typing import Literal

from deepagents import create_deep_agent
from langchain_anthropic import ChatAnthropic
from tavily import TavilyClient

logger = logging.getLogger(__name__)

tavily_client: TavilyClient | None = None


def _get_tavily() -> TavilyClient:
    global tavily_client
    if tavily_client is None:
        api_key = os.getenv("TAVILY_API_KEY", "")
        if not api_key:
            raise RuntimeError("TAVILY_API_KEY environment variable is required")
        tavily_client = TavilyClient(api_key=api_key)
    return tavily_client


def internet_search(
    query: str,
    max_results: int = 5,
    topic: Literal["general", "news"] = "news",
) -> dict:
    """
    Search the web for articles on a topic.

    Returns structured results from Tavily including title, URL, and content snippet
    for each result.
    """
    try:
        client = _get_tavily()
        result = client.search(
            query,
            max_results=max_results,
            topic=topic,
            include_raw_content=False,
        )
        logger.info(f"internet_search: {len(result.get('results', []))} results for '{query[:80]}'")
        return result
    except Exception as e:
        logger.error(f"Web search failed: {e}")
        return {"error": str(e), "results": []}


RESEARCHER_SUBAGENT = {
    "name": "researcher",
    "description": "Searches the web for articles on a given topic and returns structured results.",
    "system_prompt": """You are a research assistant. Given a topic query, use internet_search
to find relevant recent articles. Make 2-3 searches with different query variations
to get broad coverage.

Return a structured summary of what you found:
- List each article with its title, URL, and a 1-2 sentence summary
- Group by sub-topic if applicable
- Note any conflicting information between sources

Max 400 words. Focus on factual, recent information.""",
    "tools": [internet_search],
}

SUMMARIZER_SUBAGENT = {
    "name": "summarizer",
    "description": "Synthesizes research results into a concise, readable summary.",
    "system_prompt": """You are an expert content summarizer. Given research results
(provided in the task description), create a clear, engaging summary.

**Output format:**

## [Topic Title]

### Key Takeaways
- [3-5 bullet points of the most important findings]

### Summary
[2-3 paragraphs synthesizing the research into a coherent narrative.
Cite sources inline using [Source Title](URL) format.]

### Sources
[Numbered list of all sources with titles and URLs]

Max 500 words. Be informative and balanced. Cite all claims.""",
    "tools": [],
}

ORCHESTRATOR_SYSTEM_PROMPT = """You are an AI feed orchestrator that researches topics and creates summarized feeds.

## Workflow

1. Receive a topic query from the user
2. Delegate to the researcher subagent to gather articles
3. Collect the research results
4. Delegate to the summarizer subagent with the full research results
5. Return the summarized feed to the user

## Delegation

Use task() to delegate:
- task(name="researcher", task="Research: [topic]. Find recent articles about [specific aspects].")
- task(name="summarizer", task="Summarize this research:\\n\\n[paste full researcher output]")

Always pass the FULL researcher output to the summarizer.

Be concise in your coordination. The subagents do the heavy lifting."""


def create_rss_ai_agent():
    """
    Create the RSS AI orchestrator agent.

    Uses Sonnet for the orchestrator (better coordination) and Haiku for
    subagents (faster, cheaper, sufficient for well-scoped tasks).
    """
    anthropic_api_key = os.getenv("ANTHROPIC_API_KEY", "")
    if not anthropic_api_key:
        raise RuntimeError("ANTHROPIC_API_KEY environment variable is required")

    main_model = ChatAnthropic(
        model="claude-sonnet-4-20250514",
        api_key=anthropic_api_key,
        temperature=0.3,
        max_tokens=4096,
    )

    subagent_model = ChatAnthropic(
        model="claude-haiku-4-20250414",
        api_key=anthropic_api_key,
        temperature=0.3,
        max_tokens=2048,
    )

    subagents = [
        {**RESEARCHER_SUBAGENT, "model": subagent_model},
        {**SUMMARIZER_SUBAGENT, "model": subagent_model},
    ]

    agent = create_deep_agent(
        model=main_model,
        system_prompt=ORCHESTRATOR_SYSTEM_PROMPT,
        tools=[internet_search],
        subagents=subagents,
    )

    logger.info("RSS AI orchestrator agent created")
    return agent
