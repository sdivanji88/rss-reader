import ServiceNotice from '../components/ServiceNotice';
import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Newspaper, TrendingUp } from 'lucide-react';
import { api } from '../api/client';
import ArticleCard from '../components/ArticleCard';
import EmptyState from '../components/EmptyState';
import LoadingSpinner from '../components/LoadingSpinner';

type Tab = 'my-feed' | 'explore';

export default function TodayPage() {
  const [tab, setTab] = useState<Tab>('my-feed');
  const [exploreQuery, setExploreQuery] = useState('');
  const queryClient = useQueryClient();

  const myFeed = useQuery({
    queryKey: ['my-feed'],
    queryFn: () => api.myFeed(),
  });

  const explore = useQuery({
    queryKey: ['explore', exploreQuery],
    queryFn: () => api.search(exploreQuery || 'trending news today'),
    enabled: tab === 'explore',
  });

  const readLater = useMutation({
    mutationFn: (articleId: number) => api.addReadLater(articleId),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['read-later'] }),
  });

  const recordRead = useMutation({
    mutationFn: (articleId: number) => api.recordRead(articleId),
  });

  return (
    <div>
      <div className="mb-6">
        <h2 className="text-2xl font-bold text-text">Today</h2>
        <p className="mt-1 text-sm text-text-secondary">
          Catch up on your latest feed updates or discover new stories.
        </p>
      </div>

      <div className="flex gap-1 mb-6 bg-surface rounded-lg p-1 border border-border w-fit">
        <button
          onClick={() => setTab('my-feed')}
          className={`flex items-center gap-2 px-4 py-2 text-sm font-medium rounded-md transition-colors ${
            tab === 'my-feed'
              ? 'bg-primary text-white'
              : 'text-text-secondary hover:text-text'
          }`}
        >
          <Newspaper className="w-4 h-4" />
          Following
        </button>
        <button
          onClick={() => setTab('explore')}
          className={`flex items-center gap-2 px-4 py-2 text-sm font-medium rounded-md transition-colors ${
            tab === 'explore'
              ? 'bg-primary text-white'
              : 'text-text-secondary hover:text-text'
          }`}
        >
          <TrendingUp className="w-4 h-4" />
          Discover
        </button>
      </div>

      {tab === 'my-feed' && (
        <>
          {myFeed.isLoading && <LoadingSpinner />}
          {myFeed.data && myFeed.data.length === 0 && (
            <EmptyState
              icon={Newspaper}
              title="No articles yet"
              description="Subscribe to some feeds to see articles here."
            />
          )}
          <div className="space-y-3">
            {myFeed.data?.map((article) => (
              <ArticleCard
                key={article.id}
                article={article}
                onReadLater={(id) => readLater.mutate(id)}
                onRead={(id) => recordRead.mutate(id)}
              />
            ))}
          </div>
        </>
      )}

      {tab === 'explore' && (
        <>
          <div className="mb-4">
            <p className="mb-2 text-sm text-text-secondary">
              Explore uses the existing search feed to surface trending coverage.
            </p>
            <input
              type="text"
              placeholder="Try a topic like climate policy or ai agents..."
              value={exploreQuery}
              onChange={(e) => setExploreQuery(e.target.value)}
              className="w-full max-w-md px-4 py-2.5 rounded-lg border border-border bg-surface text-sm focus:outline-none focus:ring-2 focus:ring-primary/30 focus:border-primary"
            />
          </div>
          {explore.isLoading && <LoadingSpinner />}
          {explore.isError && <ServiceNotice />}
          {explore.data && explore.data.length === 0 && (
            <EmptyState
              icon={TrendingUp}
              title="No results"
              description="Try a different search term."
            />
          )}
          <div className="space-y-3">
            {explore.data?.map((result, i) => (
              <a
                key={i}
                href={result.url}
                target="_blank"
                rel="noopener noreferrer"
                className="block bg-surface rounded-lg border border-border p-5 hover:shadow-md transition-shadow"
              >
                <h3 className="text-base font-semibold text-text hover:text-primary">
                  {result.title}
                </h3>
                <p className="mt-1 text-sm text-text-secondary line-clamp-2">
                  {result.content}
                </p>
                <span className="mt-2 block text-xs text-text-tertiary truncate">
                  {result.url}
                </span>
              </a>
            ))}
          </div>
        </>
      )}
    </div>
  );
}
