import { NavLink } from 'react-router-dom';
import {
  Newspaper,
  Rss,
  Sparkles,
  Search,
  BookmarkPlus,
  Clock,
  Star,
  FolderTree,
} from 'lucide-react';

const links = [
  { to: '/', icon: Newspaper, label: 'Today' },
  { to: '/follow', icon: Rss, label: 'Follow Sources' },
  { to: '/ai-feed', icon: Sparkles, label: 'AI Feed' },
  { to: '/search', icon: Search, label: 'Search' },
  { to: '/read-later', icon: BookmarkPlus, label: 'Read Later' },
  { to: '/recently-read', icon: Clock, label: 'Recently Read' },
  { to: '/favorites', icon: Star, label: 'Favorites' },
  { to: '/feeds', icon: FolderTree, label: 'Feeds' },
];

export default function Sidebar() {
  return (
    <aside className="w-60 bg-sidebar text-sidebar-text flex flex-col h-screen sticky top-0 shrink-0">
      <div className="px-5 py-6 border-b border-sidebar-hover">
        <h1 className="text-lg font-bold text-white flex items-center gap-2">
          <Rss className="w-5 h-5 text-primary-light" />
          RSS Reader
        </h1>
      </div>
      <nav className="flex-1 py-3 overflow-y-auto">
        {links.map(({ to, icon: Icon, label }) => (
          <NavLink
            key={to}
            to={to}
            className={({ isActive }) =>
              `flex items-center gap-3 px-5 py-2.5 text-sm transition-colors ${
                isActive
                  ? 'bg-sidebar-active text-white font-medium'
                  : 'hover:bg-sidebar-hover text-sidebar-text'
              }`
            }
          >
            <Icon className="w-4 h-4 shrink-0" />
            {label}
          </NavLink>
        ))}
      </nav>
      <div className="px-5 py-4 border-t border-sidebar-hover text-xs text-text-tertiary">
        © 2026 RSS Reader
      </div>
    </aside>
  );
}
