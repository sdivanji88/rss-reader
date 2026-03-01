import { useMemo, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Globe, MessageCircle, Newspaper as NewsIcon, Plus, Trash2, Upload } from 'lucide-react';
import { api } from '../api/client';
import type { Feed } from '../api/client';
import type { OpmlImportResponse } from '../api/client';
import EmptyState from '../components/EmptyState';
import LoadingSpinner from '../components/LoadingSpinner';

type Tab = 'websites' | 'reddit' | 'google-news' | 'upload-file';
const MAX_UPLOAD_DETAILS = 20;

export default function FollowSourcesPage() {
  const [tab, setTab] = useState<Tab>('websites');
  const [value, setValue] = useState('');
  const [targetMode, setTargetMode] = useState<'existing' | 'new'>('existing');
  const [selectedFolderId, setSelectedFolderId] = useState<number | null>(null);
  const [newFolderName, setNewFolderName] = useState('');
  const [selectedFile, setSelectedFile] = useState<File | null>(null);
  const [formError, setFormError] = useState('');
  const [formInfo, setFormInfo] = useState('');
  const [uploadResult, setUploadResult] = useState<OpmlImportResponse | null>(null);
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
        if (tab === 'google-news') return f.source_type === 'google_news';
        return f.source_type === 'website';
      }),
    [feeds.data, tab],
  );

  const addSource = useMutation({
    mutationFn: async () => {
      const trimmed = value.trim();

      let folderId = selectedFolderId;
      if (targetMode === 'new') {
        const trimmedFolderName = newFolderName.trim();
        if (!trimmedFolderName) throw new Error('Please enter a folder name.');
        const folder = await api.createFolder({ name: trimmedFolderName });
        folderId = folder.id;
      }

      if (tab === 'upload-file') {
        if (!selectedFile) throw new Error('Please upload a valid OPML file.');
        const targetModeForUpload =
          targetMode === 'new' ? 'new' : folderId != null ? 'existing' : 'none';
        return api.addOpml({
          file: selectedFile,
          target_mode: targetModeForUpload,
          folder_id: folderId ?? undefined,
          new_folder_name: targetMode === 'new' ? newFolderName.trim() : undefined,
        });
      }

      if (!trimmed) throw new Error('Please provide a value before adding a source.');
      if (tab === 'websites') {
        return api.addWebsite({ url: trimmed, folder_id: folderId ?? undefined });
      }
      if (tab === 'reddit') {
        return api.addReddit({ subreddit: trimmed, folder_id: folderId ?? undefined });
      }
      return api.addGoogleNews({ topic: trimmed, folder_id: folderId ?? undefined });
    },
    onSuccess: (result) => {
      setValue('');
      setNewFolderName('');
      setSelectedFile(null);
      setFormError('');
      if (tab === 'upload-file') {
        const latestUploadResult = result as OpmlImportResponse;
        const summary = latestUploadResult.summary;
        const messages = [
          `Created ${summary.created}`,
          `Skipped ${summary.skipped_duplicates}`,
          `Invalid ${summary.invalid}`,
          `Failed ${summary.failed}`,
        ];
        setFormInfo(`Import complete. ${messages.join(' · ')}`);
        setUploadResult(latestUploadResult);
      } else {
        setFormInfo('');
        setUploadResult(null);
      }
      queryClient.invalidateQueries({ queryKey: ['feeds'] });
      queryClient.invalidateQueries({ queryKey: ['feed-tree'] });
      queryClient.invalidateQueries({ queryKey: ['folders'] });
    },
    onError: (error) => {
      setFormInfo('');
      setUploadResult(null);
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
    tab === 'websites'
      ? 'Website URL'
      : tab === 'reddit'
        ? 'Subreddit Name'
        : tab === 'google-news'
          ? 'Google News Topic'
          : 'OPML File';
  const activePlaceholder =
    tab === 'websites'
      ? 'https://example.com or RSS feed URL'
      : tab === 'reddit'
        ? 'e.g. dataisbeautiful'
        : tab === 'google-news'
          ? 'e.g. artificial intelligence'
          : '';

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
            {
              key: 'upload-file',
              icon: Upload,
              label: 'Upload File',
              tooltip: 'Accepts valid OPML file',
            },
          ] as const).map(({ key, icon: Icon, label, tooltip }) => (
            <button
              key={key}
              onClick={() => {
                setTab(key);
                setFormError('');
                setFormInfo('');
                setUploadResult(null);
              }}
              title={tooltip}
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
            {tab === 'upload-file' ? (
              <input
                type="file"
                accept=".opml,.xml,text/xml,application/xml"
                onChange={(e) => setSelectedFile(e.target.files?.[0] ?? null)}
                className="w-full rounded-lg border border-border bg-surface-dim px-3 py-2 text-sm file:mr-3 file:rounded file:border-0 file:bg-primary file:px-3 file:py-1.5 file:text-sm file:font-medium file:text-white hover:file:bg-primary-dark"
              />
            ) : (
              <input
                type="text"
                value={value}
                onChange={(e) => setValue(e.target.value)}
                placeholder={activePlaceholder}
                className="w-full rounded-lg border border-border bg-surface-dim px-4 py-2.5 text-sm focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/30"
              />
            )}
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
          {formInfo && <p className="text-sm text-success">{formInfo}</p>}
          {tab === 'upload-file' && uploadResult && (
            <div className="space-y-3 rounded-lg border border-border bg-surface-dim p-3 text-sm">
              {uploadResult.invalid.length > 0 && (
                <div>
                  <p className="mb-1 font-medium text-danger">Invalid Entries ({uploadResult.invalid.length})</p>
                  <ul className="space-y-1 text-text-secondary">
                    {uploadResult.invalid.slice(0, MAX_UPLOAD_DETAILS).map((item, index) => (
                      <li key={`${item.url}-${index}`} className="break-all">
                        {(item.title || item.url || 'Unknown entry') + ': ' + item.reason}
                      </li>
                    ))}
                  </ul>
                  {uploadResult.invalid.length > MAX_UPLOAD_DETAILS && (
                    <p className="mt-1 text-xs text-text-tertiary">
                      Showing first {MAX_UPLOAD_DETAILS} entries. {uploadResult.invalid.length - MAX_UPLOAD_DETAILS} more not shown.
                    </p>
                  )}
                </div>
              )}

              {uploadResult.skipped_duplicates.length > 0 && (
                <div>
                  <p className="mb-1 font-medium text-text">Skipped Duplicates ({uploadResult.skipped_duplicates.length})</p>
                  <ul className="space-y-1 text-text-secondary">
                    {uploadResult.skipped_duplicates.slice(0, MAX_UPLOAD_DETAILS).map((item, index) => (
                      <li key={`${item.url}-${index}`} className="break-all">
                        {item.url + ': ' + item.reason}
                      </li>
                    ))}
                  </ul>
                  {uploadResult.skipped_duplicates.length > MAX_UPLOAD_DETAILS && (
                    <p className="mt-1 text-xs text-text-tertiary">
                      Showing first {MAX_UPLOAD_DETAILS} entries. {uploadResult.skipped_duplicates.length - MAX_UPLOAD_DETAILS} more not shown.
                    </p>
                  )}
                </div>
              )}

              {uploadResult.failed.length > 0 && (
                <div>
                  <p className="mb-1 font-medium text-danger">Failed Entries ({uploadResult.failed.length})</p>
                  <ul className="space-y-1 text-text-secondary">
                    {uploadResult.failed.slice(0, MAX_UPLOAD_DETAILS).map((item, index) => (
                      <li key={`${item.url}-${index}`} className="break-all">
                        {(item.title || item.url || 'Unknown entry') + ': ' + item.error}
                      </li>
                    ))}
                  </ul>
                  {uploadResult.failed.length > MAX_UPLOAD_DETAILS && (
                    <p className="mt-1 text-xs text-text-tertiary">
                      Showing first {MAX_UPLOAD_DETAILS} entries. {uploadResult.failed.length - MAX_UPLOAD_DETAILS} more not shown.
                    </p>
                  )}
                </div>
              )}
            </div>
          )}

          <button
            type="submit"
            disabled={addSource.isPending || (tab === 'upload-file' ? !selectedFile : !value.trim())}
            className="inline-flex items-center gap-1.5 rounded-lg bg-primary px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-primary-dark disabled:opacity-50"
          >
            {tab === 'upload-file' ? <Upload className="h-4 w-4" /> : <Plus className="h-4 w-4" />}
            {addSource.isPending ? 'Adding...' : tab === 'upload-file' ? 'Import OPML' : 'Add Source'}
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
          {tab === 'reddit'
            ? 'Tracked Subreddits'
            : tab === 'google-news'
              ? 'Tracked Topics'
              : 'Tracked Websites'}
        </h3>

        {filteredFeeds.length === 0 ? (
          <EmptyState
            icon={tab === 'reddit' ? MessageCircle : tab === 'google-news' ? NewsIcon : Globe}
            title={`No ${tab === 'reddit' ? 'subreddits' : tab === 'google-news' ? 'topics' : 'websites'} yet`}
            description={`Add ${tab === 'reddit' ? 'a subreddit' : tab === 'google-news' ? 'a topic' : 'a website or OPML file'} to start following.`}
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
