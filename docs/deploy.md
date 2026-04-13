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

### 1. Create the Docker network

All Vibify containers (app + postgres) communicate over a shared network.
If you use nginx/Caddy as a reverse proxy, add it to the same network.

```bash
docker network create vibify-network
```

### 2. Start PostgreSQL

```bash
docker run -d \
  --name vibify-db \
  --network vibify-network \
  --restart unless-stopped \
  -v vibify-pgdata:/var/lib/postgresql/data \
  -e POSTGRES_USER=vibify \
  -e POSTGRES_PASSWORD=CHANGE_ME \
  -e POSTGRES_DB=vibify \
  postgres:16-alpine
```

Replace `CHANGE_ME` with a strong password. The volume `vibify-pgdata` persists data across deploys.

### 3. Create the deploy directory

```bash
mkdir -p /opt/vibify
```

### 4. Create the app secrets file

This file is **never committed to git**. It lives only on the server.

```bash
cat > /opt/vibify/app.env << 'EOF'
DB_URL=postgres://vibify:CHANGE_ME@vibify-db:5432/vibify?sslmode=disable
PUBLIC_BASE_URL=https://your-domain.com
ADMIN_PASSWORD=CHANGE_ME_ADMIN
PORT=8080
EOF

chmod 600 /opt/vibify/app.env
```

Fill in:
- `DB_URL` — use the same password as set in step 2
- `PUBLIC_BASE_URL` — your public HTTPS domain (used in MCP URLs shown to users)
- `ADMIN_PASSWORD` — the password for the admin panel

### 5. Set up a reverse proxy

The app container is on `vibify-network` and is reached by its container name `vibify:8080`.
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
  --network vibify-network \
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
5. Starts the new container on `vibify-network` with secrets from `/opt/vibify/app.env`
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
