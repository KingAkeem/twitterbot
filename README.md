# twitterbot

## About

twitterbot is an OSINT application focused on Twitter/X public data. It provides a React UI backed by a Go API for looking up:

- User profile information such as name, location, bio, and verification status
- Recent posts
- Followers
- Following

## Requirements

You need a Twitter API bearer token with access to the endpoints used by the app.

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
API_TOKEN="your-twitter-bearer-token"
BASE_URL="https://api.twitter.com/2"
TOKEN_URL="https://api.twitter.com/2/oauth2/token"
PORT=":8081"
```

For local development, you can use the same values in `conf/twitterbot.env`:

```env
API_TOKEN="your-twitter-bearer-token"
BASE_URL="https://api.twitter.com/2"
TOKEN_URL="https://api.twitter.com/2/oauth2/token"
PORT=":8081"
```

`CLIENT_SECRET` is only needed if you use the OAuth helper flow.

## Run With Docker

Docker Compose is the easiest way to start both the backend and frontend:

```bash
docker compose up --build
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

The script loads `conf/twitterbot.env` when present, installs frontend dependencies if needed, starts the backend on `localhost:8081`, and starts the frontend on `localhost:3000`.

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

Frontend:

```bash
cd front-end
npm test -- --watchAll=false
npm run build
```

Backend:

```bash
go test ./...
```

![twitterbot](https://user-images.githubusercontent.com/13573860/202072671-11c57da1-2b5e-41ae-8b69-2c9ef782c04d.gif)
