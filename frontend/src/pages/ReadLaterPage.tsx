import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { BookmarkPlus } from 'lucide-react';
import { api } from '../api/client';
import ArticleCard from '../components/ArticleCard';
import EmptyState from '../components/EmptyState';
import LoadingSpinner from '../components/LoadingSpinner';

export default function ReadLaterPage() {
  const queryClient = useQueryClient();

  const { data, isLoading } = useQuery({
    queryKey: ['read-later'],
    queryFn: api.listReadLater,
  });

  const remove = useMutation({
    mutationFn: (articleId: number) => api.removeReadLater(articleId),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['read-later'] }),
  });

  const recordRead = useMutation({
    mutationFn: (articleId: number) => api.recordRead(articleId),
  });

  return (
    <div>
      <h2 className="text-2xl font-bold text-text mb-1">Read Later</h2>
      <p className="mb-5 text-sm text-text-secondary">
        {data ? `${data.length} saved ${data.length === 1 ? 'article' : 'articles'}` : 'Your saved queue'}
      </p>

      {isLoading && <LoadingSpinner />}

      {data && data.length === 0 && (
        <EmptyState
          icon={BookmarkPlus}
          title="Nothing saved yet"
          description="Articles you save to read later will appear here."
        />
      )}

      <div className="space-y-3">
        {data?.map((item) =>
          item.article ? (
            <div key={item.id} className="relative">
              <ArticleCard
                article={item.article}
                onRead={(id) => recordRead.mutate(id)}
              />
              <button
                onClick={() => remove.mutate(item.article_id)}
                className="absolute right-3 top-3 rounded-md border border-border px-2 py-1 text-xs text-text-tertiary transition-colors hover:text-danger"
              >
                Remove
              </button>
            </div>
          ) : null
        )}
      </div>
    </div>
  );
}
