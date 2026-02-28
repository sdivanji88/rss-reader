import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Star, Trash2 } from 'lucide-react';
import { api } from '../api/client';
import EmptyState from '../components/EmptyState';
import LoadingSpinner from '../components/LoadingSpinner';

export default function FavoritesPage() {
  const queryClient = useQueryClient();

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

  const remove = useMutation({
    mutationFn: ({ entityType, entityId }: { entityType: string; entityId: number }) =>
      api.removeFavorite(entityType, entityId),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['favorites'] }),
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

  return (
    <div>
      <h2 className="text-2xl font-bold text-text mb-6">Favorites</h2>

      {favorites.isLoading && <LoadingSpinner />}

      {favorites.data && favorites.data.length === 0 && (
        <EmptyState
          icon={Star}
          title="No favorites yet"
          description="Star feeds or folders to quickly access them here."
        />
      )}

      <div className="space-y-2">
        {favorites.data?.map((fav) => (
          <div
            key={fav.id}
            className="flex items-center justify-between bg-surface rounded-lg border border-border px-5 py-3"
          >
            <div className="flex items-center gap-3">
              <Star className="w-4 h-4 text-warning fill-warning" />
              <div>
                <p className="text-sm font-medium text-text">
                  {resolvedName(fav.entity_type, fav.entity_id)}
                </p>
                <p className="text-xs text-text-tertiary capitalize">{fav.entity_type}</p>
              </div>
            </div>
            <button
              onClick={() =>
                remove.mutate({ entityType: fav.entity_type, entityId: fav.entity_id })
              }
              className="p-1.5 text-text-tertiary hover:text-danger rounded transition-colors"
            >
              <Trash2 className="w-4 h-4" />
            </button>
          </div>
        ))}
      </div>
    </div>
  );
}
