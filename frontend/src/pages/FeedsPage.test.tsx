import userEvent from '@testing-library/user-event';
import { screen, waitFor } from '@testing-library/react';
import { api } from '../api/client';
import FeedsPage from './FeedsPage';
import { renderWithProviders } from '../test/test-utils';

vi.mock('../api/client', () => ({
  api: {
    feedTree: vi.fn(),
    listFeeds: vi.fn(),
    listFolders: vi.fn(),
    listFavorites: vi.fn(),
    listRecentlyRead: vi.fn(),
    listArticles: vi.fn(),
    addFavorite: vi.fn(),
    addReadLater: vi.fn(),
    recordRead: vi.fn(),
    deleteFeed: vi.fn(),
    deleteFolder: vi.fn(),
    updateFeed: vi.fn(),
    createFolder: vi.fn(),
    createAIFeed: vi.fn(),
  },
}));

describe('FeedsPage', () => {
  const mockedApi = api as any;

  beforeEach(() => {
    mockedApi.feedTree.mockResolvedValue([
      {
        folder: { id: 10, name: 'Tech', parent_id: null, user_id: 1 },
        feeds: [
          {
            id: 11,
            title: 'Example Feed',
            url: 'https://example.com/rss',
            source_type: 'website',
            folder_id: 10,
            user_id: 1,
            created_at: '2026-01-01T10:00:00Z',
          },
        ],
        children: [],
      },
    ]);
    mockedApi.listFeeds.mockResolvedValue([
      {
        id: 11,
        title: 'Example Feed',
        url: 'https://example.com/rss',
        source_type: 'website',
        folder_id: 10,
        user_id: 1,
        created_at: '2026-01-01T10:00:00Z',
      },
    ]);
    mockedApi.listFolders.mockResolvedValue([{ id: 10, name: 'Tech', parent_id: null, user_id: 1 }]);
    mockedApi.listFavorites.mockResolvedValue([]);
    mockedApi.listRecentlyRead.mockResolvedValue([]);
    mockedApi.listArticles.mockResolvedValue([
      {
        id: 101,
        feed_id: 11,
        url: 'https://example.com/article-1',
        title: 'Article One',
        content: 'content',
        author: 'Author',
        image_url: null,
        published_at: '2026-02-01T08:00:00Z',
        created_at: '2026-02-01T08:00:00Z',
      },
    ]);
    mockedApi.recordRead.mockResolvedValue(undefined);
    mockedApi.addReadLater.mockResolvedValue(undefined);
    mockedApi.addFavorite.mockResolvedValue(undefined);
    mockedApi.deleteFeed.mockResolvedValue(undefined);
    mockedApi.deleteFolder.mockResolvedValue(undefined);
    mockedApi.updateFeed.mockResolvedValue({});
    mockedApi.createFolder.mockResolvedValue({ id: 55 });
    mockedApi.createAIFeed.mockResolvedValue({});
  });

  afterEach(() => {
    vi.clearAllMocks();
  });

  it('shows folder feed details and marks an article as read and hidden', async () => {
    const user = userEvent.setup();
    renderWithProviders(<FeedsPage />);

    await user.click(await screen.findByRole('button', { name: 'Tech' }));

    const feedLinks = await screen.findAllByRole('link', { name: 'Example Feed' });
    const selectedFolderFeedLink = feedLinks[feedLinks.length - 1];
    expect(selectedFolderFeedLink).toHaveAttribute('href', 'https://example.com');

    const viewButtons = screen.getAllByRole('button', { name: 'Show unread articles' });
    await user.click(viewButtons[viewButtons.length - 1]);

    expect(await screen.findByText('Article One')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Mark as read and hide' }));

    await waitFor(() => {
      expect(mockedApi.recordRead).toHaveBeenCalledWith(101);
    });
    await waitFor(() => {
      expect(screen.queryByText('Article One')).not.toBeInTheDocument();
    });
  });

  it('supports feed row overflow actions for favorite and delete', async () => {
    const user = userEvent.setup();
    renderWithProviders(<FeedsPage />);

    const actionButtons = await screen.findAllByRole('button', { name: 'Open row actions' });
    await user.click(actionButtons[actionButtons.length - 1]);
    await user.click(await screen.findByRole('button', { name: 'Add to favorites' }));

    await waitFor(() => {
      expect(mockedApi.addFavorite).toHaveBeenCalledWith('feed', 11);
    });

    const refreshedActionButtons = await screen.findAllByRole('button', { name: 'Open row actions' });
    await user.click(refreshedActionButtons[refreshedActionButtons.length - 1]);
    await user.click(await screen.findByRole('button', { name: 'Delete feed' }));

    await waitFor(() => {
      expect(mockedApi.deleteFeed).toHaveBeenCalledWith(11);
    });
    await waitFor(() => {
      expect(mockedApi.feedTree.mock.calls.length).toBeGreaterThan(1);
    });
  });

  it('moves feed to an existing folder and to a newly created folder', async () => {
    const user = userEvent.setup();
    mockedApi.listFolders.mockResolvedValue([
      { id: 10, name: 'Tech', parent_id: null, user_id: 1 },
      { id: 12, name: 'Data', parent_id: null, user_id: 1 },
    ]);

    renderWithProviders(<FeedsPage />);

    const actionButtons = await screen.findAllByRole('button', { name: 'Open row actions' });
    await user.click(actionButtons[actionButtons.length - 1]);
    await user.click(await screen.findByRole('button', { name: 'Move to' }));
    await user.click(await screen.findByRole('button', { name: 'Data' }));

    await waitFor(() => {
      expect(mockedApi.updateFeed).toHaveBeenCalledWith(11, { folder_id: 12 });
    });

    const reopenedActionButtons = await screen.findAllByRole('button', { name: 'Open row actions' });
    await user.click(reopenedActionButtons[reopenedActionButtons.length - 1]);
    await user.click(await screen.findByRole('button', { name: 'Move to' }));
    await user.type(await screen.findByPlaceholderText('New folder'), 'Fresh Folder');
    await user.click(screen.getByRole('button', { name: 'New' }));

    await waitFor(() => {
      expect(mockedApi.createFolder).toHaveBeenCalledWith({ name: 'Fresh Folder' });
    });
    await waitFor(() => {
      expect(mockedApi.updateFeed).toHaveBeenCalledWith(11, { folder_id: 55 });
    });
    await waitFor(() => {
      expect(mockedApi.listFeeds.mock.calls.length).toBeGreaterThan(1);
    });
  });

  it('supports folder overflow actions for delete and create AI feed', async () => {
    const user = userEvent.setup();
    renderWithProviders(<FeedsPage />);

    const actionButtons = await screen.findAllByRole('button', { name: 'Open row actions' });
    await user.click(actionButtons[0]);
    await user.click(await screen.findByRole('button', { name: 'Delete folder' }));

    await waitFor(() => {
      expect(mockedApi.deleteFolder).toHaveBeenCalledWith(10);
    });
    await waitFor(() => {
      expect(mockedApi.feedTree.mock.calls.length).toBeGreaterThan(1);
    });

    const refreshedActionButtons = await screen.findAllByRole('button', { name: 'Open row actions' });
    await user.click(refreshedActionButtons[0]);
    await user.click(await screen.findByRole('button', { name: 'Create AI feed' }));

    await waitFor(() => {
      expect(mockedApi.createAIFeed).toHaveBeenCalledWith('Tech');
    });
  });

  it('keeps ai-feed cache unchanged when create AI feed mutation fails', async () => {
    const user = userEvent.setup();
    mockedApi.createAIFeed.mockRejectedValueOnce(new Error('ai unavailable'));

    renderWithProviders(<FeedsPage />);

    const beforeAiFeedsQueries = mockedApi.listFeeds.mock.calls.length;
    const actionButtons = await screen.findAllByRole('button', { name: 'Open row actions' });
    await user.click(actionButtons[0]);
    await user.click(await screen.findByRole('button', { name: 'Create AI feed' }));

    await waitFor(() => {
      expect(mockedApi.createAIFeed).toHaveBeenCalledWith('Tech');
    });
    await waitFor(() => {
      expect(screen.queryByRole('button', { name: 'Create AI feed' })).not.toBeInTheDocument();
    });
    expect(mockedApi.listFeeds.mock.calls.length).toBe(beforeAiFeedsQueries);
  });
});
