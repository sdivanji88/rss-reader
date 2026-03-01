import { api } from './client';

function jsonResponse(body: unknown, init?: ResponseInit) {
  return new Response(JSON.stringify(body), {
    headers: { 'Content-Type': 'application/json' },
    ...init,
  });
}

describe('api client', () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it('sends JSON requests with Content-Type for non-FormData bodies', async () => {
    const fetchSpy = vi
      .spyOn(globalThis, 'fetch')
      .mockResolvedValue(jsonResponse({ id: 1 }, { status: 200 }));

    await api.createFeed({ url: 'https://example.com/rss' });

    expect(fetchSpy).toHaveBeenCalledOnce();
    expect(fetchSpy).toHaveBeenCalledWith(
      '/api/feeds',
      expect.objectContaining({
        method: 'POST',
      }),
    );

    const [, init] = fetchSpy.mock.calls[0];
    const headers = new Headers(init?.headers);
    expect(headers.get('Content-Type')).toBe('application/json');
  });

  it('omits JSON Content-Type when posting OPML FormData', async () => {
    const fetchSpy = vi
      .spyOn(globalThis, 'fetch')
      .mockResolvedValue(
        jsonResponse(
          {
            created: [],
            skipped_duplicates: [],
            invalid: [],
            failed: [],
            summary: {
              created: 0,
              skipped_duplicates: 0,
              invalid: 0,
              failed: 0,
            },
          },
          { status: 200 },
        ),
      );

    const file = new File(['<opml></opml>'], 'sources.opml', { type: 'text/xml' });
    await api.addOpml({ file, target_mode: 'none' });

    const [, init] = fetchSpy.mock.calls[0];
    expect(init?.method).toBe('POST');
    expect(init?.body).toBeInstanceOf(FormData);
    const headers = new Headers(init?.headers);
    expect(headers.has('Content-Type')).toBe(false);
  });

  it('throws the API error message when request fails with JSON error payload', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      jsonResponse({ error: 'Bad source URL' }, { status: 400, statusText: 'Bad Request' }),
    );

    await expect(api.addWebsite({ url: 'not-a-url' })).rejects.toThrow('Bad source URL');
  });

  it('returns undefined for 204 responses', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response(null, { status: 204 }));

    await expect(api.deleteFeed(42)).resolves.toBeUndefined();
  });

  it('encodes search query and includes max_results in endpoint', async () => {
    const fetchSpy = vi
      .spyOn(globalThis, 'fetch')
      .mockResolvedValue(jsonResponse([], { status: 200 }));

    await api.search('cats & dogs', 25);

    expect(fetchSpy).toHaveBeenCalledWith(
      '/api/search?q=cats%20%26%20dogs&max_results=25',
      expect.any(Object),
    );
  });

  it('falls back to statusText when error response is not JSON', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      new Response('<html>error</html>', {
        status: 502,
        statusText: 'Bad Gateway',
        headers: { 'Content-Type': 'text/html' },
      }),
    );

    await expect(api.listFeeds()).rejects.toThrow('Bad Gateway');
  });

  it('builds correct endpoint paths for listArticles and refreshFeed', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch');
    fetchSpy.mockResolvedValueOnce(jsonResponse([], { status: 200 }));
    fetchSpy.mockResolvedValueOnce(jsonResponse({ new_articles: 2 }, { status: 200 }));

    await api.listArticles(11, 50, 10);
    await api.refreshFeed(11);

    expect(fetchSpy).toHaveBeenNthCalledWith(
      1,
      '/api/feeds/11/articles?limit=50&offset=10',
      expect.any(Object),
    );
    expect(fetchSpy).toHaveBeenNthCalledWith(
      2,
      '/api/feeds/11/refresh',
      expect.objectContaining({ method: 'POST' }),
    );
  });

  it('uses delete method and entity path for removeFavorite', async () => {
    const fetchSpy = vi
      .spyOn(globalThis, 'fetch')
      .mockResolvedValue(new Response(null, { status: 204 }));

    await api.removeFavorite('feed', 11);

    expect(fetchSpy).toHaveBeenCalledWith(
      '/api/favorites/feed/11',
      expect.objectContaining({ method: 'DELETE' }),
    );
  });

  it('builds ai feed endpoints with expected methods and body', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch');
    fetchSpy.mockResolvedValueOnce(jsonResponse({ summary: 'ok', sources: [], query: 'space news' }, { status: 200 }));
    fetchSpy.mockResolvedValueOnce(jsonResponse([], { status: 200 }));

    await api.createAIFeed('space news');
    await api.listAIFeeds();

    expect(fetchSpy).toHaveBeenNthCalledWith(
      1,
      '/api/ai-feed',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify({ query: 'space news' }),
      }),
    );
    expect(fetchSpy).toHaveBeenNthCalledWith(2, '/api/ai-feeds', expect.any(Object));
  });

  it('builds read-later endpoints and payloads', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch');
    fetchSpy.mockResolvedValueOnce(jsonResponse([], { status: 200 }));
    fetchSpy.mockResolvedValueOnce(new Response(null, { status: 204 }));
    fetchSpy.mockResolvedValueOnce(new Response(null, { status: 204 }));

    await api.listReadLater();
    await api.addReadLater(77);
    await api.removeReadLater(77);

    expect(fetchSpy).toHaveBeenNthCalledWith(1, '/api/read-later', expect.any(Object));
    expect(fetchSpy).toHaveBeenNthCalledWith(
      2,
      '/api/read-later',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify({ article_id: 77 }),
      }),
    );
    expect(fetchSpy).toHaveBeenNthCalledWith(
      3,
      '/api/read-later/77',
      expect.objectContaining({ method: 'DELETE' }),
    );
  });

  it('builds recently-read endpoints and payloads', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch');
    fetchSpy.mockResolvedValueOnce(jsonResponse([], { status: 200 }));
    fetchSpy.mockResolvedValueOnce(new Response(null, { status: 204 }));

    await api.listRecentlyRead();
    await api.recordRead(88);

    expect(fetchSpy).toHaveBeenNthCalledWith(1, '/api/recently-read', expect.any(Object));
    expect(fetchSpy).toHaveBeenNthCalledWith(
      2,
      '/api/recently-read',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify({ article_id: 88 }),
      }),
    );
  });
});
