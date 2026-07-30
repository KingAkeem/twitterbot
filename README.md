# twitterbot

## About

twitterbot is an API-first OSINT viewer for authorized Twitter/X public-data
research. It provides a React UI backed by a Go API for looking up:

- User profile information such as name, location, bio, and verification status
- Recent posts
- Followers
- Following

It does not scrape or automate live social-media pages. A fixture-backed demo
mode exercises the same local API contract without Twitter/X credentials.

## Credential-free demo

Start both services locally:

```bash
./scripts/dev.sh
```

When `API_TOKEN` is absent, the script selects `TWITTERBOT_MODE=demo`. Open
`http://localhost:3000` and use the prefilled `demo_analyst` username for the
profile, posts, followers, and following views. All responses come from local,
embedded fixtures under `pkg/demo/fixtures/`.

Docker Compose also defaults to demo mode:

```bash
docker compose up --build
```

## Requirements

API mode requires a Twitter API bearer token with access to the endpoints used
by the app. Demo mode does not require credentials or external services.

For Docker-based development:

- Docker
- Docker Compose

For local development without Docker:

- Go
- Node.js and npm

You can install missing local development dependencies with:

```bash
./scripts/bootstrap.sh
```

To also try installing Docker and Docker Compose:

```bash
./scripts/bootstrap.sh --with-docker
```

If your package manager cannot connect to its mirrors, skip it for Go/Node/npm and use direct upstream downloads:

```bash
./scripts/bootstrap.sh --direct
```

The bootstrap script supports common Linux package managers and Homebrew. It may ask for `sudo` when system packages need to be installed.

On Ubuntu/Debian, the script forces `apt` to use IPv4 and retries downloads. This avoids a common failure where package mirrors resolve IPv6 addresses on networks that cannot route IPv6.

On Linux, the script also raises the inotify watcher limit used by React tooling. The dev script enables polling by default, so `ENOSPC: System limit for number of file watchers reached` should not stop the frontend from starting.

## Configuration

Create a `.env` file in the repository root for Docker Compose:

```env
TWITTERBOT_MODE="api"
API_TOKEN="your-twitter-bearer-token"
BASE_URL="https://api.twitter.com/2"
TOKEN_URL="https://api.twitter.com/2/oauth2/token"
PORT=":8081"
```

For local development, you can use the same values in `conf/twitterbot.env`:

```env
TWITTERBOT_MODE="api"
API_TOKEN="your-twitter-bearer-token"
BASE_URL="https://api.twitter.com/2"
TOKEN_URL="https://api.twitter.com/2/oauth2/token"
PORT=":8081"
```

`CLIENT_SECRET` is only needed if you use the OAuth helper flow.

`TWITTERBOT_MODE` accepts `api` or `demo`. The backend fails closed when API
mode is selected without `API_TOKEN`; it never falls back to scraped page data.

## Run With Docker

Docker Compose is the easiest way to start both the backend and frontend in
demo mode:

```bash
docker compose up --build
```

For API-backed operation:

```bash
TWITTERBOT_MODE=api API_TOKEN="your-twitter-bearer-token" docker compose up --build
```

Then open:

- Frontend: `http://localhost:3000`
- Backend: `http://localhost:8081`

## Run Locally

Install missing dependencies first if needed:

```bash
./scripts/bootstrap.sh
```

Then start the Go backend and React frontend together:

```bash
./scripts/dev.sh
```

The script loads `conf/twitterbot.env` when present, installs frontend
dependencies if needed, starts the backend on `localhost:8081`, and starts the
frontend on `localhost:3000`. It selects API mode when `API_TOKEN` is present
and demo mode otherwise; an explicit `TWITTERBOT_MODE` always wins.

If you prefer native file watching instead of polling, run:

```bash
CHOKIDAR_USEPOLLING=false WATCHPACK_POLLING=false ./scripts/dev.sh
```

You can still run each service manually:

```bash
go run ./cmd/main
```

```bash
cd front-end
npm install
npm start
```

## Frontend API URL

The frontend defaults to `http://localhost:8081`. Override it with:

```bash
REACT_APP_API_BASE_URL="http://localhost:8081"
```

## Tests And Build

Run the backend checks before installing frontend dependencies. This keeps Go
from scanning any packages that npm may place under `front-end/node_modules`.

Backend:

```bash
go test ./cmd/... ./pkg/...
go build -o /tmp/twitterbot ./cmd/main
TWITTERBOT_MODE=demo PORT=:8081 /tmp/twitterbot
```

In another terminal, smoke test the fixture-backed API:

```bash
curl http://localhost:8081/meta
curl http://localhost:8081/user/demo_analyst
```

Frontend:

```bash
cd front-end
npm ci
npm test -- --watchAll=false
npm run build
```

Frontend tests mock only the local Go API contract with checked-in fixtures.
They do not visit Twitter/X or depend on live third-party markup. See the
[resilient UI testing plan](docs/ui-testing.md) for locator and browser-test
guidance.

## CI/CD

`.github/workflows/ci.yml` runs on pull requests, pushes to `main` or `master`,
and manual dispatch. It has separate backend and frontend jobs, then builds the
backend and frontend Docker images and validates `docker-compose.yml`.

The backend job runs fixture-backed demo-mode tests and starts the compiled API
long enough to confirm `/user/demo_analyst` responds. The frontend job uses
`npm ci`, runs the React test suite in non-watch mode, and builds the production
bundle.

## Responsible use

- Use API mode only with credentials and access granted for the intended
  endpoints, and comply with platform terms and applicable law.
- Collect public data only for a legitimate, authorized purpose. Minimize the
  data requested, retained, and exported, especially relationship data.
- Do not use this project for harassment, surveillance, credential collection,
  access-control bypass, or attempts to identify private individuals.
- Keep demos, automated tests, and screenshots on local fixtures. Do not point
  browser automation at live social-media pages.

![twitterbot](https://user-images.githubusercontent.com/13573860/202072671-11c57da1-2b5e-41ae-8b69-2c9ef782c04d.gif)
