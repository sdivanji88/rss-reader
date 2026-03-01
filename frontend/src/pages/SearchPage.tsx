import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Search, ExternalLink } from 'lucide-react';
import { api } from '../api/client';
import EmptyState from '../components/EmptyState';
import LoadingSpinner from '../components/LoadingSpinner';

export default function SearchPage() {
  const [query, setQuery] = useState('');
  const [searchTerm, setSearchTerm] = useState('');

  const results = useQuery({
    queryKey: ['search', searchTerm],
    queryFn: () => api.search(searchTerm),
    enabled: !!searchTerm,
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (query.trim()) {
      setSearchTerm(query.trim());
    }
  };

  return (
    <div>
      <h2 className="text-2xl font-bold text-text mb-6">Search</h2>

      <form onSubmit={handleSubmit} className="mb-6">
        <div className="relative max-w-2xl">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-text-tertiary" />
          <input
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Search the web..."
            className="w-full pl-10 pr-4 py-3 rounded-lg border border-border bg-surface text-sm focus:outline-none focus:ring-2 focus:ring-primary/30 focus:border-primary"
          />
        </div>
      </form>

      {results.isLoading && <LoadingSpinner />}

      {searchTerm && results.data && results.data.length === 0 && (
        <EmptyState
          icon={Search}
          title="No results found"
          description={`No results for "${searchTerm}". Try a different query.`}
        />
      )}

      <div className="space-y-3 max-w-2xl">
        {results.data?.map((result, i) => (
          <a
            key={i}
            href={result.url}
            target="_blank"
            rel="noopener noreferrer"
            className="block bg-surface rounded-lg border border-border p-5 hover:shadow-md transition-shadow group"
          >
            <div className="flex items-start gap-2">
              <h3 className="text-base font-semibold text-text group-hover:text-primary flex-1">
                {result.title}
              </h3>
              <ExternalLink className="w-4 h-4 text-text-tertiary shrink-0 mt-0.5" />
            </div>
            <p className="mt-1.5 text-sm text-text-secondary line-clamp-2">
              {result.content}
            </p>
            <span className="mt-2 block text-xs text-text-tertiary truncate">
              {result.url}
            </span>
          </a>
        ))}
      </div>

      {!searchTerm && (
        <EmptyState
          icon={Search}
          title="Search the web"
          description="Enter a query above to search for articles and information across the web."
        />
      )}
    </div>
  );
}
