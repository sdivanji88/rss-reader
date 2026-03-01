import { formatDistanceToNow } from 'date-fns';
import { BookmarkPlus, Check, ExternalLink } from 'lucide-react';
import type { Article } from '../api/client';

interface Props {
  article: Article;
  onReadLater?: (id: number) => void;
  onRead?: (id: number) => void;
}

export default function ArticleCard({ article, onReadLater, onRead }: Props) {
  const timeAgo = article.published_at
    ? formatDistanceToNow(new Date(article.published_at), { addSuffix: true })
    : '';

  const plainContent = article.content
    ?.replace(/<[^>]*>/g, '')
    .slice(0, 200);

  return (
    <article className="rounded-xl border border-border bg-surface p-4 transition-shadow hover:shadow-sm">
      <div className="flex gap-4">
        {article.image_url ? (
          <img
            src={article.image_url}
            alt=""
            className="h-24 w-32 rounded-lg object-cover shrink-0"
          />
        ) : (
          <div className="h-24 w-32 rounded-lg bg-surface-hover shrink-0" />
        )}
        <div className="min-w-0 flex-1">
          <a
            href={article.url}
            target="_blank"
            rel="noopener noreferrer"
            onClick={() => onRead?.(article.id)}
            className="inline-flex items-start gap-1.5 text-base font-semibold text-text transition-colors hover:text-primary"
          >
            <span className="line-clamp-2">{article.title}</span>
            <ExternalLink className="mt-0.5 h-3.5 w-3.5 shrink-0 text-text-tertiary" />
          </a>
          <div className="mt-1.5 flex items-center gap-2 text-xs text-text-secondary">
            {article.author && <span>{article.author}</span>}
            {article.author && timeAgo && <span>·</span>}
            {timeAgo && <span>{timeAgo}</span>}
          </div>
          {plainContent && (
            <p className="mt-2 line-clamp-2 text-sm text-text-secondary">
              {plainContent}
            </p>
          )}
          <div className="mt-3 flex items-center gap-2">
            {onReadLater && (
              <button
                onClick={() => onReadLater(article.id)}
                className="inline-flex items-center gap-1 rounded-md border border-border px-2.5 py-1 text-xs font-medium text-text-secondary transition-colors hover:border-primary hover:text-primary"
              >
                <BookmarkPlus className="h-3.5 w-3.5" />
                Read later
              </button>
            )}
            {onRead && (
              <button
                onClick={() => onRead(article.id)}
                className="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs text-text-tertiary transition-colors hover:text-text-secondary"
              >
                <Check className="h-3.5 w-3.5" />
                Mark read
              </button>
            )}
          </div>
        </div>
      </div>
    </article>
  );
}
