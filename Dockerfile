# Stage 1: Build frontend
FROM node:22-alpine AS frontend-builder
WORKDIR /app
COPY frontend/package*.json ./frontend/
RUN cd frontend && npm ci
COPY frontend/ ./frontend/
RUN cd frontend && npm run build

# Stage 2: Build backend
FROM golang:1.23-alpine AS backend-builder
WORKDIR /app
COPY backend/go.mod backend/go.sum ./backend/
RUN cd backend && go mod download
COPY backend/ ./backend/
# Copy compiled frontend into backend's static directory for embedding
COPY --from=frontend-builder /app/frontend/dist ./backend/internal/handler/static/
ARG APP_VERSION=dev
ARG APP_COMMIT=unknown
RUN cd backend && CGO_ENABLED=0 GOOS=linux \
    go build \
    -ldflags="-X main.Version=${APP_VERSION} -X main.Commit=${APP_COMMIT}" \
    -o /vibify ./cmd/server

# Stage 3: Minimal runtime
FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y ca-certificates curl && rm -rf /var/lib/apt/lists/*
COPY --from=backend-builder /vibify /usr/local/bin/vibify
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=20s --retries=3 \
  CMD curl -sf http://localhost:${PORT:-8080}/health || exit 1
CMD ["vibify"]
