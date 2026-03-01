import { Routes, Route } from 'react-router-dom';
import Sidebar from './components/Sidebar';
import TodayPage from './pages/TodayPage';
import FollowSourcesPage from './pages/FollowSourcesPage';
import AIFeedPage from './pages/AIFeedPage';
import SearchPage from './pages/SearchPage';
import ReadLaterPage from './pages/ReadLaterPage';
import RecentlyReadPage from './pages/RecentlyReadPage';
import FavoritesPage from './pages/FavoritesPage';
import FeedsPage from './pages/FeedsPage';

export default function App() {
  return (
    <div className="flex min-h-screen bg-surface-dim">
      <Sidebar />
      <main className="flex-1 overflow-y-auto px-6 py-8 lg:px-10">
        <div className="mx-auto w-full max-w-5xl">
          <Routes>
            <Route path="/" element={<TodayPage />} />
            <Route path="/follow" element={<FollowSourcesPage />} />
            <Route path="/follow-sources" element={<FollowSourcesPage />} />
            <Route path="/ai-feed" element={<AIFeedPage />} />
            <Route path="/search" element={<SearchPage />} />
            <Route path="/read-later" element={<ReadLaterPage />} />
            <Route path="/recently-read" element={<RecentlyReadPage />} />
            <Route path="/favorites" element={<FavoritesPage />} />
            <Route path="/feeds" element={<FeedsPage />} />
          </Routes>
        </div>
      </main>
    </div>
  );
}
