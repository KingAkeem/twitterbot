# Changelog

## Unreleased

### Added

- Added API-compatible demo mode with embedded profile, post, follower, and
  following fixtures.
- Added backend mode metadata and credential validation for API mode.
- Added fixture-backed Go and React tests with stable UI test hooks.
- Documented responsible use and a local-only resilient UI testing strategy.
- Added Docker Compose support for running the backend and frontend together.
- Added Dockerfiles for the Go backend and React frontend.
- Added `scripts/bootstrap.sh` for installing missing local development dependencies.
- Added `scripts/dev.sh` for starting both services in a local development environment.
- Added shared frontend loading, empty, and error states for query screens.

### Changed

- Added a `--direct` bootstrap mode to skip flaky package mirrors for Go/Node/npm installs.
- Updated README setup instructions with Docker-first and local development workflows.
- Made the frontend API base URL configurable with `REACT_APP_API_BASE_URL`.
- Improved backend API responses, configuration defaults, and Twitter API error handling.
- Removed the hardcoded OAuth client secret and now read it from `CLIENT_SECRET`.

### Fixed

- Fixed local frontend startup on Linux systems with low inotify watcher limits by raising the limit during bootstrap and enabling polling in the dev script.
- Fixed Ubuntu/Debian bootstrap installs on networks where `apt` resolves package mirrors over unreachable IPv6 routes.
- Fixed stale frontend test coverage from the original Create React App scaffold.
- Fixed missing response body cleanup in Twitter API calls.
- Fixed invalid error response ordering in backend handlers.
