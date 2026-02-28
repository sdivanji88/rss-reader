import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Globe, MessageCircle, Newspaper as NewsIcon, Plus, X, Trash2 } from 'lucide-react';
import { api } from '../api/client';
import type { Feed } from '../api/client';
import EmptyState from '../components/EmptyState';
import LoadingSpinner from '../components/LoadingSpinner';

type Tab = 'websites' | 'reddit' | 'google-news';

export default function FollowSourcesPage() {
  const [tab, setTab] = useState<Tab>('websites');
  const [showAdd, setShowAdd] = useState(false);
  const queryClient = useQueryClient();

  const feeds = useQuery({
    queryKey: ['feeds'],
    queryFn: api.listFeeds,
  });

  const filteredFeeds = feeds.data?.filter((f) => {
    if (tab === 'websites') return f.source_type === 'website';
    if (tab === 'reddit') return f.source_type === 'reddit';
    return f.source_type === 'google_news';
  });

  const deleteFeed = useMutation({
    mutationFn: (id: number) => api.deleteFeed(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['feeds'] }),
  });

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <h2 className="text-2xl font-bold text-text">Follow Sources</h2>
        <button
          onClick={() => setShowAdd(true)}
          className="flex items-center gap-1.5 px-4 py-2 bg-primary text-white text-sm font-medium rounded-lg hover:bg-primary-dark transition-colors"
        >
          <Plus className="w-4 h-4" />
          Add Source
        </button>
      </div>

      <div className="flex gap-1 mb-6 bg-surface rounded-lg p-1 border border-border w-fit">
        {([
          { key: 'websites', icon: Globe, label: 'Websites' },
          { key: 'reddit', icon: MessageCircle, label: 'Reddit' },
          { key: 'google-news', icon: NewsIcon, label: 'Google News' },
        ] as const).map(({ key, icon: Icon, label }) => (
          <button
            key={key}
            onClick={() => setTab(key)}
            className={`flex items-center gap-2 px-4 py-2 text-sm font-medium rounded-md transition-colors ${
              tab === key
                ? 'bg-primary text-white'
                : 'text-text-secondary hover:text-text'
            }`}
          >
            <Icon className="w-4 h-4" />
            {label}
          </button>
        ))}
      </div>

      {feeds.isLoading && <LoadingSpinner />}

      {filteredFeeds && filteredFeeds.length === 0 && (
        <EmptyState
          icon={Globe}
          title={`No ${tab === 'reddit' ? 'subreddits' : tab === 'google-news' ? 'topics' : 'websites'} yet`}
          description={`Add ${tab === 'reddit' ? 'a subreddit' : tab === 'google-news' ? 'a topic' : 'a website'} to start following.`}
          action={{ label: 'Add Source', onClick: () => setShowAdd(true) }}
        />
      )}

      <div className="space-y-2">
        {filteredFeeds?.map((feed) => (
          <FeedRow key={feed.id} feed={feed} onDelete={() => deleteFeed.mutate(feed.id)} />
        ))}
      </div>

      {showAdd && (
        <AddSourceModal
          tab={tab}
          onClose={() => setShowAdd(false)}
          onSuccess={() => {
            setShowAdd(false);
            queryClient.invalidateQueries({ queryKey: ['feeds'] });
          }}
        />
      )}
    </div>
  );
}

function FeedRow({ feed, onDelete }: { feed: Feed; onDelete: () => void }) {
  return (
    <div className="flex items-center justify-between bg-surface rounded-lg border border-border px-5 py-3 hover:shadow-sm transition-shadow">
      <div className="min-w-0 flex-1">
        <p className="text-sm font-medium text-text truncate">{feed.title}</p>
        <p className="text-xs text-text-tertiary truncate">{feed.url}</p>
      </div>
      <button
        onClick={onDelete}
        className="ml-3 p-1.5 text-text-tertiary hover:text-danger rounded transition-colors"
      >
        <Trash2 className="w-4 h-4" />
      </button>
    </div>
  );
}

function AddSourceModal({
  tab,
  onClose,
  onSuccess,
}: {
  tab: Tab;
  onClose: () => void;
  onSuccess: () => void;
}) {
  const [value, setValue] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!value.trim()) return;
    setLoading(true);
    setError('');
    try {
      if (tab === 'websites') {
        await api.addWebsite({ url: value.trim() });
      } else if (tab === 'reddit') {
        await api.addReddit({ subreddit: value.trim() });
      } else {
        await api.addGoogleNews({ topic: value.trim() });
      }
      onSuccess();
    } catch (err: any) {
      setError(err.message || 'Failed to add source');
    } finally {
      setLoading(false);
    }
  };

  const placeholder =
    tab === 'websites'
      ? 'https://example.com or RSS feed URL'
      : tab === 'reddit'
        ? 'e.g., dataisbeautiful'
        : 'e.g., artificial intelligence';

  const label =
    tab === 'websites' ? 'Website URL' : tab === 'reddit' ? 'Subreddit Name' : 'Topic';

  return (
    <div className="fixed inset-0 bg-black/40 flex items-center justify-center z-50">
      <div className="bg-surface rounded-xl shadow-xl w-full max-w-md p-6">
        <div className="flex items-center justify-between mb-4">
          <h3 className="text-lg font-semibold text-text">
            Add {tab === 'websites' ? 'Website' : tab === 'reddit' ? 'Subreddit' : 'Google News Topic'}
          </h3>
          <button onClick={onClose} className="text-text-tertiary hover:text-text">
            <X className="w-5 h-5" />
          </button>
        </div>
        <form onSubmit={handleSubmit}>
          <label className="block text-sm font-medium text-text-secondary mb-1.5">
            {label}
          </label>
          <input
            type="text"
            value={value}
            onChange={(e) => setValue(e.target.value)}
            placeholder={placeholder}
            autoFocus
            className="w-full px-4 py-2.5 rounded-lg border border-border bg-surface-dim text-sm focus:outline-none focus:ring-2 focus:ring-primary/30 focus:border-primary"
          />
          {error && <p className="mt-2 text-sm text-danger">{error}</p>}
          <div className="flex justify-end gap-2 mt-5">
            <button
              type="button"
              onClick={onClose}
              className="px-4 py-2 text-sm text-text-secondary hover:text-text transition-colors"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={loading || !value.trim()}
              className="px-4 py-2 bg-primary text-white text-sm font-medium rounded-lg hover:bg-primary-dark transition-colors disabled:opacity-50"
            >
              {loading ? 'Adding...' : 'Add'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
