import userEvent from '@testing-library/user-event';
import { screen, waitFor } from '@testing-library/react';
import { api } from '../api/client';
import FollowSourcesPage from './FollowSourcesPage';
import { renderWithProviders } from '../test/test-utils';

vi.mock('../api/client', () => ({
  api: {
    listFeeds: vi.fn(),
    listFolders: vi.fn(),
    createFolder: vi.fn(),
    addWebsite: vi.fn(),
    addReddit: vi.fn(),
    addGoogleNews: vi.fn(),
    addOpml: vi.fn(),
    deleteFeed: vi.fn(),
  },
}));

describe('FollowSourcesPage', () => {
  const mockedApi = api as any;

  beforeEach(() => {
    mockedApi.listFeeds.mockResolvedValue([
      {
        id: 1,
        url: 'https://site-1.com/rss',
        title: 'Site 1',
        source_type: 'website',
        folder_id: null,
        user_id: 1,
        created_at: '2026-02-01T10:00:00Z',
      },
      {
        id: 2,
        url: 'https://reddit.com/r/golang',
        title: 'r/golang',
        source_type: 'reddit',
        folder_id: null,
        user_id: 1,
        created_at: '2026-02-02T10:00:00Z',
      },
    ]);
    mockedApi.listFolders.mockResolvedValue([{ id: 7, name: 'Engineering', parent_id: null, user_id: 1 }]);
    mockedApi.addWebsite.mockResolvedValue([]);
    mockedApi.addReddit.mockResolvedValue({});
    mockedApi.addGoogleNews.mockResolvedValue({});
    mockedApi.addOpml.mockResolvedValue({
      created: [],
      skipped_duplicates: [],
      invalid: [],
      failed: [],
      summary: { created: 0, skipped_duplicates: 0, invalid: 0, failed: 0 },
    });
    mockedApi.createFolder.mockResolvedValue({ id: 9 });
    mockedApi.deleteFeed.mockResolvedValue(undefined);
  });

  afterEach(() => {
    vi.clearAllMocks();
  });

  it('submits website source using trimmed value and selected existing folder', async () => {
    const user = userEvent.setup();
    renderWithProviders(<FollowSourcesPage />);

    await user.type(
      await screen.findByPlaceholderText('https://example.com or RSS feed URL'),
      '  https://example.com/rss  ',
    );
    await user.selectOptions(screen.getByRole('combobox'), '7');
    await user.click(screen.getByRole('button', { name: 'Add Source' }));

    await waitFor(() => {
      expect(mockedApi.addWebsite).toHaveBeenCalledWith({
        url: 'https://example.com/rss',
        folder_id: 7,
      });
    });
  });

  it('shows a validation error when new folder mode is selected without folder name', async () => {
    const user = userEvent.setup();
    renderWithProviders(<FollowSourcesPage />);

    await user.click(screen.getByLabelText('New folder'));
    await user.type(await screen.findByPlaceholderText('https://example.com or RSS feed URL'), 'https://x.com/rss');
    await user.click(screen.getByRole('button', { name: 'Add Source' }));

    expect(await screen.findByText('Please enter a folder name.')).toBeInTheDocument();
    expect(mockedApi.createFolder).not.toHaveBeenCalled();
  });

  it('imports OPML and shows summary details from upload response', async () => {
    const user = userEvent.setup();
    mockedApi.addOpml.mockResolvedValue({
      created: [
        {
          id: 3,
          url: 'https://opml-site.com/rss',
          title: 'OPML Site',
          source_type: 'website',
          folder_id: null,
          user_id: 1,
          created_at: '2026-02-03T10:00:00Z',
        },
      ],
      skipped_duplicates: [{ url: 'https://dup.com/rss', reason: 'already exists' }],
      invalid: [{ url: 'invalid-url', title: 'Broken', reason: 'invalid url' }],
      failed: [{ url: 'https://failed.com/rss', title: 'Failed Feed', error: 'timeout' }],
      summary: { created: 1, skipped_duplicates: 1, invalid: 1, failed: 1 },
    });

    const { container } = renderWithProviders(<FollowSourcesPage />);
    await user.click(screen.getByRole('button', { name: 'Upload File' }));

    const fileInput = container.querySelector('input[type="file"]') as HTMLInputElement;
    const file = new File(['<opml></opml>'], 'feeds.opml', { type: 'text/xml' });
    await user.upload(fileInput, file);
    await user.click(screen.getByRole('button', { name: 'Import OPML' }));

    expect(await screen.findByText('Import complete. Created 1 · Skipped 1 · Invalid 1 · Failed 1')).toBeInTheDocument();
    expect(screen.getByText('Invalid Entries (1)')).toBeInTheDocument();
    expect(screen.getByText('Skipped Duplicates (1)')).toBeInTheDocument();
    expect(screen.getByText('Failed Entries (1)')).toBeInTheDocument();
  });

  it('submits reddit source using trimmed subreddit value', async () => {
    const user = userEvent.setup();
    renderWithProviders(<FollowSourcesPage />);

    await user.click(await screen.findByRole('button', { name: 'Reddit' }));
    await user.type(await screen.findByPlaceholderText('e.g. dataisbeautiful'), '  golang  ');
    await user.click(screen.getByRole('button', { name: 'Add Source' }));

    await waitFor(() => {
      expect(mockedApi.addReddit).toHaveBeenCalledWith({ subreddit: 'golang', folder_id: undefined });
    });
  });

  it('submits google news source with selected folder', async () => {
    const user = userEvent.setup();
    renderWithProviders(<FollowSourcesPage />);

    await user.click(await screen.findByRole('button', { name: 'Google News' }));
    await user.type(await screen.findByPlaceholderText('e.g. artificial intelligence'), 'climate');
    await user.selectOptions(screen.getByRole('combobox'), '7');
    await user.click(screen.getByRole('button', { name: 'Add Source' }));

    await waitFor(() => {
      expect(mockedApi.addGoogleNews).toHaveBeenCalledWith({ topic: 'climate', folder_id: 7 });
    });
  });

  it('deletes a recently added feed and triggers feed refetch', async () => {
    const user = userEvent.setup();
    renderWithProviders(<FollowSourcesPage />);

    await screen.findByText('Recently Added');
    const siteTitles = await screen.findAllByText('Site 1');
    const siteTitle = siteTitles[0];
    const row = siteTitle.closest('.flex.items-center.justify-between') as HTMLDivElement;
    const deleteButton = row.querySelector('button') as HTMLButtonElement;
    await user.click(deleteButton);

    await waitFor(() => {
      expect(mockedApi.deleteFeed).toHaveBeenCalled();
    });
    await waitFor(() => {
      expect(mockedApi.listFeeds.mock.calls.length).toBeGreaterThan(1);
    });
  });

  it('limits OPML detail lists to MAX_UPLOAD_DETAILS and shows overflow message', async () => {
    const user = userEvent.setup();
    mockedApi.addOpml.mockResolvedValue({
      created: [],
      skipped_duplicates: Array.from({ length: 21 }, (_, index) => ({
        url: `https://dup-${index}.example/rss`,
        reason: 'already exists',
      })),
      invalid: Array.from({ length: 21 }, (_, index) => ({
        url: `https://invalid-${index}.example/rss`,
        title: `Invalid ${index}`,
        reason: 'invalid url',
      })),
      failed: Array.from({ length: 21 }, (_, index) => ({
        url: `https://failed-${index}.example/rss`,
        title: `Failed ${index}`,
        error: 'fetch timeout',
      })),
      summary: { created: 0, skipped_duplicates: 21, invalid: 21, failed: 21 },
    });

    const { container } = renderWithProviders(<FollowSourcesPage />);
    await user.click(screen.getByRole('button', { name: 'Upload File' }));

    const fileInput = container.querySelector('input[type="file"]') as HTMLInputElement;
    const file = new File(['<opml></opml>'], 'feeds-overflow.opml', { type: 'text/xml' });
    await user.upload(fileInput, file);
    await user.click(screen.getByRole('button', { name: 'Import OPML' }));

    expect(await screen.findByText('Invalid Entries (21)')).toBeInTheDocument();
    expect(screen.getByText('Skipped Duplicates (21)')).toBeInTheDocument();
    expect(screen.getByText('Failed Entries (21)')).toBeInTheDocument();
    expect(screen.getAllByText('Showing first 20 entries. 1 more not shown.')).toHaveLength(3);
  });
});
