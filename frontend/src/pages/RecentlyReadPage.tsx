import { useQuery } from '@tanstack/react-query';
import { Clock } from 'lucide-react';
import { api } from '../api/client';
import ArticleCard from '../components/ArticleCard';
import EmptyState from '../components/EmptyState';
import LoadingSpinner from '../components/LoadingSpinner';

export default function RecentlyReadPage() {
  const { data, isLoading } = useQuery({
    queryKey: ['recently-read'],
    queryFn: api.listRecentlyRead,
  });

  return (
    <div>
      <h2 className="text-2xl font-bold text-text mb-1">Recently Read</h2>
      <p className="mb-6 text-sm text-text-secondary">
        {data ? `${data.length} recent ${data.length === 1 ? 'article' : 'articles'}` : 'Your reading history'}
      </p>

      {isLoading && <LoadingSpinner />}

      {data && data.length === 0 && (
        <EmptyState
          icon={Clock}
          title="No reading history"
          description="Articles you open will appear here, up to the last 10."
        />
      )}

      <div className="space-y-3">
        {data?.map((item) =>
          item.article ? (
            <ArticleCard key={item.id} article={item.article} />
          ) : null
        )}
      </div>
    </div>
  );
}
