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
RUN cd backend && CGO_ENABLED=0 GOOS=linux go build -o /vibify ./cmd/server

# Stage 3: Minimal runtime
FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/*
COPY --from=backend-builder /vibify /usr/local/bin/vibify
EXPOSE 8080
CMD ["vibify"]
