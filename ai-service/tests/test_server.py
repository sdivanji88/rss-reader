from __future__ import annotations

from fastapi.testclient import TestClient

from rss_ai import server


def _reset_singletons() -> None:
    server._agent = None
    server._tavily = None


def test_health_returns_ok() -> None:
    _reset_singletons()
    client = TestClient(server.app)

    response = client.get("/health")

    assert response.status_code == 200
    assert response.json() == {"status": "ok"}


def test_search_validation_rejects_missing_query() -> None:
    _reset_singletons()
    client = TestClient(server.app)

    response = client.post("/search", json={})

    assert response.status_code == 422


def test_ai_feed_validation_rejects_missing_query() -> None:
    _reset_singletons()
    client = TestClient(server.app)

    response = client.post("/ai/feed", json={})

    assert response.status_code == 422


def test_search_returns_mapped_results_and_uses_tavily_arguments() -> None:
    _reset_singletons()
    calls: list[dict[str, object]] = []

    class FakeTavily:
        def search(self, query: str, max_results: int, topic: str) -> dict[str, object]:
            calls.append(
                {
                    "query": query,
                    "max_results": max_results,
                    "topic": topic,
                }
            )
            return {
                "results": [
                    {
                        "title": "A",
                        "url": "https://example.com/a",
                        "content": "article",
                        "score": 0.9,
                    },
                    {
                        "title": "B",
                        "url": "https://example.com/b",
                        "content": "other",
                    },
                ]
            }

    server._tavily = FakeTavily()
    client = TestClient(server.app)

    response = client.post("/search", json={"query": "go news", "max_results": 3})

    assert response.status_code == 200
    assert response.json() == [
        {
            "title": "A",
            "url": "https://example.com/a",
            "content": "article",
            "score": 0.9,
        },
        {
            "title": "B",
            "url": "https://example.com/b",
            "content": "other",
            "score": 0.0,
        },
    ]
    assert calls == [{"query": "go news", "max_results": 3, "topic": "general"}]


def test_search_returns_502_when_tavily_fails() -> None:
    _reset_singletons()

    class FailingTavily:
        def search(self, query: str, max_results: int, topic: str) -> dict[str, object]:
            raise RuntimeError("network down")

    server._tavily = FailingTavily()
    client = TestClient(server.app)

    response = client.post("/search", json={"query": "ai", "max_results": 2})

    assert response.status_code == 502
    assert response.json() == {"detail": "Search failed: network down"}


def test_ai_feed_uses_agent_summary_and_extracted_sources(monkeypatch) -> None:
    _reset_singletons()

    class FakeMessage:
        def __init__(self, content: str):
            self.content = content

    class FakeAgent:
        async def ainvoke(self, payload: dict[str, object]) -> dict[str, object]:
            assert payload == {"messages": [{"role": "user", "content": "latest ml"}]}
            return {"messages": [FakeMessage("summary from agent")]}

    def fake_extract(query: str) -> list[dict[str, object]]:
        assert query == "latest ml"
        return [{"title": "Source", "url": "https://example.com", "content": "snippet", "score": 0.5}]

    monkeypatch.setattr(server, "_get_agent", lambda: FakeAgent())
    monkeypatch.setattr(server, "_extract_sources_from_tavily", fake_extract)

    client = TestClient(server.app)
    response = client.post("/ai/feed", json={"query": "latest ml"})

    assert response.status_code == 200
    assert response.json() == {
        "summary": "summary from agent",
        "sources": [
            {
                "title": "Source",
                "url": "https://example.com",
                "content": "snippet",
                "score": 0.5,
            }
        ],
        "query": "latest ml",
    }


def test_ai_feed_falls_back_when_agent_fails(monkeypatch) -> None:
    _reset_singletons()

    class FailingAgent:
        async def ainvoke(self, payload: dict[str, object]) -> dict[str, object]:
            raise RuntimeError("agent crashed")

    async def fake_fallback(query: str) -> dict[str, object]:
        assert query == "rss"
        return {"summary": "fallback", "sources": [], "query": query}

    monkeypatch.setattr(server, "_get_agent", lambda: FailingAgent())
    monkeypatch.setattr(server, "_fallback_ai_feed", fake_fallback)

    client = TestClient(server.app)
    response = client.post("/ai/feed", json={"query": "rss"})

    assert response.status_code == 200
    assert response.json() == {"summary": "fallback", "sources": [], "query": "rss"}


def test_ai_feed_returns_502_when_fallback_search_fails(monkeypatch) -> None:
    _reset_singletons()

    class FailingAgent:
        async def ainvoke(self, payload: dict[str, object]) -> dict[str, object]:
            raise RuntimeError("agent crashed")

    class FailingTavily:
        def search(self, query: str, max_results: int, topic: str) -> dict[str, object]:
            raise RuntimeError("tavily timeout")

    monkeypatch.setattr(server, "_get_agent", lambda: FailingAgent())
    server._tavily = FailingTavily()

    client = TestClient(server.app)
    response = client.post("/ai/feed", json={"query": "rss"})

    assert response.status_code == 502
    assert response.json() == {"detail": "Search failed: tavily timeout"}


def test_extract_sources_returns_empty_list_when_tavily_errors() -> None:
    _reset_singletons()

    class FailingTavily:
        def search(self, query: str, max_results: int, topic: str) -> dict[str, object]:
            raise RuntimeError("api unavailable")

    server._tavily = FailingTavily()
    assert server._extract_sources_from_tavily("markets") == []
