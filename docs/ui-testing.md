# Resilient UI testing plan

twitterbot tests its own React UI and Go API boundary. Live Twitter/X pages are
outside the test surface: their markup, selectors, login state, rate limits,
and policy controls are third-party behavior and must not be used as fixtures.

## Test layers

1. **Go provider tests** load `pkg/demo/fixtures/*.json` and verify profile,
   post, follower, and following behavior without network access.
2. **Go handler tests** exercise the local HTTP routes with `httptest`, including
   mode metadata, fixture responses, unknown users, and malformed usernames.
3. **React component tests** mock `http://localhost:8081` responses with
   `front-end/src/fixtures/demo.js` and render each route through
   `MemoryRouter`.
4. **Optional browser smoke tests** may start the backend in demo mode and the
   local frontend. They must remain on localhost and must never navigate to a
   social-media domain.

## Locator contract

Prefer accessible role, label, and visible-name locators. Use the checked-in
`data-testid` hooks only where component-library markup would otherwise make a
locator ambiguous:

| Hook | Purpose |
| --- | --- |
| `service-mode` | API/demo mode indicator |
| `username-search` | Search form |
| `username-input` | Username field |
| `data-type-select` | Profile/posts/follower/following selector |
| `query-loading` | Loading state |
| `query-error` | API error state |
| `query-empty` | Empty result state |
| `query-results` | Loaded result list |
| `detail-field-<name>` | Stable result-field row |

Do not locate elements by generated Material UI class names, DOM depth,
position, animation timing, or text copied from live Twitter/X pages.

## Browser smoke scenarios

- Demo mode is visibly identified and preloads `demo_analyst`.
- Search navigation reaches all four fixture-backed views.
- Loading, empty, 404, and backend-error states render without layout shifts.
- Keyboard users can reach the drawer, search, data selector, and results.
- Desktop and narrow viewport screenshots contain no clipped toolbar controls
  or overlapping result text.

Keep browser tests deterministic: bind to an available localhost port, wait on
the local `/meta` endpoint, disable retries for assertion failures, and capture
the local response/error payload on failure.
