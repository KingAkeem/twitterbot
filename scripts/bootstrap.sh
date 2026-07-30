#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat <<'EOF'
Usage: ./scripts/bootstrap.sh [--with-docker] [--direct]

Installs local development dependencies when they are missing:
  - Go
  - Node.js and npm
  - frontend npm packages

Options:
  --with-docker  Also install Docker and Docker Compose when supported.
  --direct       Skip the system package manager for Go/Node and use upstream tarballs.

Supported package managers:
  apt, dnf, yum, pacman, apk, brew

Environment overrides:
  GO_VERSION    Go version for the direct Linux fallback. Default: 1.22.12
  NODE_VERSION  Node.js version for the direct Linux fallback. Default: 20.19.4
EOF
}

WITH_DOCKER=false
DIRECT=false
for arg in "$@"; do
  case "$arg" in
    --with-docker)
      WITH_DOCKER=true
      ;;
    --direct)
      DIRECT=true
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Unknown option: $arg" >&2
      usage >&2
      exit 1
      ;;
  esac
done

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
GO_VERSION="${GO_VERSION:-1.22.12}"
NODE_VERSION="${NODE_VERSION:-20.19.4}"

has() {
  command -v "$1" >/dev/null 2>&1
}

sudo_cmd() {
  if [[ "${EUID:-$(id -u)}" -eq 0 ]]; then
    "$@"
  elif has sudo; then
    sudo "$@"
  else
    echo "This install needs elevated privileges, but sudo is not available." >&2
    exit 1
  fi
}

detect_manager() {
  for manager in apt-get dnf yum pacman apk brew; do
    if has "$manager"; then
      echo "$manager"
      return 0
    fi
  done

  return 1
}

install_packages() {
  local manager="$1"
  shift

  case "$manager" in
    apt-get)
      sudo_cmd apt-get -o Acquire::ForceIPv4=true -o Acquire::Retries=3 update
      sudo_cmd apt-get \
        -o Acquire::ForceIPv4=true \
        -o Acquire::Retries=3 \
        install -y --fix-missing "$@"
      ;;
    dnf)
      sudo_cmd dnf install -y "$@"
      ;;
    yum)
      sudo_cmd yum install -y "$@"
      ;;
    pacman)
      sudo_cmd pacman -Sy --needed --noconfirm "$@"
      ;;
    apk)
      sudo_cmd apk add --no-cache "$@"
      ;;
    brew)
      brew install "$@"
      ;;
    *)
      echo "Unsupported package manager: $manager" >&2
      exit 1
      ;;
  esac
}

download() {
  local url="$1"
  local destination="$2"

  if has curl; then
    curl -fL --retry 3 --retry-delay 2 "$url" -o "$destination"
  elif has wget; then
    wget --tries=3 -O "$destination" "$url"
  else
    echo "curl or wget is required for direct fallback installs." >&2
    return 1
  fi
}

linux_arch() {
  case "$(uname -m)" in
    x86_64|amd64) echo "amd64" ;;
    aarch64|arm64) echo "arm64" ;;
    *)
      echo "Unsupported architecture for direct fallback install: $(uname -m)" >&2
      return 1
      ;;
  esac
}

node_arch() {
  case "$(uname -m)" in
    x86_64|amd64) echo "x64" ;;
    aarch64|arm64) echo "arm64" ;;
    *)
      echo "Unsupported architecture for direct Node.js fallback install: $(uname -m)" >&2
      return 1
      ;;
  esac
}

install_go_direct() {
  if [[ "$(uname -s)" != "Linux" ]]; then
    return 1
  fi

  local arch
  arch="$(linux_arch)"
  local archive="/tmp/go${GO_VERSION}.linux-${arch}.tar.gz"
  local url="https://go.dev/dl/go${GO_VERSION}.linux-${arch}.tar.gz"

  echo "Installing Go directly from $url"
  download "$url" "$archive"
  sudo_cmd rm -rf /usr/local/go
  sudo_cmd tar -C /usr/local -xzf "$archive"
  rm -f "$archive"

  if [[ ! -e /usr/local/bin/go ]]; then
    sudo_cmd ln -sf /usr/local/go/bin/go /usr/local/bin/go
  fi
  if [[ ! -e /usr/local/bin/gofmt ]]; then
    sudo_cmd ln -sf /usr/local/go/bin/gofmt /usr/local/bin/gofmt
  fi
}

