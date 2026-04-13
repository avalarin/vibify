#!/usr/bin/env bash
set -euo pipefail

# Deploy Vibify to a remote server.
#
# Workflow:
#   1. Pre-flight: clean git tree, required env vars set.
#   2. Build a linux/amd64 Docker image tagged with version + commit.
#   3. Push to GitHub Container Registry (ghcr.io).
#   4. Copy deploy files to the server via scp.
#   5. Run docker-rollout.sh on the server via ssh.
#
# Prerequisites:
#   - Docker running locally with buildx (multi-platform support).
#   - Logged into GHCR:
#       echo "<PAT>" | docker login ghcr.io -u <github-username> --password-stdin
#   - SSH access to the server (key-based auth recommended).
#   - Server already set up (see docs/deploy.md).
#
# Required env vars:
#   DEPLOY_SSH_HOST   IP or hostname of the target server
#
# Optional env vars:
#   DEPLOY_SSH_USER   SSH user (default: root)

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DEPLOY_DIR="$(cd "$(dirname "$0")" && pwd)"

IMAGE="ghcr.io/avalarin/vibify"

DEPLOY_SSH_HOST="${DEPLOY_SSH_HOST:-}"
DEPLOY_SSH_USER="${DEPLOY_SSH_USER:-root}"

# ---------- pre-flight ----------

if [ -z "$DEPLOY_SSH_HOST" ]; then
  echo "ERROR: DEPLOY_SSH_HOST is not set."
  echo "Export it or pass inline: DEPLOY_SSH_HOST=1.2.3.4 just deploy"
  exit 1
fi

if ! git -C "$REPO_ROOT" diff --quiet || ! git -C "$REPO_ROOT" diff --cached --quiet; then
  echo "ERROR: Git working tree has uncommitted changes. Commit or stash before deploying."
  git -C "$REPO_ROOT" status --short
  exit 1
fi

APP_VERSION="$(cat "${REPO_ROOT}/VERSION" | tr -d '[:space:]')"
COMMIT_SHA="$(git -C "$REPO_ROOT" rev-parse --short HEAD)"
IMAGE_TAG="${APP_VERSION}-${COMMIT_SHA}"
FULL_IMAGE="${IMAGE}:${IMAGE_TAG}"

echo "Version: ${APP_VERSION}"
echo "Commit:  ${COMMIT_SHA}"
echo "Image:   ${FULL_IMAGE}"
echo "Host:    ${DEPLOY_SSH_USER}@${DEPLOY_SSH_HOST}"
echo ""

# ---------- build & push ----------

echo "==> Building Docker image (linux/amd64)..."
docker build \
  --platform linux/amd64 \
  --build-arg APP_VERSION="${APP_VERSION}" \
  --build-arg APP_COMMIT="${COMMIT_SHA}" \
  -t "${FULL_IMAGE}" \
  -f "${REPO_ROOT}/Dockerfile" \
  "${REPO_ROOT}"

echo ""
echo "==> Pushing to GHCR..."
docker push "${FULL_IMAGE}"

# ---------- deploy via SSH ----------

REMOTE_DIR="/opt/vibify"

echo ""
echo "==> Copying deploy files to server..."
scp \
  "${DEPLOY_DIR}/docker-prod.env" \
  "${DEPLOY_DIR}/docker-rollout.sh" \
  "${DEPLOY_SSH_USER}@${DEPLOY_SSH_HOST}:${REMOTE_DIR}/"

echo ""
echo "==> Running rollout on ${DEPLOY_SSH_USER}@${DEPLOY_SSH_HOST}..."
ssh "${DEPLOY_SSH_USER}@${DEPLOY_SSH_HOST}" \
  "chmod +x ${REMOTE_DIR}/docker-rollout.sh && \
   ${REMOTE_DIR}/docker-rollout.sh \
     --env  ${REMOTE_DIR}/docker-prod.env \
     --image '${FULL_IMAGE}'"

echo ""
echo "Done! ${FULL_IMAGE} is live on ${DEPLOY_SSH_HOST}"
