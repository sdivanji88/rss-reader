import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  FolderTree,
  ChevronRight,
  ChevronDown,
  Folder,
  Rss,
  Star,

  Trash2,
  FolderPlus,
  Plus,
  X,
} from 'lucide-react';
import { useNavigate } from 'react-router-dom';
import { api } from '../api/client';
import type { FeedTree, Feed } from '../api/client';
import EmptyState from '../components/EmptyState';
import LoadingSpinner from '../components/LoadingSpinner';

export default function FeedsPage() {
  const [showNewFolder, setShowNewFolder] = useState(false);
  const queryClient = useQueryClient();
  const navigate = useNavigate();

  const tree = useQuery({
    queryKey: ['feed-tree'],
    queryFn: api.feedTree,
  });

  const addFavorite = useMutation({
    mutationFn: ({ type, id }: { type: string; id: number }) => api.addFavorite(type, id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['favorites'] }),
  });

  const deleteFeed = useMutation({
    mutationFn: (id: number) => api.deleteFeed(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['feed-tree'] }),
  });

  const deleteFolder = useMutation({
    mutationFn: (id: number) => api.deleteFolder(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['feed-tree'] }),
  });

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <h2 className="text-2xl font-bold text-text">Feeds</h2>
        <div className="flex gap-2">
          <button
            onClick={() => setShowNewFolder(true)}
            className="flex items-center gap-1.5 px-3 py-2 text-sm text-text-secondary hover:text-text border border-border rounded-lg transition-colors"
          >
            <FolderPlus className="w-4 h-4" />
            New Folder
          </button>
          <button
            onClick={() => navigate('/follow')}
            className="flex items-center gap-1.5 px-3 py-2 bg-primary text-white text-sm font-medium rounded-lg hover:bg-primary-dark transition-colors"
          >
            <Plus className="w-4 h-4" />
            Add Feed
          </button>
        </div>
      </div>

      {tree.isLoading && <LoadingSpinner />}

      {tree.data && tree.data.length === 0 && (
        <EmptyState
          icon={FolderTree}
          title="No feeds yet"
          description="Add some feeds to organize them into folders."
          action={{ label: 'Follow Sources', onClick: () => navigate('/follow') }}
        />
      )}

      <div className="space-y-1">
        {tree.data?.map((node, i) => (
          <TreeNode
            key={node.folder?.id ?? `root-${i}`}
            node={node}
            depth={0}
            onFavorite={(type, id) => addFavorite.mutate({ type, id })}
            onDeleteFeed={(id) => deleteFeed.mutate(id)}
            onDeleteFolder={(id) => deleteFolder.mutate(id)}
          />
        ))}
      </div>

      {showNewFolder && (
        <NewFolderModal
          onClose={() => setShowNewFolder(false)}
          onSuccess={() => {
            setShowNewFolder(false);
            queryClient.invalidateQueries({ queryKey: ['feed-tree'] });
          }}
        />
      )}
    </div>
  );
}

