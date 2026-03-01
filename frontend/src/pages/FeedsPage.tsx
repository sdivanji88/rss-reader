import { useEffect, useMemo, useRef, useState } from 'react';
import type { ComponentType } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { format, isToday } from 'date-fns';
import {
  BookmarkPlus,
  Check,
  ChevronDown,
  ChevronRight,
  EyeOff,
  ExternalLink,
  Folder,
  FolderPlus,
  FolderTree,
  Hash,
  MoreHorizontal,
  Plus,
  Sparkles,
  Star,
  StarOff,
  Trash2,
  X,
} from 'lucide-react';
import { useNavigate } from 'react-router-dom';
import { api } from '../api/client';
import type { Article, Feed, FeedTree } from '../api/client';
import EmptyState from '../components/EmptyState';
import LoadingSpinner from '../components/LoadingSpinner';

export default function FeedsPage() {
  const [showNewFolder, setShowNewFolder] = useState(false);
  const [openMenu, setOpenMenu] = useState<string | null>(null);
  const [selectedFeed, setSelectedFeed] = useState<Feed | null>(null);
  const [selectedFolder, setSelectedFolder] = useState<{
    id: number;
    name: string;
    folderIds: number[];
  } | null>(null);
  const [hiddenArticleIds, setHiddenArticleIds] = useState<number[]>([]);
  const queryClient = useQueryClient();
  const navigate = useNavigate();

  const tree = useQuery({
    queryKey: ['feed-tree'],
    queryFn: api.feedTree,
  });
  const allFeeds = useQuery({
    queryKey: ['feeds'],
    queryFn: api.listFeeds,
  });
  const folders = useQuery({
    queryKey: ['folders'],
    queryFn: api.listFolders,
  });

  const favorites = useQuery({
    queryKey: ['favorites'],
    queryFn: api.listFavorites,
  });
  const recentlyRead = useQuery({
    queryKey: ['recently-read'],
    queryFn: api.listRecentlyRead,
  });
  const selectedFeedArticles = useQuery({
    queryKey: ['feed-articles', selectedFeed?.id],
    queryFn: () => api.listArticles(selectedFeed!.id, 100, 0),
    enabled: !!selectedFeed,
  });

  const addFavorite = useMutation({
    mutationFn: ({ type, id }: { type: string; id: number }) => api.addFavorite(type, id),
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

  const deleteFeed = useMutation({
    mutationFn: (id: number) => api.deleteFeed(id),
    onSuccess: (_, deletedId) => {
      queryClient.invalidateQueries({ queryKey: ['feed-tree'] });
      setSelectedFeed((current) => (current?.id === deletedId ? null : current));
    },
  });

  const deleteFolder = useMutation({
    mutationFn: (id: number) => api.deleteFolder(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['feed-tree'] }),
  });
  const moveFeed = useMutation({
    mutationFn: ({ feedId, folderId }: { feedId: number; folderId: number | null }) =>
      api.updateFeed(feedId, { folder_id: folderId }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['feed-tree'] });
      queryClient.invalidateQueries({ queryKey: ['feeds'] });
    },
  });
  const createFolder = useMutation({
    mutationFn: (name: string) => api.createFolder({ name }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['folders'] }),
  });
  const createAIFeed = useMutation({
    mutationFn: (query: string) => api.createAIFeed(query),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['ai-feeds'] }),
  });

  const favoriteKeys = useMemo(
    () => new Set((favorites.data ?? []).map((fav) => `${fav.entity_type}:${fav.entity_id}`)),
    [favorites.data],
  );
  const totalTopicCount = useMemo(
    () => (tree.data ?? []).reduce((sum, node) => sum + countTopics(node), 0),
    [tree.data],
  );
  const unreadByDate = useMemo(() => {
    const readIds = new Set((recentlyRead.data ?? []).map((item) => item.article_id));
    const hiddenIds = new Set(hiddenArticleIds);
    const unreadArticles = (selectedFeedArticles.data ?? []).filter(
      (article) => !readIds.has(article.id) && !hiddenIds.has(article.id),
    );
    return groupArticlesByDate(unreadArticles);
  }, [selectedFeedArticles.data, recentlyRead.data, hiddenArticleIds]);
  const selectedFolderFeeds = useMemo(() => {
    if (!selectedFolder) return [];
    const allowedFolderIds = new Set(selectedFolder.folderIds);
    return (allFeeds.data ?? []).filter(
      (feed) => feed.folder_id !== null && allowedFolderIds.has(feed.folder_id),
    );
  }, [allFeeds.data, selectedFolder]);

  // API does not currently expose unread counts at folder/feed level.
  const totalUnreadCount = 0;

  return (
    <div className="space-y-4">
      <div>
        <h2 className="text-2xl font-bold text-text">Feeds</h2>
        <p className="mt-1 text-sm text-text-secondary">
          Organize your sources by folder and quickly scan unread updates.
        </p>
      </div>

      <section className="rounded-xl border border-border bg-surface">
        <div className="flex items-center justify-between border-b border-border px-4 py-3">
          <div className="flex items-center gap-2 text-sm font-semibold text-text">
            <FolderTree className="h-4 w-4 text-primary" />
            <span>All Feeds</span>
            <span className="rounded bg-surface-hover px-2 py-0.5 text-xs font-medium text-text-secondary">
              {totalTopicCount} topics
            </span>
          </div>
          <span className="text-sm font-semibold text-text-secondary">{totalUnreadCount}</span>
        </div>

        <div className="border-b border-border px-4 py-2.5">
          <div className="flex flex-wrap items-center gap-2">
            <button
              onClick={() => navigate('/follow')}
              className="rounded-md border border-border px-3 py-1.5 text-sm text-text-secondary transition-colors hover:border-primary hover:text-primary"
            >
              Follow Sources
            </button>
            <button
              onClick={() => setShowNewFolder(true)}
              className="inline-flex items-center gap-1 rounded-md border border-border px-3 py-1.5 text-sm text-text-secondary transition-colors hover:border-primary hover:text-primary"
            >
              <FolderPlus className="h-4 w-4" />
              New Folder
            </button>
          </div>
        </div>

        {tree.isLoading && <LoadingSpinner />}

        {tree.data && tree.data.length === 0 && (
          <div className="p-4">
            <EmptyState
              icon={FolderTree}
              title="No feeds yet"
              description="Add some feeds to organize them into folders."
              action={{ label: 'Follow Sources', onClick: () => navigate('/follow') }}
            />
          </div>
        )}

        <div className="py-1">
          {tree.data?.map((node, i) => (
            <TreeNode
              key={node.folder?.id ?? `root-${i}`}
              node={node}
              depth={0}
              favoriteKeys={favoriteKeys}
              openMenu={openMenu}
              setOpenMenu={setOpenMenu}
              onFavorite={(type, id) => addFavorite.mutate({ type, id })}
              onDeleteFeed={(id) => deleteFeed.mutate(id)}
              onDeleteFolder={(id) => deleteFolder.mutate(id)}
              onSelectFeed={(feed) => setSelectedFeed(feed)}
              selectedFeedId={selectedFeed?.id ?? null}
              onSelectFolder={(folder) => {
                setSelectedFolder(folder);
                if (
                  selectedFeed &&
                  (selectedFeed.folder_id === null || !folder.folderIds.includes(selectedFeed.folder_id))
                ) {
                  setSelectedFeed(null);
                }
              }}
              folders={folders.data ?? []}
              onMoveFeed={(feedId, folderId) => moveFeed.mutateAsync({ feedId, folderId })}
              onCreateFolder={(name) => createFolder.mutateAsync(name).then((folder) => folder.id)}
              onCreateAIFeed={(query) => createAIFeed.mutate(query)}
            />
          ))}
        </div>
      </section>

      {selectedFolder && (
        <section className="rounded-xl border border-border bg-surface p-4">
          <div className="mb-3 flex items-center justify-between">
            <div>
              <h3 className="text-base font-semibold text-text">{selectedFolder.name}</h3>
              <p className="text-xs text-text-secondary">Feeds in this folder</p>
            </div>
            <button
              onClick={() => setSelectedFolder(null)}
              className="rounded p-1 text-text-tertiary transition-colors hover:bg-surface-hover hover:text-text"
              aria-label="Close folder feeds panel"
            >
              <X className="h-4 w-4" />
            </button>
          </div>

          {selectedFolderFeeds.length === 0 ? (
            <p className="text-sm text-text-tertiary">No feeds in this folder yet.</p>
          ) : (
            <div className="space-y-2">
              {selectedFolderFeeds.map((feed) => (
                <div
                  key={feed.id}
                  className={`flex w-full items-center justify-between rounded-lg border px-3 py-2 text-left transition-colors ${
                    selectedFeed?.id === feed.id
                      ? 'border-primary bg-primary/5'
                      : 'border-border hover:border-primary'
                  }`}
                >
                  <a
                    href={sourceHomeURL(feed)}
                    target="_blank"
                    rel="noopener noreferrer"
                    onClick={() => setSelectedFeed(feed)}
                    className="min-w-0 flex flex-1 items-center gap-1 truncate text-sm font-medium text-text hover:text-primary"
                    title="Open source website in new tab"
                  >
                    <span className="truncate">{feed.title}</span>
                    <ExternalLink className="h-3 w-3 shrink-0 text-text-tertiary" />
                  </a>
                  <div className="ml-3 flex items-center gap-2">
                    <span className="text-xs text-text-tertiary capitalize">{feed.source_type}</span>
                    <button
                      type="button"
                      onClick={() => setSelectedFeed(feed)}
                      className="rounded px-2 py-1 text-xs font-medium text-text-tertiary transition-colors hover:bg-surface-hover hover:text-text"
                      title="Show unread articles"
                      aria-label="Show unread articles"
                    >
                      View
                    </button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </section>
      )}

      {selectedFeed && (
        <section className="rounded-xl border border-border bg-surface p-4">
          <div className="mb-3 flex items-center justify-between">
            <div>
              <h3 className="text-base font-semibold text-text">{selectedFeed.title}</h3>
              <p className="text-xs text-text-secondary">
                Unread articles grouped by published date
              </p>
            </div>
            <button
              onClick={() => setSelectedFeed(null)}
              className="rounded p-1 text-text-tertiary transition-colors hover:bg-surface-hover hover:text-text"
              aria-label="Close unread articles panel"
            >
              <X className="h-4 w-4" />
            </button>
          </div>

          {selectedFeedArticles.isLoading || recentlyRead.isLoading ? (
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

function countTopics(node: FeedTree): number {
  const nestedCount = (node.children ?? []).reduce((sum, child) => sum + countTopics(child), 0);
  return (node.feeds?.length ?? 0) + nestedCount;
}

function TreeNode({
  node,
  depth,
  favoriteKeys,
  openMenu,
  setOpenMenu,
  onFavorite,
  onDeleteFeed,
  onDeleteFolder,
  onSelectFeed,
  selectedFeedId,
  onSelectFolder,
  folders,
  onMoveFeed,
  onCreateFolder,
  onCreateAIFeed,
}: {
  node: FeedTree;
  depth: number;
  favoriteKeys: Set<string>;
  openMenu: string | null;
  setOpenMenu: (id: string | null) => void;
  onFavorite: (type: string, id: number) => void;
  onDeleteFeed: (id: number) => void;
  onDeleteFolder: (id: number) => void;
  onSelectFeed: (feed: Feed) => void;
  selectedFeedId: number | null;
  onSelectFolder: (folder: { id: number; name: string; folderIds: number[] }) => void;
  folders: Array<{ id: number; name: string }>;
  onMoveFeed: (feedId: number, folderId: number | null) => Promise<unknown>;
  onCreateFolder: (name: string) => Promise<number>;
  onCreateAIFeed: (query: string) => void;
}) {
  const [expanded, setExpanded] = useState(true);
  const hasChildren = (node.children && node.children.length > 0) || (node.feeds && node.feeds.length > 0);
  const topicCount = countTopics(node);

  if (!node.folder) {
    return (
      <>
        {node.feeds?.map((feed) => (
          <FeedItem
            key={feed.id}
            feed={feed}
            depth={depth}
            isFavorite={favoriteKeys.has(`feed:${feed.id}`)}
            openMenu={openMenu}
            setOpenMenu={setOpenMenu}
            onFavorite={() => onFavorite('feed', feed.id)}
            onDelete={() => onDeleteFeed(feed.id)}
            onSelect={() => onSelectFeed(feed)}
            isSelected={selectedFeedId === feed.id}
            folders={folders}
            onMoveFeed={onMoveFeed}
            onCreateFolder={onCreateFolder}
            onCreateAIFeed={() => onCreateAIFeed(feed.title)}
          />
        ))}
      </>
    );
  }

  const folderMenuId = `folder:${node.folder.id}`;
  const folderIds = collectFolderIds(node);

  return (
    <div>
      <div
        className="group flex items-center gap-2 px-3 py-2 hover:bg-surface-hover"
        style={{ paddingLeft: `${depth * 16 + 12}px` }}
      >
        <button
          onClick={() => setExpanded(!expanded)}
          className="shrink-0 text-text-tertiary"
          aria-label={expanded ? 'Collapse folder' : 'Expand folder'}
        >
          {hasChildren ? (
            expanded ? (
              <ChevronDown className="h-4 w-4" />
            ) : (
              <ChevronRight className="h-4 w-4" />
            )
          ) : (
            <span className="inline-block h-4 w-4" />
          )}
        </button>
        <Folder className="h-4 w-4 shrink-0 text-warning" />
        <button
          onClick={() => {
            setExpanded(true);
            onSelectFolder({
              id: node.folder!.id,
              name: node.folder!.name,
              folderIds,
            });
          }}
          className="truncate text-left text-sm font-medium text-text transition-colors hover:text-primary"
        >
          {node.folder.name}
        </button>
        <span className="ml-2 rounded bg-surface-hover px-1.5 py-0.5 text-xs text-text-secondary">
          {topicCount}
        </span>
        <span className="ml-auto text-sm font-semibold text-text-secondary">0</span>
        <OverflowMenu
          menuId={folderMenuId}
          openMenu={openMenu}
          setOpenMenu={setOpenMenu}
          actions={[
            {
              label: favoriteKeys.has(folderMenuId) ? 'Favorited' : 'Add to favorites',
              icon: favoriteKeys.has(folderMenuId) ? StarOff : Star,
              onClick: () => onFavorite('folder', node.folder!.id),
            },
            {
              label: 'Delete folder',
              icon: Trash2,
              destructive: true,
              onClick: () => onDeleteFolder(node.folder!.id),
            },
            {
              label: 'Create AI feed',
              icon: Sparkles,
              onClick: () => onCreateAIFeed(node.folder!.name),
            },
          ]}
        />
      </div>

      {expanded && (
        <>
          {node.feeds?.map((feed) => (
            <FeedItem
              key={feed.id}
              feed={feed}
              depth={depth + 1}
              isFavorite={favoriteKeys.has(`feed:${feed.id}`)}
              openMenu={openMenu}
              setOpenMenu={setOpenMenu}
              onFavorite={() => onFavorite('feed', feed.id)}
              onDelete={() => onDeleteFeed(feed.id)}
              onSelect={() => onSelectFeed(feed)}
              isSelected={selectedFeedId === feed.id}
              folders={folders}
              onMoveFeed={onMoveFeed}
              onCreateFolder={onCreateFolder}
              onCreateAIFeed={() => onCreateAIFeed(feed.title)}
            />
          ))}
          {node.children?.map((child) => (
            <TreeNode
              key={child.folder?.id}
              node={child}
              depth={depth + 1}
              favoriteKeys={favoriteKeys}
              openMenu={openMenu}
              setOpenMenu={setOpenMenu}
              onFavorite={onFavorite}
              onDeleteFeed={onDeleteFeed}
              onDeleteFolder={onDeleteFolder}
              onSelectFeed={onSelectFeed}
              selectedFeedId={selectedFeedId}
              onSelectFolder={onSelectFolder}
              folders={folders}
              onMoveFeed={onMoveFeed}
              onCreateFolder={onCreateFolder}
              onCreateAIFeed={onCreateAIFeed}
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
  isFavorite,
  openMenu,
  setOpenMenu,
  onFavorite,
  onDelete,
  onSelect,
  isSelected,
  folders,
  onMoveFeed,
  onCreateFolder,
  onCreateAIFeed,
}: {
  feed: Feed;
  depth: number;
  isFavorite: boolean;
  openMenu: string | null;
  setOpenMenu: (id: string | null) => void;
  onFavorite: () => void;
  onDelete: () => void;
  onSelect: () => void;
  isSelected: boolean;
  folders: Array<{ id: number; name: string }>;
  onMoveFeed: (feedId: number, folderId: number | null) => Promise<unknown>;
  onCreateFolder: (name: string) => Promise<number>;
  onCreateAIFeed: () => void;
}) {
  const feedMenuId = `feed:${feed.id}`;

  return (
    <div
      className="group flex items-center gap-2 px-3 py-2 hover:bg-surface-hover"
      style={{ paddingLeft: `${depth * 16 + 36}px` }}
    >
      <Hash className="h-3.5 w-3.5 shrink-0 text-primary" />
      <a
        href={sourceHomeURL(feed)}
        target="_blank"
        rel="noopener noreferrer"
        onClick={onSelect}
        className={`flex items-center gap-1 truncate text-left text-sm transition-colors ${
          isSelected ? 'font-semibold text-primary' : 'text-text hover:text-primary'
        }`}
        title="Open source website in new tab"
      >
        <span className="truncate">{feed.title}</span>
        <ExternalLink className="h-3 w-3 shrink-0 text-text-tertiary" />
      </a>
      {isFavorite && (
        <Star className="h-3.5 w-3.5 shrink-0 fill-warning text-warning" aria-label="Favorited" />
      )}
      <button
        type="button"
        onClick={onSelect}
        className="ml-auto rounded px-2 py-1 text-xs font-medium text-text-tertiary transition-colors hover:bg-surface-hover hover:text-text"
        title="Show unread articles"
        aria-label="Show unread articles"
      >
        View
      </button>
      <span className="text-sm font-semibold text-text-secondary">0</span>
      <FeedOverflowMenu
        menuId={feedMenuId}
        openMenu={openMenu}
        setOpenMenu={setOpenMenu}
        feed={feed}
        isFavorite={isFavorite}
        onFavorite={onFavorite}
        onDelete={onDelete}
        folders={folders}
        onMoveFeed={onMoveFeed}
        onCreateFolder={onCreateFolder}
        onCreateAIFeed={onCreateAIFeed}
      />
    </div>
  );
}

function FeedOverflowMenu({
  menuId,
  openMenu,
  setOpenMenu,
  feed,
  isFavorite,
  onFavorite,
  onDelete,
  folders,
  onMoveFeed,
  onCreateFolder,
  onCreateAIFeed,
}: {
  menuId: string;
  openMenu: string | null;
  setOpenMenu: (id: string | null) => void;
  feed: Feed;
  isFavorite: boolean;
  onFavorite: () => void;
  onDelete: () => void;
  folders: Array<{ id: number; name: string }>;
  onMoveFeed: (feedId: number, folderId: number | null) => Promise<unknown>;
  onCreateFolder: (name: string) => Promise<number>;
  onCreateAIFeed: () => void;
}) {
  const isOpen = openMenu === menuId;
  const [openUpward, setOpenUpward] = useState(false);
  const [view, setView] = useState<'main' | 'move'>('main');
  const [newFolderName, setNewFolderName] = useState('');
  const [working, setWorking] = useState(false);
  const rootRef = useRef<HTMLDivElement | null>(null);
  const buttonRef = useRef<HTMLButtonElement | null>(null);
  const menuRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    if (!isOpen) {
      setView('main');
      setNewFolderName('');
      return;
    }

    const updatePlacement = () => {
      if (!buttonRef.current || !menuRef.current) return;
      const buttonRect = buttonRef.current.getBoundingClientRect();
      const menuHeight = menuRef.current.offsetHeight;
      const spaceBelow = window.innerHeight - buttonRect.bottom;
      const spaceAbove = buttonRect.top;
      setOpenUpward(spaceBelow < menuHeight + 8 && spaceAbove > spaceBelow);
    };

    const rafId = window.requestAnimationFrame(updatePlacement);
    window.addEventListener('resize', updatePlacement);
    window.addEventListener('scroll', updatePlacement, true);

    return () => {
      window.cancelAnimationFrame(rafId);
      window.removeEventListener('resize', updatePlacement);
      window.removeEventListener('scroll', updatePlacement, true);
    };
  }, [isOpen, view, folders.length]);

  useEffect(() => {
    if (!isOpen) return;

    const handleClickOutside = (event: MouseEvent) => {
      if (!rootRef.current) return;
      const target = event.target as Node;
      if (!rootRef.current.contains(target)) setOpenMenu(null);
    };
    const handleEscape = (event: KeyboardEvent) => {
      if (event.key === 'Escape') setOpenMenu(null);
    };

    document.addEventListener('mousedown', handleClickOutside);
    document.addEventListener('keydown', handleEscape);
    return () => {
      document.removeEventListener('mousedown', handleClickOutside);
      document.removeEventListener('keydown', handleEscape);
    };
  }, [isOpen, setOpenMenu]);

  return (
    <div ref={rootRef} className="relative">
      <button
        ref={buttonRef}
        onClick={() => setOpenMenu(isOpen ? null : menuId)}
        className="rounded p-1 text-text-tertiary transition-colors hover:bg-surface-hover hover:text-text"
        aria-label="Open row actions"
      >
        <MoreHorizontal className="h-4 w-4" />
      </button>
      {isOpen && (
        <div
          ref={menuRef}
          className={`absolute right-0 z-20 min-w-52 max-h-80 overflow-y-auto rounded-lg border border-border bg-surface py-1 shadow-lg ${
            openUpward ? 'bottom-[calc(100%+4px)]' : 'top-[calc(100%+4px)]'
          }`}
        >
          {view === 'main' ? (
            <>
              <button
                onClick={() => {
                  onFavorite();
                  setOpenMenu(null);
                }}
                className="flex w-full items-center gap-2 px-3 py-2 text-left text-sm text-text-secondary transition-colors hover:bg-surface-hover hover:text-text"
              >
                {isFavorite ? <StarOff className="h-3.5 w-3.5" /> : <Star className="h-3.5 w-3.5" />}
                {isFavorite ? 'Favorited' : 'Add to favorites'}
              </button>
              <button
                onClick={() => setView('move')}
                className="flex w-full items-center gap-2 px-3 py-2 text-left text-sm text-text-secondary transition-colors hover:bg-surface-hover hover:text-text"
              >
                <Folder className="h-3.5 w-3.5" />
                Move to
              </button>
              <button
                onClick={() => {
                  onCreateAIFeed();
                  setOpenMenu(null);
                }}
                className="flex w-full items-center gap-2 px-3 py-2 text-left text-sm text-text-secondary transition-colors hover:bg-surface-hover hover:text-text"
              >
                <Sparkles className="h-3.5 w-3.5" />
                Create AI feed
              </button>
              <button
                onClick={() => {
                  onDelete();
                  setOpenMenu(null);
                }}
                className="flex w-full items-center gap-2 px-3 py-2 text-left text-sm text-danger transition-colors hover:bg-red-50"
              >
                <Trash2 className="h-3.5 w-3.5" />
                Delete feed
              </button>
            </>
          ) : (
            <div className="px-2 py-1">
              <button
                onClick={() => setView('main')}
                className="mb-1 rounded px-2 py-1 text-xs text-text-tertiary transition-colors hover:bg-surface-hover hover:text-text"
              >
                ← Back
              </button>
              <div className="mb-1 px-2 text-xs font-semibold uppercase tracking-wide text-text-secondary">
                Move to folder
              </div>
              <button
                disabled={working || feed.folder_id === null}
                onClick={async () => {
                  setWorking(true);
                  try {
                    await onMoveFeed(feed.id, null);
                    setOpenMenu(null);
                  } finally {
                    setWorking(false);
                  }
                }}
                className="flex w-full items-center justify-between rounded px-2 py-1.5 text-left text-sm text-text-secondary transition-colors hover:bg-surface-hover hover:text-text disabled:opacity-50"
              >
                <span>No folder</span>
                {feed.folder_id === null && <span className="text-xs text-text-tertiary">Current</span>}
              </button>
              {folders.map((folder) => (
                <button
                  key={folder.id}
                  disabled={working || feed.folder_id === folder.id}
                  onClick={async () => {
                    setWorking(true);
                    try {
                      await onMoveFeed(feed.id, folder.id);
                      setOpenMenu(null);
                    } finally {
                      setWorking(false);
                    }
                  }}
                  className="flex w-full items-center justify-between rounded px-2 py-1.5 text-left text-sm text-text-secondary transition-colors hover:bg-surface-hover hover:text-text disabled:opacity-50"
                >
                  <span className="truncate">{folder.name}</span>
                  {feed.folder_id === folder.id && <span className="text-xs text-text-tertiary">Current</span>}
                </button>
              ))}
              <div className="mt-2 border-t border-border pt-2">
                <div className="flex items-center gap-1">
                  <input
                    type="text"
                    value={newFolderName}
                    onChange={(e) => setNewFolderName(e.target.value)}
                    placeholder="New folder"
                    className="flex-1 rounded border border-border bg-surface-dim px-2 py-1 text-xs focus:border-primary focus:outline-none"
                  />
                  <button
                    disabled={working || !newFolderName.trim()}
                    onClick={async () => {
                      const name = newFolderName.trim();
                      if (!name) return;
                      setWorking(true);
                      try {
                        const folderId = await onCreateFolder(name);
                        await onMoveFeed(feed.id, folderId);
                        setOpenMenu(null);
                      } finally {
                        setWorking(false);
                      }
                    }}
                    className="inline-flex items-center gap-1 rounded border border-border px-2 py-1 text-xs text-text-secondary transition-colors hover:border-primary hover:text-primary disabled:opacity-50"
                  >
                    <Plus className="h-3 w-3" />
                    New
                  </button>
                </div>
              </div>
            </div>
          )}
        </div>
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

function collectFolderIds(node: FeedTree): number[] {
  const ids: number[] = [];
  if (node.folder?.id) ids.push(node.folder.id);
  for (const child of node.children ?? []) {
    ids.push(...collectFolderIds(child));
  }
  return ids;
}

function OverflowMenu({
  menuId,
  openMenu,
  setOpenMenu,
  actions,
}: {
  menuId: string;
  openMenu: string | null;
  setOpenMenu: (id: string | null) => void;
  actions: Array<{
    label: string;
    icon: ComponentType<{ className?: string }>;
    onClick: () => void;
    destructive?: boolean;
  }>;
}) {
  const isOpen = openMenu === menuId;
  const [openUpward, setOpenUpward] = useState(false);
  const rootRef = useRef<HTMLDivElement | null>(null);
  const buttonRef = useRef<HTMLButtonElement | null>(null);
  const menuRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    if (!isOpen) return;

    const updatePlacement = () => {
      if (!buttonRef.current || !menuRef.current) return;
      const buttonRect = buttonRef.current.getBoundingClientRect();
      const menuHeight = menuRef.current.offsetHeight;
      const spaceBelow = window.innerHeight - buttonRect.bottom;
      const spaceAbove = buttonRect.top;

      // Open upward when below space is too tight and above has more room.
      setOpenUpward(spaceBelow < menuHeight + 8 && spaceAbove > spaceBelow);
    };

    const rafId = window.requestAnimationFrame(updatePlacement);
    window.addEventListener('resize', updatePlacement);
    window.addEventListener('scroll', updatePlacement, true);

    return () => {
      window.cancelAnimationFrame(rafId);
      window.removeEventListener('resize', updatePlacement);
      window.removeEventListener('scroll', updatePlacement, true);
    };
  }, [isOpen, actions.length]);

  useEffect(() => {
    if (!isOpen) return;

    const handleClickOutside = (event: MouseEvent) => {
      if (!rootRef.current) return;
      const target = event.target as Node;
      if (!rootRef.current.contains(target)) {
        setOpenMenu(null);
      }
    };

    const handleEscape = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setOpenMenu(null);
      }
    };

    document.addEventListener('mousedown', handleClickOutside);
    document.addEventListener('keydown', handleEscape);

    return () => {
      document.removeEventListener('mousedown', handleClickOutside);
      document.removeEventListener('keydown', handleEscape);
    };
  }, [isOpen, setOpenMenu]);

  return (
    <div ref={rootRef} className="relative">
      <button
        ref={buttonRef}
        onClick={() => setOpenMenu(isOpen ? null : menuId)}
        className="rounded p-1 text-text-tertiary transition-colors hover:bg-surface-hover hover:text-text"
        aria-label="Open row actions"
      >
        <MoreHorizontal className="h-4 w-4" />
      </button>
      {isOpen && (
        <div
          ref={menuRef}
          className={`absolute right-0 z-20 min-w-44 max-h-72 overflow-y-auto rounded-lg border border-border bg-surface py-1 shadow-lg ${
            openUpward ? 'bottom-[calc(100%+4px)]' : 'top-[calc(100%+4px)]'
          }`}
        >
          {actions.map((action) => (
            <button
              key={action.label}
              onClick={() => {
                action.onClick();
                setOpenMenu(null);
              }}
              className={`flex w-full items-center gap-2 px-3 py-2 text-left text-sm transition-colors ${
                action.destructive
                  ? 'text-danger hover:bg-red-50'
                  : 'text-text-secondary hover:bg-surface-hover hover:text-text'
              }`}
            >
              <action.icon className="h-3.5 w-3.5" />
              {action.label}
            </button>
          ))}
        </div>
      )}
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
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40">
      <div className="w-full max-w-sm rounded-xl bg-surface p-6 shadow-xl">
        <div className="mb-4 flex items-center justify-between">
          <h3 className="text-lg font-semibold text-text">New Folder</h3>
          <button onClick={onClose} className="text-text-tertiary transition-colors hover:text-text">
            <X className="h-5 w-5" />
          </button>
        </div>
        <form onSubmit={handleSubmit}>
          <input
            type="text"
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="Folder name"
            autoFocus
            className="w-full rounded-lg border border-border bg-surface-dim px-4 py-2.5 text-sm focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/30"
          />
          <div className="mt-4 flex justify-end gap-2">
            <button
              type="button"
              onClick={onClose}
              className="px-4 py-2 text-sm text-text-secondary transition-colors hover:text-text"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={loading || !name.trim()}
              className="rounded-lg bg-primary px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-primary-dark disabled:opacity-50"
            >
              Create
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}

function sourceHomeURL(feed: Feed): string {
  if (feed.source_type !== 'website') return feed.url;
  try {
    const parsed = new URL(feed.url);
    if (parsed.protocol === 'http:' || parsed.protocol === 'https:') {
      return `${parsed.protocol}//${parsed.host}`;
    }
  } catch {
    // fall through to raw URL when parsing fails
  }
  return feed.url;
}
