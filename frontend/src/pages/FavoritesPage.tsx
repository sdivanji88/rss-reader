import { useMemo, useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { format, isToday } from 'date-fns';
import { BookmarkPlus, Check, EyeOff, Folder, Hash, Star, Trash2, X } from 'lucide-react';
import { api } from '../api/client';
import type { Article } from '../api/client';
import EmptyState from '../components/EmptyState';
import LoadingSpinner from '../components/LoadingSpinner';

export default function FavoritesPage() {
  const queryClient = useQueryClient();
  const [selectedTopicId, setSelectedTopicId] = useState<number | null>(null);
  const [hiddenArticleIds, setHiddenArticleIds] = useState<number[]>([]);

  const favorites = useQuery({
    queryKey: ['favorites'],
    queryFn: api.listFavorites,
  });

  const feeds = useQuery({
    queryKey: ['feeds'],
    queryFn: api.listFeeds,
  });

  const folders = useQuery({
    queryKey: ['folders'],
    queryFn: api.listFolders,
  });
  const recentlyRead = useQuery({
    queryKey: ['recently-read'],
    queryFn: api.listRecentlyRead,
  });
  const selectedTopicArticles = useQuery({
    queryKey: ['favorite-topic-articles', selectedTopicId],
    queryFn: () => api.listArticles(selectedTopicId!, 100, 0),
    enabled: selectedTopicId !== null,
  });

  const remove = useMutation({
    mutationFn: ({ entityType, entityId }: { entityType: string; entityId: number }) =>
      api.removeFavorite(entityType, entityId),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['favorites'] }),
  });
  const bookmarkArticle = useMutation({
    mutationFn: (articleId: number) => api.addReadLater(articleId),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['read-later'] }),
  });
  const markArticleRead = useMutation({
    mutationFn: (articleId: number) => api.recordRead(articleId),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['recently-read'] }),
  });

  const resolvedName = (entityType: string, entityId: number): string => {
    if (entityType === 'feed') {
      return feeds.data?.find((f) => f.id === entityId)?.title || `Feed #${entityId}`;
    }
    if (entityType === 'folder') {
      return folders.data?.find((f) => f.id === entityId)?.name || `Folder #${entityId}`;
    }
    return `${entityType} #${entityId}`;
  };
  const selectedTopicTitle = selectedTopicId ? resolvedName('feed', selectedTopicId) : null;
  const unreadByDate = useMemo(() => {
    const readIds = new Set((recentlyRead.data ?? []).map((item) => item.article_id));
    const hiddenIds = new Set(hiddenArticleIds);
    const unread = (selectedTopicArticles.data ?? []).filter(
      (article) => !readIds.has(article.id) && !hiddenIds.has(article.id),
    );
    return groupArticlesByDate(unread);
  }, [recentlyRead.data, selectedTopicArticles.data, hiddenArticleIds]);

  return (
    <div>
      <h2 className="text-2xl font-bold text-text mb-1">Favorites</h2>
      <p className="mb-6 text-sm text-text-secondary">
        Quick access to your starred folders and topics.
      </p>

      {favorites.isLoading && <LoadingSpinner />}

      {favorites.data && favorites.data.length === 0 && (
        <EmptyState
          icon={Star}
          title="No favorites yet"
          description="Star feeds or folders to quickly access them here."
        />
      )}

      <div className="space-y-6">
        <section>
          <h3 className="mb-3 text-xs font-semibold uppercase tracking-wide text-text-secondary">
            Favorite Folders
          </h3>
          <div className="space-y-2">
            {favorites.data
              ?.filter((fav) => fav.entity_type === 'folder')
              .map((fav) => (
                <div
                  key={fav.id}
                  className="flex items-center justify-between rounded-lg border border-border bg-surface px-5 py-3"
                >
                  <div className="flex items-center gap-3">
                    <Folder className="h-4 w-4 text-warning" />
                    <div>
                      <p className="text-sm font-medium text-text">{resolvedName(fav.entity_type, fav.entity_id)}</p>
                      <p className="text-xs text-text-tertiary">Unread: 0</p>
                    </div>
                  </div>
                  <button
                    onClick={() =>
                      remove.mutate({ entityType: fav.entity_type, entityId: fav.entity_id })
                    }
                    className="rounded p-1.5 text-text-tertiary transition-colors hover:text-danger"
                  >
                    <Trash2 className="h-4 w-4" />
                  </button>
                </div>
              ))}
            {favorites.data?.filter((fav) => fav.entity_type === 'folder').length === 0 && (
              <p className="text-sm text-text-tertiary">No starred folders yet.</p>
            )}
          </div>
        </section>

        <section>
          <h3 className="mb-3 text-xs font-semibold uppercase tracking-wide text-text-secondary">
            Favorite Topics
          </h3>
          <div className="space-y-2">
            {favorites.data
              ?.filter((fav) => fav.entity_type === 'feed')
              .map((fav) => (
                <div
                  key={fav.id}
                  className="flex items-center justify-between rounded-lg border border-border bg-surface px-5 py-3"
                >
                  <div className="flex items-center gap-3">
                    <Hash className="h-4 w-4 text-primary" />
                    <div>
                      <p className="text-sm font-medium text-text">
                        <button
                          onClick={() => setSelectedTopicId(fav.entity_id)}
                          className={`text-left transition-colors hover:text-primary ${
                            selectedTopicId === fav.entity_id ? 'text-primary' : ''
                          }`}
                        >
                          {resolvedName(fav.entity_type, fav.entity_id)}
                        </button>
                      </p>
                      <p className="text-xs text-text-tertiary">Unread: 0</p>
                    </div>
                  </div>
                  <button
                    onClick={() =>
                      remove.mutate({ entityType: fav.entity_type, entityId: fav.entity_id })
                    }
                    className="rounded p-1.5 text-text-tertiary transition-colors hover:text-danger"
                  >
                    <Trash2 className="h-4 w-4" />
                  </button>
                </div>
              ))}
            {favorites.data?.filter((fav) => fav.entity_type === 'feed').length === 0 && (
              <p className="text-sm text-text-tertiary">No starred topics yet.</p>
            )}
          </div>
        </section>
      </div>

      {selectedTopicId !== null && (
        <section className="mt-6 rounded-xl border border-border bg-surface p-4">
          <div className="mb-3 flex items-center justify-between">
            <div>
              <h3 className="text-base font-semibold text-text">{selectedTopicTitle}</h3>
              <p className="text-xs text-text-secondary">
                Unread articles grouped by published date
              </p>
            </div>
            <button
              onClick={() => setSelectedTopicId(null)}
              className="rounded p-1 text-text-tertiary transition-colors hover:bg-surface-hover hover:text-text"
              aria-label="Close unread articles panel"
            >
              <X className="h-4 w-4" />
            </button>
          </div>
          {selectedTopicArticles.isLoading || recentlyRead.isLoading ? (
            <LoadingSpinner />
          ) : unreadByDate.length === 0 ? (
            <p className="text-sm text-text-tertiary">No unread articles for this topic.</p>
          ) : (
            <div className="space-y-4">
              {unreadByDate.map((group) => (
                <div key={group.label}>
                  <h4 className="mb-2 text-sm font-semibold text-text-secondary">{group.label}</h4>
                  <div className="space-y-2">
                    {group.articles.map((article) => (
                      <div
                        key={article.id}
                        className="group rounded-lg border border-border px-3 py-2 transition-colors hover:border-primary"
                      >
                        <div className="flex items-start justify-between gap-2">
                          <a
                            href={article.url}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="line-clamp-2 text-sm font-medium text-text hover:text-primary"
                          >
                            {article.title}
                          </a>
                          <div className="flex items-center gap-1 opacity-0 transition-opacity group-hover:opacity-100">
                            <button
                              onClick={(e) => {
                                e.preventDefault();
                                bookmarkArticle.mutate(article.id);
                              }}
                              className="rounded p-1 text-text-tertiary hover:bg-surface-hover hover:text-primary"
                              title="Bookmark article"
                              aria-label="Bookmark article"
                            >
                              <BookmarkPlus className="h-3.5 w-3.5" />
                            </button>
                            <button
                              onClick={(e) => {
                                e.preventDefault();
                                markArticleRead.mutate(article.id);
                              }}
                              className="rounded p-1 text-text-tertiary hover:bg-surface-hover hover:text-success"
                              title="Mark as read"
                              aria-label="Mark as read"
                            >
                              <Check className="h-3.5 w-3.5" />
                            </button>
                            <button
                              onClick={(e) => {
                                e.preventDefault();
                                markArticleRead.mutate(article.id);
                                setHiddenArticleIds((current) =>
                                  current.includes(article.id) ? current : [...current, article.id],
                                );
                              }}
                              className="rounded p-1 text-text-tertiary hover:bg-surface-hover hover:text-text"
                              title="Mark as read and hide"
                              aria-label="Mark as read and hide"
                            >
                              <EyeOff className="h-3.5 w-3.5" />
                            </button>
                          </div>
                        </div>
                        <p className="mt-1 text-xs text-text-tertiary">
                          {format(new Date(article.published_at || article.created_at), 'h:mm a')}
                        </p>
                      </div>
                    ))}
                  </div>
                </div>
              ))}
            </div>
          )}
        </section>
      )}
    </div>
  );
}

function groupArticlesByDate(articles: Article[]): Array<{ label: string; dateKey: number; articles: Article[] }> {
  const sorted = [...articles].sort((a, b) => {
    const bTime = new Date(b.published_at || b.created_at).getTime();
    const aTime = new Date(a.published_at || a.created_at).getTime();
    return bTime - aTime;
  });

  const grouped = new Map<string, { label: string; dateKey: number; articles: Article[] }>();

  for (const article of sorted) {
    const date = new Date(article.published_at || article.created_at);
    const key = format(date, 'yyyy-MM-dd');
    if (!grouped.has(key)) {
      grouped.set(key, {
        label: isToday(date) ? 'Today' : format(date, 'MMM d, yyyy'),
        dateKey: new Date(date.getFullYear(), date.getMonth(), date.getDate()).getTime(),
        articles: [],
      });
    }
    grouped.get(key)!.articles.push(article);
  }

  return [...grouped.values()].sort((a, b) => b.dateKey - a.dateKey);
}
