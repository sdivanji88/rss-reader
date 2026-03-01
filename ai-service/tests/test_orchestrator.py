from __future__ import annotations

import pytest

from rss_ai import orchestrator


def _reset_tavily_singleton() -> None:
    orchestrator.tavily_client = None


def test_get_tavily_requires_api_key(monkeypatch) -> None:
    _reset_tavily_singleton()
    monkeypatch.delenv("TAVILY_API_KEY", raising=False)

    with pytest.raises(RuntimeError, match="TAVILY_API_KEY"):
        orchestrator._get_tavily()


def test_get_tavily_caches_client(monkeypatch) -> None:
    _reset_tavily_singleton()
    created: list[str] = []

    class FakeTavilyClient:
        def __init__(self, api_key: str) -> None:
            created.append(api_key)

    monkeypatch.setenv("TAVILY_API_KEY", "tavily-test")
    monkeypatch.setattr(orchestrator, "TavilyClient", FakeTavilyClient)

    first = orchestrator._get_tavily()
    second = orchestrator._get_tavily()

    assert first is second
    assert created == ["tavily-test"]


def test_internet_search_returns_results_and_expected_query_options(monkeypatch) -> None:
    _reset_tavily_singleton()
    calls: list[dict[str, object]] = []

    class FakeTavily:
        def search(
            self,
            query: str,
            max_results: int,
            topic: str,
            include_raw_content: bool,
        ) -> dict[str, object]:
            calls.append(
                {
                    "query": query,
                    "max_results": max_results,
                    "topic": topic,
                    "include_raw_content": include_raw_content,
                }
            )
            return {"results": [{"title": "T"}]}

    monkeypatch.setattr(orchestrator, "_get_tavily", lambda: FakeTavily())
    result = orchestrator.internet_search("ai tools", max_results=7, topic="general")

    assert result == {"results": [{"title": "T"}]}
    assert calls == [
        {
            "query": "ai tools",
            "max_results": 7,
            "topic": "general",
            "include_raw_content": False,
        }
    ]


def test_internet_search_returns_error_payload_on_failure(monkeypatch) -> None:
    _reset_tavily_singleton()

    class FailingTavily:
        def search(
            self,
            query: str,
            max_results: int,
            topic: str,
            include_raw_content: bool,
        ) -> dict[str, object]:
            raise RuntimeError("tavily failed")

    monkeypatch.setattr(orchestrator, "_get_tavily", lambda: FailingTavily())

    result = orchestrator.internet_search("broken")

    assert result["results"] == []
    assert "tavily failed" in result["error"]


def test_create_rss_ai_agent_requires_anthropic_key(monkeypatch) -> None:
    monkeypatch.delenv("ANTHROPIC_API_KEY", raising=False)

    with pytest.raises(RuntimeError, match="ANTHROPIC_API_KEY"):
        orchestrator.create_rss_ai_agent()


def test_create_rss_ai_agent_wires_models_tools_and_subagents(monkeypatch) -> None:
    created_models: list[dict[str, object]] = []

    class FakeModel:
        def __init__(self, **kwargs) -> None:
            created_models.append(kwargs)
            self.kwargs = kwargs

    captured_deep_agent_args: dict[str, object] = {}

    def fake_create_deep_agent(**kwargs):
        captured_deep_agent_args.update(kwargs)
        return {"agent": "ok"}

    monkeypatch.setenv("ANTHROPIC_API_KEY", "anthropic-test")
    monkeypatch.setattr(orchestrator, "ChatAnthropic", FakeModel)
    monkeypatch.setattr(orchestrator, "create_deep_agent", fake_create_deep_agent)

    agent = orchestrator.create_rss_ai_agent()

    assert agent == {"agent": "ok"}
    assert len(created_models) == 2
    assert created_models[0]["model"] == "claude-sonnet-4-20250514"
    assert created_models[1]["model"] == "claude-haiku-4-20250414"

    assert captured_deep_agent_args["tools"] == [orchestrator.internet_search]
    assert captured_deep_agent_args["system_prompt"] == orchestrator.ORCHESTRATOR_SYSTEM_PROMPT
    assert len(captured_deep_agent_args["subagents"]) == 2
    assert captured_deep_agent_args["subagents"][0]["name"] == "researcher"
    assert captured_deep_agent_args["subagents"][1]["name"] == "summarizer"
    assert captured_deep_agent_args["subagents"][0]["tools"] == [orchestrator.internet_search]
    assert captured_deep_agent_args["subagents"][1]["tools"] == []
