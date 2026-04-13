.PHONY: lint lint-backend lint-frontend build

lint: lint-backend lint-frontend

lint-backend:
	cd backend && golangci-lint run ./...

lint-frontend:
	cd frontend && npm run lint

build:
	docker compose build
