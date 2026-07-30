import { render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import App from './App';
import {
  followers,
  following,
  posts,
  profile,
  serviceMeta,
} from './fixtures/demo';

const responses = {
  '/meta': serviceMeta,
  '/user/demo_analyst': profile,
  '/tweets/demo_analyst': posts,
  '/followers/demo_analyst': followers,
  '/following/demo_analyst': following,
};

beforeEach(() => {
  global.fetch = jest.fn(async url => {
    const path = new URL(url).pathname;
    if (!(path in responses)) {
      return {
        ok: false,
        status: 404,
        statusText: 'Not Found',
        json: async () => ({ error: 'fixture not found' }),
      };
    }
    return {
      ok: true,
      status: 200,
      json: async () => responses[path],
    };
  });
});

afterEach(() => {
  delete global.fetch;
});

test('renders a credential-free demo shell with stable search hooks', async () => {
  render(
    <MemoryRouter initialEntries={['/']} future={{ v7_relativeSplatPath: true, v7_startTransition: true }}>
      <App />
    </MemoryRouter>
  );

  expect(screen.getByText(/twitterbot osint/i)).toBeInTheDocument();
  expect(await screen.findByTestId('service-mode')).toHaveTextContent('DEMO DATA');
  await waitFor(() => expect(screen.getByTestId('username-input')).toHaveValue('demo_analyst'));
  expect(screen.getByTestId('username-search')).toBeInTheDocument();
  expect(screen.getByTestId('data-type-select')).toBeInTheDocument();
  expect(screen.getByText(/demo fixtures are ready/i)).toBeInTheDocument();
});

test.each([
  ['/user/demo_analyst', 'Demo Analyst'],
  ['/tweets/demo_analyst', posts[0].text],
  ['/followers/demo_analyst', followers[0].username],
  ['/following/demo_analyst', following[0].username],
])('renders %s from local API fixtures', async (route, expectedText) => {
  render(
    <MemoryRouter initialEntries={[route]} future={{ v7_relativeSplatPath: true, v7_startTransition: true }}>
      <App />
    </MemoryRouter>
  );

  expect(await screen.findByTestId('query-results')).toBeInTheDocument();
  expect(screen.getByText(expectedText)).toBeInTheDocument();
  expect(global.fetch).toHaveBeenCalledWith(expect.stringMatching(/^http:\/\/localhost:8081\//));
});
