import { useMemo, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Globe, MessageCircle, Newspaper as NewsIcon, Plus, Trash2 } from 'lucide-react';
import { api } from '../api/client';
import type { Feed } from '../api/client';
import EmptyState from '../components/EmptyState';
import LoadingSpinner from '../components/LoadingSpinner';

type Tab = 'websites' | 'reddit' | 'google-news';

export default function FollowSourcesPage() {
  const [tab, setTab] = useState<Tab>('websites');
  const [value, setValue] = useState('');
  const [targetMode, setTargetMode] = useState<'existing' | 'new'>('existing');
  const [selectedFolderId, setSelectedFolderId] = useState<number | null>(null);
  const [newFolderName, setNewFolderName] = useState('');
  const [formError, setFormError] = useState('');
  const queryClient = useQueryClient();

  const feeds = useQuery({
    queryKey: ['feeds'],
    queryFn: api.listFeeds,
  });

  const folders = useQuery({
    queryKey: ['folders'],
    queryFn: api.listFolders,
  });

  const filteredFeeds = useMemo(
    () =>
      (feeds.data ?? []).filter((f) => {
        if (tab === 'websites') return f.source_type === 'website';
        if (tab === 'reddit') return f.source_type === 'reddit';
        return f.source_type === 'google_news';
      }),
    [feeds.data, tab],
  );

  const addSource = useMutation({
    mutationFn: async () => {
      const trimmed = value.trim();
      if (!trimmed) throw new Error('Please provide a value before adding a source.');

      let folderId = selectedFolderId;
      if (targetMode === 'new') {
        const trimmedFolderName = newFolderName.trim();
        if (!trimmedFolderName) throw new Error('Please enter a folder name.');
        const folder = await api.createFolder({ name: trimmedFolderName });
        folderId = folder.id;
      }

      if (tab === 'websites') {
        return api.addWebsite({ url: trimmed, folder_id: folderId ?? undefined });
      }
      if (tab === 'reddit') {
        return api.addReddit({ subreddit: trimmed, folder_id: folderId ?? undefined });
      }
      return api.addGoogleNews({ topic: trimmed, folder_id: folderId ?? undefined });
    },
    onSuccess: () => {
      setValue('');
      setNewFolderName('');
      setFormError('');
      queryClient.invalidateQueries({ queryKey: ['feeds'] });
      queryClient.invalidateQueries({ queryKey: ['feed-tree'] });
      queryClient.invalidateQueries({ queryKey: ['folders'] });
    },
    onError: (error) => {
      setFormError((error as Error).message || 'Failed to add source');
    },
  });

  const deleteFeed = useMutation({
    mutationFn: (id: number) => api.deleteFeed(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['feeds'] });
      queryClient.invalidateQueries({ queryKey: ['feed-tree'] });
    },
  });

  const recentlyAdded = useMemo(
    () =>
      [...(feeds.data ?? [])]
        .sort(
          (a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime(),
        )
        .slice(0, 5),
    [feeds.data],
  );

  const activeLabel =
    tab === 'websites' ? 'Website URL' : tab === 'reddit' ? 'Subreddit Name' : 'Google News Topic';
  const activePlaceholder =
    tab === 'websites'
      ? 'https://example.com or RSS feed URL'
      : tab === 'reddit'
        ? 'e.g. dataisbeautiful'
        : 'e.g. artificial intelligence';

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold text-text">Follow Sources</h2>
        <p className="mt-1 text-sm text-text-secondary">
          Add new sources in a guided flow and route them into the right folder.
        </p>
      </div>

      <section className="rounded-xl border border-border bg-surface p-5">
        <div className="mb-4 flex gap-1 rounded-lg border border-border bg-surface p-1 w-fit">
          {([
            { key: 'websites', icon: Globe, label: 'Websites' },
            { key: 'reddit', icon: MessageCircle, label: 'Reddit' },
            { key: 'google-news', icon: NewsIcon, label: 'Google News' },
          ] as const).map(({ key, icon: Icon, label }) => (
            <button
              key={key}
              onClick={() => {
                setTab(key);
                setFormError('');
              }}
              className={`flex items-center gap-2 rounded-md px-4 py-2 text-sm font-medium transition-colors ${
                tab === key ? 'bg-primary text-white' : 'text-text-secondary hover:text-text'
              }`}
            >
              <Icon className="h-4 w-4" />
              {label}
            </button>
          ))}
        </div>

        <form
          onSubmit={(e) => {
            e.preventDefault();
            addSource.mutate();
          }}
          className="space-y-4"
        >
          <div>
            <label className="mb-1.5 block text-sm font-medium text-text-secondary">{activeLabel}</label>
            <input
              type="text"
              value={value}
              onChange={(e) => setValue(e.target.value)}
              placeholder={activePlaceholder}
              className="w-full rounded-lg border border-border bg-surface-dim px-4 py-2.5 text-sm focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/30"
            />
          </div>

          <div>
            <p className="mb-2 text-sm font-medium text-text-secondary">Destination folder</p>
            <div className="mb-2 flex gap-4">
              <label className="inline-flex items-center gap-2 text-sm text-text-secondary">
                <input
                  type="radio"
                  checked={targetMode === 'existing'}
                  onChange={() => setTargetMode('existing')}
                />
                Existing folder
              </label>
              <label className="inline-flex items-center gap-2 text-sm text-text-secondary">
                <input
                  type="radio"
                  checked={targetMode === 'new'}
                  onChange={() => setTargetMode('new')}
                />
                New folder
              </label>
            </div>
            {targetMode === 'existing' ? (
              <select
                value={selectedFolderId ?? ''}
                onChange={(e) => setSelectedFolderId(e.target.value ? Number(e.target.value) : null)}
                className="w-full rounded-lg border border-border bg-surface px-3 py-2.5 text-sm focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/30"
              >
                <option value="">No folder</option>
                {(folders.data ?? []).map((folder) => (
                  <option key={folder.id} value={folder.id}>
                    {folder.name}
                  </option>
                ))}
              </select>
            ) : (
              <input
                type="text"
                value={newFolderName}
                onChange={(e) => setNewFolderName(e.target.value)}
                placeholder="e.g. Tech News"
                className="w-full rounded-lg border border-border bg-surface px-4 py-2.5 text-sm focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/30"
              />
            )}
          </div>

          {formError && <p className="text-sm text-danger">{formError}</p>}

          <button
            type="submit"
            disabled={addSource.isPending || !value.trim()}
            className="inline-flex items-center gap-1.5 rounded-lg bg-primary px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-primary-dark disabled:opacity-50"
          >
            <Plus className="h-4 w-4" />
            {addSource.isPending ? 'Adding...' : 'Add Source'}
          </button>
        </form>
      </section>

      {(feeds.isLoading || folders.isLoading) && <LoadingSpinner />}

      <section className="rounded-xl border border-border bg-surface p-5">
        <h3 className="mb-3 text-sm font-semibold text-text-secondary uppercase tracking-wide">
          Recently Added
        </h3>
        {recentlyAdded.length === 0 ? (
          <EmptyState
            icon={Globe}
            title="No sources yet"
            description="Add your first source using the form above."
          />
        ) : (
          <div className="space-y-2">
            {recentlyAdded.map((feed) => (
              <FeedRow key={feed.id} feed={feed} onDelete={() => deleteFeed.mutate(feed.id)} />
            ))}
          </div>
        )}
      </section>

      <section className="rounded-xl border border-border bg-surface p-5">
        <h3 className="mb-3 text-sm font-semibold text-text-secondary uppercase tracking-wide">
          {tab === 'reddit' ? 'Tracked Subreddits' : tab === 'google-news' ? 'Tracked Topics' : 'Tracked Websites'}
        </h3>

        {filteredFeeds.length === 0 ? (
          <EmptyState
            icon={tab === 'reddit' ? MessageCircle : tab === 'google-news' ? NewsIcon : Globe}
            title={`No ${tab === 'reddit' ? 'subreddits' : tab === 'google-news' ? 'topics' : 'websites'} yet`}
            description={`Add ${tab === 'reddit' ? 'a subreddit' : tab === 'google-news' ? 'a topic' : 'a website'} to start following.`}
          />
        ) : (
          <div className="space-y-2">
            {filteredFeeds.map((feed) => (
              <FeedRow key={feed.id} feed={feed} onDelete={() => deleteFeed.mutate(feed.id)} />
            ))}
          </div>
        )}
      </section>
    </div>
  );
}

function FeedRow({ feed, onDelete }: { feed: Feed; onDelete: () => void }) {
  return (
    <div className="flex items-center justify-between rounded-lg border border-border bg-surface px-5 py-3 transition-shadow hover:shadow-sm">
      <div className="min-w-0 flex-1">
        <p className="truncate text-sm font-medium text-text">{feed.title}</p>
        <p className="truncate text-xs text-text-tertiary">{feed.url}</p>
      </div>
      <button
        onClick={onDelete}
        className="ml-3 rounded p-1.5 text-text-tertiary transition-colors hover:text-danger"
      >
        <Trash2 className="h-4 w-4" />
      </button>
    </div>
  );
}