install_node_direct() {
  if [[ "$(uname -s)" != "Linux" ]]; then
    return 1
  fi

  local arch
  arch="$(node_arch)"
  local dirname="node-v${NODE_VERSION}-linux-${arch}"
  local archive="/tmp/${dirname}.tar.xz"
  local url="https://nodejs.org/dist/v${NODE_VERSION}/${dirname}.tar.xz"

  echo "Installing Node.js directly from $url"
  download "$url" "$archive"
  sudo_cmd rm -rf "/usr/local/lib/${dirname}"
  sudo_cmd tar -C /usr/local/lib -xJf "$archive"
  rm -f "$archive"

  sudo_cmd ln -sf "/usr/local/lib/${dirname}/bin/node" /usr/local/bin/node
  sudo_cmd ln -sf "/usr/local/lib/${dirname}/bin/npm" /usr/local/bin/npm
  sudo_cmd ln -sf "/usr/local/lib/${dirname}/bin/npx" /usr/local/bin/npx
}

configure_linux_watchers() {
  if [[ "$(uname -s)" != "Linux" ]]; then
    return 0
  fi

  local desired=524288
  local current=""
  if [[ -r /proc/sys/fs/inotify/max_user_watches ]]; then
    current="$(cat /proc/sys/fs/inotify/max_user_watches)"
  fi

  if [[ -n "$current" && "$current" -ge "$desired" ]]; then
    return 0
  fi

  echo "Raising Linux file watcher limit for frontend development..."
  sudo_cmd mkdir -p /etc/sysctl.d
  printf 'fs.inotify.max_user_watches=%s\n' "$desired" | sudo_cmd tee /etc/sysctl.d/99-twitterbot-watchers.conf >/dev/null
  sudo_cmd sysctl -p /etc/sysctl.d/99-twitterbot-watchers.conf >/dev/null || {
    echo "Could not apply watcher limit now. scripts/dev.sh will use polling as a fallback." >&2
    return 0
  }
}

packages_for() {
  local manager="$1"
  local packages=()

  if ! has go; then
    case "$manager" in
      apt-get) packages+=("golang-go") ;;
      dnf|yum) packages+=("golang") ;;
      pacman|apk|brew) packages+=("go") ;;
    esac
  fi

  if ! has node || ! has npm; then
    case "$manager" in
      brew) packages+=("node") ;;
      apt-get|dnf|yum|pacman|apk) packages+=("nodejs" "npm") ;;
    esac
  fi

  if [[ "$WITH_DOCKER" == true ]] && (! has docker || ! docker compose version >/dev/null 2>&1); then
    case "$manager" in
      apt-get) packages+=("docker.io" "docker-compose") ;;
      dnf|yum) packages+=("docker" "docker-compose") ;;
      pacman) packages+=("docker" "docker-compose") ;;
      apk) packages+=("docker" "docker-cli-compose") ;;
      brew) packages+=("docker" "docker-compose") ;;
    esac
  fi

  printf '%s\n' "${packages[@]}"
}

manager="$(detect_manager || true)"
if [[ -z "$manager" ]]; then
  echo "Could not find a supported package manager." >&2
  echo "Install Go, Node.js, and npm manually, then rerun this script." >&2
  exit 1
fi

if [[ "$DIRECT" == true ]]; then
  echo "Skipping system package manager for Go/Node installs."
  if [[ "$WITH_DOCKER" == true ]]; then
    echo "--with-docker still requires a system package manager or manual Docker install."
  fi
else
  mapfile -t packages < <(packages_for "$manager")
  if [[ "${#packages[@]}" -gt 0 ]]; then
    echo "Installing missing system dependencies with $manager: ${packages[*]}"
    if ! install_packages "$manager" "${packages[@]}"; then
      echo "Package manager install failed. Trying direct fallback installers for anything still missing..."
    fi
  else
    echo "System dependencies are already installed."
  fi
fi

if ! has go; then
  install_go_direct || {
    echo "Go still was not found after installation. Check your PATH and package manager output." >&2
    exit 1
  }
fi

if ! has node || ! has npm; then
  install_node_direct || {
    echo "Node.js and npm still were not found after installation. Check your PATH and package manager output." >&2
    exit 1
  }
fi

configure_linux_watchers

echo "Installing frontend npm dependencies..."
npm --prefix "$ROOT_DIR/front-end" install

echo "Bootstrap complete."
echo "Go: $(go version)"
echo "Node: $(node --version)"
echo "npm: $(npm --version)"
