import { fireEvent, screen } from '@testing-library/react';
import { expect, test, vi } from 'vitest';
import { api } from '../api/client';
import { renderWithProviders } from '../test/test-utils';
import AIFeedPage from './AIFeedPage';
import SearchPage from './SearchPage';
import TodayPage from './TodayPage';

vi.mock('../api/client', () => ({
  api: {
    myFeed: async () => [],
    listAIFeeds: async () => [],
    search: vi.fn().mockRejectedValue(new Error('offline')),
    createAIFeed: vi.fn().mockRejectedValue(new Error('offline')),
  },
}));

test('Following loads without AI and Discover explains setup on failure', async () => {
  renderWithProviders(<TodayPage />);
  await screen.findByText('No articles yet');
  expect(screen.queryByRole('alert')).toBeNull();
  expect(api.search).not.toHaveBeenCalled();
  fireEvent.click(screen.getByText('Discover'));
  expect(await screen.findByRole('alert')).toHaveTextContent('make ai-service');
});

function submit(label: string) {
  fireEvent.change(screen.getByRole('textbox'), { target: { value: 'news' } });
  fireEvent.click(screen.getByRole('button', { name: label }));
}

test.each([
  ['Search', SearchPage],
  ['Generate Brief', AIFeedPage],
] as const)('%s explains setup on failure', async (label, Page) => {
  renderWithProviders(<Page />);
  submit(label);
  expect(await screen.findByRole('alert')).toHaveTextContent('make ai-service');
});

test('briefs retain formatting without embedding remote HTML', async () => {
  vi.mocked(api.createAIFeed).mockResolvedValueOnce({
    query: 'news', summary: '**Headline** <img src="https://example.org/image">', sources: [],
  });
  renderWithProviders(<AIFeedPage />);
  submit('Generate Brief');
  expect((await screen.findByText('Headline')).tagName).toBe('STRONG');
  expect(screen.queryByRole('img')).toBeNull();
});
