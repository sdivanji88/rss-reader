import DOMPurify from 'dompurify';
import ServiceNotice from '../components/ServiceNotice';
import { useState } from 'react';
import { useQuery, useMutation } from '@tanstack/react-query';
import { Sparkles, Send, Loader2 } from 'lucide-react';
import { api } from '../api/client';
import type { AIFeedResult } from '../api/client';
import EmptyState from '../components/EmptyState';
import LoadingSpinner from '../components/LoadingSpinner';

export default function AIFeedPage() {
  const [query, setQuery] = useState('');
  const [result, setResult] = useState<AIFeedResult | null>(null);

  const history = useQuery({
    queryKey: ['ai-feeds'],
    queryFn: api.listAIFeeds,
  });

  const generate = useMutation({
    mutationFn: (q: string) => api.createAIFeed(q),
    onSuccess: (data) => setResult(data),
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!query.trim() || generate.isPending) return;
    generate.mutate(query.trim());
  };

  return (
    <div>
      <h2 className="text-2xl font-bold text-text mb-1">AI Feed</h2>
      <p className="mb-6 text-sm text-text-secondary">
        Ask for a briefing and get a concise summary with source links.
      </p>

      <form onSubmit={handleSubmit} className="mb-8">
        <div className="flex gap-2">
          <div className="relative flex-1">
            <Sparkles className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-text-tertiary" />
            <input
              type="text"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="Ask a topic to generate a daily brief, e.g. open source llm updates"
              className="w-full pl-10 pr-4 py-3 rounded-lg border border-border bg-surface text-sm focus:outline-none focus:ring-2 focus:ring-primary/30 focus:border-primary"
            />
          </div>
          <button
            type="submit"
            disabled={generate.isPending || !query.trim()}
            className="px-5 py-3 bg-primary text-white text-sm font-medium rounded-lg hover:bg-primary-dark transition-colors disabled:opacity-50 flex items-center gap-2"
          >
            {generate.isPending ? (
              <Loader2 className="w-4 h-4 animate-spin" />
            ) : (
              <Send className="w-4 h-4" />
            )}
            Generate Brief
          </button>
        </div>
        {generate.isError && <ServiceNotice />}
      </form>

      {generate.isPending && (
        <div className="text-center py-8">
          <LoadingSpinner />
          <p className="text-sm text-text-secondary mt-2">Researching and summarizing...</p>
        </div>
      )}

      {result && (
        <div className="bg-surface rounded-xl border border-border p-6 mb-8">
          <div className="prose prose-sm max-w-none">
            <div
              dangerouslySetInnerHTML={{
                __html: DOMPurify.sanitize(markdownToHtml(result.summary), {
                  ALLOWED_TAGS: ['h1', 'h2', 'h3', 'strong', 'a', 'li', 'br'],
                  ALLOWED_ATTR: ['href', 'class', 'target', 'rel'],
                  ALLOWED_URI_REGEXP: /^https?:\/\//i,
                }),
              }}
            />
          </div>
          {result.sources.length > 0 && (
            <div className="mt-6 border-t border-border pt-4">
              <h4 className="mb-3 text-sm font-semibold text-text">Sources</h4>
              <div className="space-y-2">
                {result.sources.map((s, i) => (
                  <a
                    key={i}
                    href={s.url}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="block rounded-lg border border-border px-3 py-2 text-sm text-text-secondary transition-colors hover:border-primary hover:text-primary"
                  >
                    <p className="truncate font-medium">{s.title || s.url}</p>
                    {s.title && <p className="truncate text-xs text-text-tertiary">{s.url}</p>}
                  </a>
                ))}
              </div>
            </div>
          )}
        </div>
      )}

      {!result && !generate.isPending && (
        <>
          {history.isLoading && <LoadingSpinner />}
          {history.data && history.data.length === 0 && (
            <EmptyState
              icon={Sparkles}
              title="Create your first AI Feed"
              description="Enter a topic above and our AI will research and summarize the latest information for you."
            />
          )}
          {history.data && history.data.length > 0 && (
            <div>
              <h3 className="text-sm font-semibold text-text-secondary mb-3">Previous Queries</h3>
              <div className="space-y-2">
                {history.data.map((af) => (
                  <button
                    key={af.id}
                    onClick={() => {
                      setQuery(af.query);
                      try {
                        const parsed = JSON.parse(af.result);
                        setResult(parsed);
                      } catch {
                        /* ignore parse errors from older results */
                      }
                    }}
                    className="w-full text-left bg-surface rounded-lg border border-border px-5 py-3 hover:shadow-sm transition-shadow"
                  >
                    <p className="text-sm font-medium text-text">{af.query}</p>
                    <p className="text-xs text-text-tertiary mt-1">
                      {new Date(af.created_at).toLocaleDateString()}
                    </p>
                  </button>
                ))}
              </div>
            </div>
          )}
        </>
      )}
    </div>
  );
}

/** Minimal markdown → HTML for display. Handles headers, bold, links, and lists. */
function markdownToHtml(md: string): string {
  return md
    .replace(/^### (.+)$/gm, '<h3 class="text-base font-semibold mt-4 mb-2">$1</h3>')
    .replace(/^## (.+)$/gm, '<h2 class="text-lg font-bold mt-5 mb-2">$1</h2>')
    .replace(/^# (.+)$/gm, '<h1 class="text-xl font-bold mt-6 mb-3">$1</h1>')
    .replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>')
    .replace(/\[([^\]]+)\]\(([^)]+)\)/g, '<a href="$2" target="_blank" rel="noopener noreferrer" class="text-primary hover:underline">$1</a>')
    .replace(/^- (.+)$/gm, '<li class="ml-4 list-disc text-text-secondary">$1</li>')
    .replace(/\n{2,}/g, '<br/><br/>')
    .replace(/\n/g, '<br/>');
}
