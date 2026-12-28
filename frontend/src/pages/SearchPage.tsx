import ServiceNotice from '../components/ServiceNotice';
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
      <h2 className="text-2xl font-bold text-text mb-1">Search</h2>
      <p className="mb-6 text-sm text-text-secondary">
        Search the web and open full articles from trusted sources.
      </p>

      <form onSubmit={handleSubmit} className="mb-6">
        <div className="flex max-w-2xl gap-2">
          <div className="relative flex-1">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-text-tertiary" />
            <input
              type="text"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="Search the web..."
              className="w-full pl-10 pr-4 py-3 rounded-lg border border-border bg-surface text-sm focus:outline-none focus:ring-2 focus:ring-primary/30 focus:border-primary"
            />
          </div>
          <button
            type="submit"
            disabled={!query.trim()}
            className="rounded-lg bg-primary px-5 py-3 text-sm font-medium text-white transition-colors hover:bg-primary-dark disabled:opacity-50"
          >
            Search
          </button>
        </div>
      </form>

      {results.isLoading && <LoadingSpinner />}
      {results.isError && <ServiceNotice />}

      {searchTerm && results.data && (
        <p className="mb-4 text-sm text-text-secondary">
          Found {results.data.length} results for "{searchTerm}".
        </p>
      )}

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
            <div className="mt-2 flex items-center justify-between gap-2 text-xs text-text-tertiary">
              <span className="truncate">{result.url}</span>
              <span>Score {result.score.toFixed(2)}</span>
            </div>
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
