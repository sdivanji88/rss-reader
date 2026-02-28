import { BrowserRouter, Routes, Route } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import Sidebar from './components/Sidebar';
import TodayPage from './pages/TodayPage';
import FollowSourcesPage from './pages/FollowSourcesPage';
import AIFeedPage from './pages/AIFeedPage';
import SearchPage from './pages/SearchPage';
import ReadLaterPage from './pages/ReadLaterPage';
import RecentlyReadPage from './pages/RecentlyReadPage';
import FavoritesPage from './pages/FavoritesPage';
import FeedsPage from './pages/FeedsPage';

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      retry: 1,
    },
  },
});

export default function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <div className="flex min-h-screen">
          <Sidebar />
          <main className="flex-1 p-8 overflow-y-auto">
            <div className="max-w-4xl mx-auto">
              <Routes>
                <Route path="/" element={<TodayPage />} />
                <Route path="/follow" element={<FollowSourcesPage />} />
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
      </BrowserRouter>
    </QueryClientProvider>
  );
}
