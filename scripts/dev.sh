#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
FRONTEND_DIR="$ROOT_DIR/front-end"

if ! command -v go >/dev/null 2>&1; then
  echo "go is required to start the backend locally." >&2
  exit 1
fi

if ! command -v npm >/dev/null 2>&1; then
  echo "npm is required to start the frontend locally." >&2
  exit 1
fi

ENV_FILE=""
if [[ -f "$ROOT_DIR/conf/twitterbot.env" ]]; then
  ENV_FILE="$ROOT_DIR/conf/twitterbot.env"
elif [[ -f "$ROOT_DIR/twitterbot.env" ]]; then
  ENV_FILE="$ROOT_DIR/twitterbot.env"
fi

if [[ -n "$ENV_FILE" ]]; then
  set -a
  # shellcheck disable=SC1090
  source "$ENV_FILE"
  set +a
fi

export BASE_URL="${BASE_URL:-https://api.twitter.com/2}"
export TOKEN_URL="${TOKEN_URL:-https://api.twitter.com/2/oauth2/token}"
export PORT="${PORT:-:8081}"
if [[ -z "${TWITTERBOT_MODE:-}" ]]; then
  if [[ -n "${API_TOKEN:-}" ]]; then
    TWITTERBOT_MODE="api"
  else
    TWITTERBOT_MODE="demo"
  fi
fi
export TWITTERBOT_MODE
export REACT_APP_API_BASE_URL="${REACT_APP_API_BASE_URL:-http://localhost${PORT}}"
export BROWSER="${BROWSER:-none}"
export CHOKIDAR_USEPOLLING="${CHOKIDAR_USEPOLLING:-true}"
export WATCHPACK_POLLING="${WATCHPACK_POLLING:-true}"

if [[ ! -d "$FRONTEND_DIR/node_modules" ]]; then
  echo "Installing frontend dependencies..."
  npm --prefix "$FRONTEND_DIR" install
fi

cleanup() {
  jobs -pr | xargs -r kill
}
trap cleanup EXIT INT TERM

echo "Starting backend on localhost${PORT} in ${TWITTERBOT_MODE} mode"
(cd "$ROOT_DIR" && go run ./cmd/main) &

echo "Starting frontend at http://localhost:3000"
npm --prefix "$FRONTEND_DIR" start
