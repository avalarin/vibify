# Vibify — project task runner
# Run `just` to see available commands.

# Default: list all commands
default:
    @just --list

# ── Development ──────────────────────────────────────────────────────────────

# Start local dev environment (app + postgres via docker compose)
up:
    docker compose up --build

# Start in the background
up-d:
    docker compose up -d --build

# Stop local environment
down:
    docker compose down

# Show docker compose logs
logs:
    docker compose logs -f

# ── Code quality ─────────────────────────────────────────────────────────────

# Run all linters (backend + frontend)
lint: lint-backend lint-frontend

# Run Go linter
lint-backend:
    cd backend && golangci-lint run ./...

# Run ESLint
lint-frontend:
    cd frontend && npm run lint

# Format Go code
fmt:
    cd backend && gofmt -w .
    cd backend && goimports -w -local github.com/avalarin/vibify .

# ── Build ─────────────────────────────────────────────────────────────────────

# Build Docker image locally (linux/amd64)
build:
    #!/usr/bin/env bash
    VERSION=$(cat VERSION | tr -d '[:space:]')
    COMMIT=$(git rev-parse --short HEAD)
    docker build \
      --platform linux/amd64 \
      --build-arg APP_VERSION="$VERSION" \
      --build-arg APP_COMMIT="$COMMIT" \
      -t ghcr.io/avalarin/vibify:local \
      .
    echo "Built ghcr.io/avalarin/vibify:local (version=$VERSION commit=$COMMIT)"

# ── Deploy ────────────────────────────────────────────────────────────────────

# Deploy to production server.
# Requires: DEPLOY_SSH_HOST env var (optionally DEPLOY_SSH_USER, default: root)
# Example: DEPLOY_SSH_HOST=1.2.3.4 just deploy
deploy:
    ./deploy/deploy.sh
