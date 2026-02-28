import { formatDistanceToNow } from 'date-fns';
import { BookmarkPlus, ExternalLink } from 'lucide-react';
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
    <article className="bg-surface rounded-lg border border-border p-5 hover:shadow-md transition-shadow">
      <div className="flex items-start justify-between gap-3">
        <div className="flex-1 min-w-0">
          <a
            href={article.url}
            target="_blank"
            rel="noopener noreferrer"
            onClick={() => onRead?.(article.id)}
            className="text-base font-semibold text-text hover:text-primary transition-colors line-clamp-2 flex items-center gap-1.5"
          >
            {article.title}
            <ExternalLink className="w-3.5 h-3.5 shrink-0 text-text-tertiary" />
          </a>
          <div className="flex items-center gap-2 mt-1.5 text-xs text-text-secondary">
            {article.author && <span>{article.author}</span>}
            {article.author && timeAgo && <span>·</span>}
            {timeAgo && <span>{timeAgo}</span>}
          </div>
          {plainContent && (
            <p className="mt-2 text-sm text-text-secondary line-clamp-3">
              {plainContent}
            </p>
          )}
        </div>
        {article.image_url && (
          <img
            src={article.image_url}
            alt=""
            className="w-24 h-18 rounded-md object-cover shrink-0"
          />
        )}
      </div>
      <div className="mt-3 flex items-center gap-2">
        {onReadLater && (
          <button
            onClick={() => onReadLater(article.id)}
            className="flex items-center gap-1 text-xs text-text-tertiary hover:text-primary transition-colors"
          >
            <BookmarkPlus className="w-3.5 h-3.5" />
            Read Later
          </button>
        )}
      </div>
    </article>
  );
}
