#!/usr/bin/env bash
set -euo pipefail

# Roll out a new Vibify Docker image using a blue-green swap.
#
# Strategy:
#   1. Pull and start the new container alongside the old one (same network, no port binding —
#      routing is handled by the reverse proxy via container name on the Docker network).
#   2. Wait for the Docker HEALTHCHECK to report "healthy".
#   3. Stop and remove the old container, rename the new one.
#   4. If health check fails, remove the new container; the old one keeps running.
#
# Usage:
#   ./docker-rollout.sh --env <path> --image <image>
#
# Options:
#   --env    Path to env file (CONTAINER_NAME, NETWORK, APP_ENV_FILE, etc.)
#   --image  Full image reference (e.g. ghcr.io/avalarin/vibify:0.1.0-abc1234)

# ---------- parse arguments ----------

ENV_FILE=""
IMAGE=""

while [ $# -gt 0 ]; do
  case "$1" in
    --env)   ENV_FILE="$2"; shift 2 ;;
    --image) IMAGE="$2"; shift 2 ;;
    *) echo "Unknown option: $1"; exit 1 ;;
  esac
done

if [ -z "$ENV_FILE" ] || [ -z "$IMAGE" ]; then
  echo "Usage: docker-rollout.sh --env <path> --image <image>"
  exit 1
fi

if [ ! -f "$ENV_FILE" ]; then
  echo "ERROR: Env file not found at ${ENV_FILE}"
  exit 1
fi

# Load container config
# shellcheck source=/dev/null
source "$ENV_FILE"

if [ -z "${CONTAINER_NAME:-}" ]; then
  echo "ERROR: CONTAINER_NAME not set in ${ENV_FILE}"
  exit 1
fi

NEW_CONTAINER="${CONTAINER_NAME}-new"

# ---------- deploy ----------

echo "Pulling image: ${IMAGE}"
docker pull "$IMAGE"

# Build docker run arguments
RUN_ARGS=(-d --name "$NEW_CONTAINER" --restart "${RESTART_POLICY:-unless-stopped}")

if [ -n "${NETWORK:-}" ]; then
  RUN_ARGS+=(--network "$NETWORK")
fi

# Pass the secrets env file into the container
if [ -n "${APP_ENV_FILE:-}" ]; then
  if [ ! -f "$APP_ENV_FILE" ]; then
    echo "ERROR: APP_ENV_FILE not found at ${APP_ENV_FILE}"
    echo "Create it with DB_URL, PUBLIC_BASE_URL, ADMIN_PASSWORD, PORT."
    exit 1
  fi
  RUN_ARGS+=(--env-file "$APP_ENV_FILE")
fi

# Start new container alongside the old one
echo "Starting new container: ${NEW_CONTAINER}"
docker run "${RUN_ARGS[@]}" "$IMAGE"

# ---------- health check ----------
# Wait for Docker's built-in HEALTHCHECK to report "healthy".

echo "Waiting for health check (up to 60s)..."
HEALTHY=false
for i in $(seq 1 12); do
  STATUS=$(docker inspect --format='{{.State.Health.Status}}' "$NEW_CONTAINER" 2>/dev/null || echo "unknown")
  echo "  Attempt ${i}/12: status=${STATUS}"
  if [ "$STATUS" = "healthy" ]; then
    HEALTHY=true
    break
  fi
  sleep 5
done

if [ "$HEALTHY" = false ]; then
  echo "ERROR: Health check failed after 60s (last status: ${STATUS})"
  echo "--- New container logs ---"
  docker logs --tail 50 "$NEW_CONTAINER"
  echo "--- Removing failed container ---"
  docker rm -f "$NEW_CONTAINER"
  echo "Old container is still running."
  exit 1
fi

echo "Health check passed."

# ---------- swap ----------

echo "Swapping containers..."
docker rm -f "$CONTAINER_NAME" 2>/dev/null || true
docker rename "$NEW_CONTAINER" "$CONTAINER_NAME"

# Clean up dangling images
docker image prune -f

echo ""
echo "Done! Deployed ${IMAGE} as ${CONTAINER_NAME}"
