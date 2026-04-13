# Deploying Vibify

This document explains how to set up a server and deploy Vibify using `just deploy`.

The deploy flow: build a `linux/amd64` Docker image locally → push to GHCR → SSH into the server → blue-green container swap (health-checked before the old container is removed).

---

## Prerequisites

### Local machine

- Docker with buildx (`docker buildx version`)
- [`just`](https://github.com/casey/just) task runner
- SSH key access to the target server

### Server

- Ubuntu 22.04+ (or any modern Linux)
- Docker installed: https://docs.docker.com/engine/install/ubuntu/
- Inbound ports open: 80, 443 (reverse proxy), 22 (SSH)

---

## One-time server setup

SSH into the server and run the following **once**.

### 1. Ensure the `webserver` Docker network exists

Vibify joins the existing `webserver` network where your reverse proxy (nginx/Caddy) runs.

```bash
docker network create webserver   # skip if already exists
```

### 2. Ensure PostgreSQL is reachable from Docker containers

PostgreSQL runs separately. Make sure the `DB_URL` you set in step 4 is reachable from inside the `webserver` Docker network. Common options:

- If postgres runs on the **host**: use `host.docker.internal` (works on Docker Desktop) or the server's LAN IP. On Linux you may need `--add-host=host.docker.internal:host-gateway` — handled automatically via `NETWORK=webserver` if the network has host access.
- If postgres runs as another **Docker container**: make sure it is attached to the `webserver` network and use its container name in `DB_URL`.

### 3. Create the deploy directory

```bash
mkdir -p /opt/vibify
```

### 4. Create the app secrets file

Secrets are stored in a Docker volume (`vibify`) so they are never on the host filesystem in a predictable path and are not committed to git.

Create the volume (if not already done):
```bash
docker volume create vibify-data
```

Write `app.env` into the volume:
```bash
docker run --rm -it -v vibify-data:/vol alpine vi /vol/app.env
```

Use **DSN format** for `DB_URL` — no URL-encoding needed, passwords with special characters work as-is:
```ini
DB_URL=host=YOUR_DB_HOST port=5432 user=YOUR_DB_USER password=YOUR_PASSWORD dbname=vibify sslmode=require sslrootcert=/app/data/certs/ca-certificate.crt
PUBLIC_BASE_URL=https://your-domain.com
ADMIN_PASSWORD=YOUR_ADMIN_PASSWORD
PORT=8080
```

Notes:
- `DB_URL` — DSN key=value format; `sslrootcert` path is inside the container (`/app/data` = volume `vibify-data`)
- `PUBLIC_BASE_URL` — your public HTTPS domain (used in MCP URLs shown to users)
- `ADMIN_PASSWORD` — the password for the admin panel; set before first deploy (admin user is seeded on first boot)
- Omit `sslmode` and `sslrootcert` if your postgres doesn't require SSL

### 5. Set up a reverse proxy

The app container is on `webserver` and is reached by its container name `vibify:8080`.
No host port is bound — the reverse proxy routes traffic.

**Caddy** (`/etc/caddy/Caddyfile`):
```
your-domain.com {
    reverse_proxy vibify:8080
}
```

Run Caddy in the same Docker network:
```bash
docker run -d \
  --name caddy \
  --network webserver \
  --restart unless-stopped \
  -p 80:80 -p 443:443 \
  -v caddy-data:/data \
  -v /etc/caddy/Caddyfile:/etc/caddy/Caddyfile \
  caddy:2-alpine
```

---

## One-time local setup

### Log into GitHub Container Registry

Create a GitHub Personal Access Token with `write:packages` scope at
https://github.com/settings/tokens, then:

```bash
echo "YOUR_PAT" | docker login ghcr.io -u YOUR_GITHUB_USERNAME --password-stdin
```

---

## Deploying

### First deploy

```bash
DEPLOY_SSH_HOST=your-server-ip just deploy
```

If your SSH user is not `root`:
```bash
DEPLOY_SSH_HOST=your-server-ip DEPLOY_SSH_USER=ubuntu just deploy
```

### Subsequent deploys

Same command. The script:
1. Checks for uncommitted changes (blocks if dirty)
2. Builds `ghcr.io/avalarin/vibify:<version>-<commit>` for `linux/amd64`
3. Pushes to GHCR
4. Copies `deploy/docker-prod.env` and `deploy/docker-rollout.sh` to `/opt/vibify/` on the server
5. Starts the new container on `webserver` with secrets from `/opt/vibify/app.env`
6. Waits up to 60s for the Docker `HEALTHCHECK` to pass (`GET /health`)
7. Removes the old container, renames the new one to `vibify`
8. If health check fails: old container keeps running, new one is removed

### Bumping the version

Edit `VERSION` before deploying a notable release:

```bash
echo "0.2.0" > VERSION
git add VERSION && git commit -m "Bump version to 0.2.0"
just deploy
```

---

## Updating server config

To change `PUBLIC_BASE_URL`, `ADMIN_PASSWORD`, or `DB_URL`, edit `/opt/vibify/app.env` on the server and redeploy:

```bash
# On the server:
nano /opt/vibify/app.env

# Then locally:
DEPLOY_SSH_HOST=your-server-ip just deploy
```

---

## Useful server commands

```bash
# View live logs
docker logs -f vibify

# Check health
curl http://localhost:8080/health   # from the server (if direct access)
curl https://your-domain.com/health # from anywhere

# Restart the app (without redeploying)
docker restart vibify

# Connect to postgres
docker exec -it vibify-db psql -U vibify -d vibify

# View all containers
docker ps
```

---

## Rollback

Every deploy produces a uniquely tagged image (`version-commit`).
To roll back, re-run rollout manually on the server with the previous tag:

```bash
# On the server:
/opt/vibify/docker-rollout.sh \
  --env /opt/vibify/docker-prod.env \
  --image ghcr.io/avalarin/vibify:0.1.0-abc1234
```

Find previous tags in your GHCR package page:
`https://github.com/users/avalarin/packages/container/vibify/versions`
