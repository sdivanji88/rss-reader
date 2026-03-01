const BASE = '/api';

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const headers = new Headers(init?.headers);
  if (!(init?.body instanceof FormData) && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }

  const res = await fetch(`${BASE}${path}`, {
    ...init,
    headers,
  });
  if (!res.ok) {
    const body = await res.json().catch(() => ({ error: res.statusText }));
    throw new Error(body.error || `Request failed: ${res.status}`);
  }
  if (res.status === 204) return undefined as T;
  return res.json();
}

// --- Types ---

export interface Feed {
  id: number;
  url: string;
  title: string;
  source_type: string;
  folder_id: number | null;
  user_id: number;
  created_at: string;
}

export interface Folder {
  id: number;
  name: string;
  parent_id: number | null;
  user_id: number;
}

export interface Article {
  id: number;
  feed_id: number;
  url: string;
  title: string;
  content: string;
  author: string;
  image_url: string | null;
  published_at: string;
  created_at: string;
}

export interface FeedTree {
  folder?: Folder;
  feeds: Feed[];
  children?: FeedTree[];
}

export interface ReadLaterItem {
  id: number;
  user_id: number;
  article_id: number;
  added_at: string;
  article?: Article;
}

export interface RecentlyReadItem {
  id: number;
  user_id: number;
  article_id: number;
  read_at: string;
  article?: Article;
}

export interface Favorite {
  id: number;
  user_id: number;
  entity_type: string;
  entity_id: number;
  created_at: string;
}

export interface SearchResult {
  title: string;
  url: string;
  content: string;
  score: number;
}

export interface AIFeedResult {
  summary: string;
  sources: SearchResult[];
  query: string;
}

export interface AIFeed {
  id: number;
  user_id: number;
  query: string;
  filters: string;
  result: string;
  created_at: string;
}

export interface OpmlImportInvalid {
  url: string;
  title?: string;
  reason: string;
}

export interface OpmlImportSkipped {
  url: string;
  reason: string;
}

export interface OpmlImportFailed {
  url: string;
  title?: string;
  error: string;
}

export interface OpmlImportResponse {
  created: Feed[];
  skipped_duplicates: OpmlImportSkipped[];
  invalid: OpmlImportInvalid[];
  failed: OpmlImportFailed[];
  summary: {
    created: number;
    skipped_duplicates: number;
    invalid: number;
    failed: number;
  };
}

// --- API Functions ---

export const api = {
  // Feeds
  listFeeds: () => request<Feed[]>('/feeds'),
  createFeed: (data: { url: string; title?: string; source_type?: string; folder_id?: number }) =>
    request<Feed>('/feeds', { method: 'POST', body: JSON.stringify(data) }),
  getFeed: (id: number) => request<Feed>(`/feeds/${id}`),
  updateFeed: (id: number, data: Partial<Feed>) =>
    request<Feed>(`/feeds/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
  deleteFeed: (id: number) => request<void>(`/feeds/${id}`, { method: 'DELETE' }),
  listArticles: (feedId: number, limit = 20, offset = 0) =>
    request<Article[]>(`/feeds/${feedId}/articles?limit=${limit}&offset=${offset}`),
  refreshFeed: (id: number) =>
    request<{ new_articles: number }>(`/feeds/${id}/refresh`, { method: 'POST' }),

  // Feed tree
  feedTree: () => request<FeedTree[]>('/feeds/tree'),

  // Folders
  listFolders: () => request<Folder[]>('/folders'),
  createFolder: (data: { name: string; parent_id?: number }) =>
    request<Folder>('/folders', { method: 'POST', body: JSON.stringify(data) }),
  deleteFolder: (id: number) => request<void>(`/folders/${id}`, { method: 'DELETE' }),

  // Sources
  addWebsite: (data: { url: string; folder_id?: number }) =>
    request<Feed[]>('/sources/website', { method: 'POST', body: JSON.stringify(data) }),
  addReddit: (data: { subreddit: string; folder_id?: number }) =>
    request<Feed>('/sources/reddit', { method: 'POST', body: JSON.stringify(data) }),
  addGoogleNews: (data: { topic: string; folder_id?: number }) =>
    request<Feed>('/sources/google-news', { method: 'POST', body: JSON.stringify(data) }),
  addOpml: (data: { file: File; target_mode: 'none' | 'existing' | 'new'; folder_id?: number; new_folder_name?: string }) => {
    const formData = new FormData();
    formData.append('file', data.file);
    formData.append('target_mode', data.target_mode);
    if (typeof data.folder_id === 'number') {
      formData.append('folder_id', String(data.folder_id));
    }
    if (data.new_folder_name) {
      formData.append('new_folder_name', data.new_folder_name);
    }
    return request<OpmlImportResponse>('/sources/opml', { method: 'POST', body: formData });
  },

  // My Feed
  myFeed: (limit = 30, offset = 0) =>
    request<Article[]>(`/my-feed?limit=${limit}&offset=${offset}`),

  // AI Feed
  createAIFeed: (query: string) =>
    request<AIFeedResult>('/ai-feed', { method: 'POST', body: JSON.stringify({ query }) }),
  listAIFeeds: () => request<AIFeed[]>('/ai-feeds'),

  // Search
  search: (q: string, maxResults = 10) =>
    request<SearchResult[]>(`/search?q=${encodeURIComponent(q)}&max_results=${maxResults}`),

  // Read Later
  listReadLater: () => request<ReadLaterItem[]>('/read-later'),
  addReadLater: (articleId: number) =>
    request<void>('/read-later', { method: 'POST', body: JSON.stringify({ article_id: articleId }) }),
  removeReadLater: (articleId: number) =>
    request<void>(`/read-later/${articleId}`, { method: 'DELETE' }),

  // Recently Read
  listRecentlyRead: () => request<RecentlyReadItem[]>('/recently-read'),
  recordRead: (articleId: number) =>
    request<void>('/recently-read', { method: 'POST', body: JSON.stringify({ article_id: articleId }) }),

  // Favorites
  listFavorites: () => request<Favorite[]>('/favorites'),
  addFavorite: (entityType: string, entityId: number) =>
    request<void>('/favorites', { method: 'POST', body: JSON.stringify({ entity_type: entityType, entity_id: entityId }) }),
  removeFavorite: (entityType: string, entityId: number) =>
    request<void>(`/favorites/${entityType}/${entityId}`, { method: 'DELETE' }),
};
