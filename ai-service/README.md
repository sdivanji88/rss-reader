# Optional AI service

Install Python 3.11+ and [uv](https://docs.astral.sh/uv/). From the repository root, create a local configuration once.

```sh
cp -n ai-service/.env.example ai-service/.env
```

Set `TAVILY_API_KEY` for Search and Discover. Add `ANTHROPIC_API_KEY` for AI-generated briefs. AI Feed may fall back to a Tavily search if generation fails. Both providers may charge for requests.

Run `make ai-service` in a separate terminal. uv installs dependencies and starts FastAPI on `127.0.0.1:8000`. Restart after editing keys. The Go API calls `POST /search` and `POST /ai/feed`. Anyone with access can use your provider credits. See [security notes](../SECURITY.md).
