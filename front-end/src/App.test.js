import { render, screen } from '@testing-library/react';
import { BrowserRouter } from 'react-router-dom';
import App from './App';

test('renders the search app shell', () => {
  render(
    <BrowserRouter future={{ v7_relativeSplatPath: true, v7_startTransition: true }}>
      <App />
    </BrowserRouter>
  );

  expect(screen.getByText(/search social app/i)).toBeInTheDocument();
  expect(screen.getByText(/search for a username/i)).toBeInTheDocument();
});