function TreeNode({
  node,
  depth,
  onFavorite,
  onDeleteFeed,
  onDeleteFolder,
}: {
  node: FeedTree;
  depth: number;
  onFavorite: (type: string, id: number) => void;
  onDeleteFeed: (id: number) => void;
  onDeleteFolder: (id: number) => void;
}) {
  const [expanded, setExpanded] = useState(true);
  const hasChildren = (node.children && node.children.length > 0) || (node.feeds && node.feeds.length > 0);

  if (!node.folder) {
    return (
      <>
        {node.feeds?.map((feed) => (
          <FeedItem
            key={feed.id}
            feed={feed}
            depth={depth}
            onFavorite={() => onFavorite('feed', feed.id)}
            onDelete={() => onDeleteFeed(feed.id)}
          />
        ))}
      </>
    );
  }

  return (
    <div>
      <div
        className="flex items-center gap-2 px-3 py-2 rounded-lg hover:bg-surface-hover cursor-pointer group"
        style={{ paddingLeft: `${depth * 20 + 12}px` }}
      >
        <button
          onClick={() => setExpanded(!expanded)}
          className="shrink-0 text-text-tertiary"
        >
          {hasChildren ? (
            expanded ? (
              <ChevronDown className="w-4 h-4" />
            ) : (
              <ChevronRight className="w-4 h-4" />
            )
          ) : (
            <span className="w-4" />
          )}
        </button>
        <Folder className="w-4 h-4 text-warning shrink-0" />
        <span
          className="text-sm font-medium text-text flex-1 cursor-pointer"
          onClick={() => setExpanded(!expanded)}
        >
          {node.folder.name}
        </span>
        <div className="hidden group-hover:flex items-center gap-1">
          <button
            onClick={() => onFavorite('folder', node.folder!.id)}
            className="p-1 text-text-tertiary hover:text-warning rounded"
            title="Add to favorites"
          >
            <Star className="w-3.5 h-3.5" />
          </button>
          <button
            onClick={() => onDeleteFolder(node.folder!.id)}
            className="p-1 text-text-tertiary hover:text-danger rounded"
            title="Delete folder"
          >
            <Trash2 className="w-3.5 h-3.5" />
          </button>
        </div>
      </div>

      {expanded && (
        <>
          {node.feeds?.map((feed) => (
            <FeedItem
              key={feed.id}
              feed={feed}
              depth={depth + 1}
              onFavorite={() => onFavorite('feed', feed.id)}
              onDelete={() => onDeleteFeed(feed.id)}
            />
          ))}
          {node.children?.map((child) => (
            <TreeNode
              key={child.folder?.id}
              node={child}
              depth={depth + 1}
              onFavorite={onFavorite}
              onDeleteFeed={onDeleteFeed}
              onDeleteFolder={onDeleteFolder}
            />
          ))}
        </>
      )}
    </div>
  );
}

function FeedItem({
  feed,
  depth,
  onFavorite,
  onDelete,
}: {
  feed: Feed;
  depth: number;
  onFavorite: () => void;
  onDelete: () => void;
}) {
  return (
    <div
      className="flex items-center gap-2 px-3 py-2 rounded-lg hover:bg-surface-hover group"
      style={{ paddingLeft: `${depth * 20 + 32}px` }}
    >
      <Rss className="w-3.5 h-3.5 text-primary shrink-0" />
      <span className="text-sm text-text flex-1 truncate">{feed.title}</span>
      <span className="text-xs text-text-tertiary capitalize hidden group-hover:block">
        {feed.source_type}
      </span>
      <div className="hidden group-hover:flex items-center gap-1">
        <button
          onClick={onFavorite}
          className="p-1 text-text-tertiary hover:text-warning rounded"
          title="Add to favorites"
        >
          <Star className="w-3.5 h-3.5" />
        </button>
        <button
          onClick={onDelete}
          className="p-1 text-text-tertiary hover:text-danger rounded"
          title="Delete feed"
        >
          <Trash2 className="w-3.5 h-3.5" />
        </button>
      </div>
    </div>
  );
}

function NewFolderModal({
  onClose,
  onSuccess,
}: {
  onClose: () => void;
  onSuccess: () => void;
}) {
  const [name, setName] = useState('');
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!name.trim()) return;
    setLoading(true);
    try {
      await api.createFolder({ name: name.trim() });
      onSuccess();
    } catch {
      /* ignore */
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="fixed inset-0 bg-black/40 flex items-center justify-center z-50">
      <div className="bg-surface rounded-xl shadow-xl w-full max-w-sm p-6">
        <div className="flex items-center justify-between mb-4">
          <h3 className="text-lg font-semibold text-text">New Folder</h3>
          <button onClick={onClose} className="text-text-tertiary hover:text-text">
            <X className="w-5 h-5" />
          </button>
        </div>
        <form onSubmit={handleSubmit}>
          <input
            type="text"
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="Folder name"
            autoFocus
            className="w-full px-4 py-2.5 rounded-lg border border-border bg-surface-dim text-sm focus:outline-none focus:ring-2 focus:ring-primary/30 focus:border-primary"
          />
          <div className="flex justify-end gap-2 mt-4">
            <button
              type="button"
              onClick={onClose}
              className="px-4 py-2 text-sm text-text-secondary hover:text-text"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={loading || !name.trim()}
              className="px-4 py-2 bg-primary text-white text-sm font-medium rounded-lg hover:bg-primary-dark disabled:opacity-50"
            >
              Create
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
