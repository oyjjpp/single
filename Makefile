.PHONY: deps up down migrate build-frontend build-server build test run-server run-frontend tidy

deps:
	docker compose up -d

up: deps
	@echo "MySQL and Redis are starting. Wait until they are healthy."

down:
	docker compose down

tidy:
	go mod tidy

build-frontend:
	cd frontend/admin && npm ci && npm run build

build-server: 
	go build -o bin/admin-server ./cmd/server

build: build-frontend build-server

test:
	go test ./cmd/... ./internal/... ./migrations ./web/...

run-server:
	go run ./cmd/server

run-frontend:
	cd frontend/admin && npm run dev
