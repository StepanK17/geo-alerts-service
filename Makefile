.PHONY: help test test-unit run run-mock migrate-up migrate-down docker-up docker-down lint

help:
	@echo "Targets:"
	@echo "  test         Run all tests"
	@echo "  test-unit    Run unit tests only (internal/service)"
	@echo "  run          Run API server"
	@echo "  run-mock     Run webhook mock server"
	@echo "  migrate-up   Apply DB migrations (DB_DSN required)"
	@echo "  migrate-down Roll back DB migrations (DB_DSN required)"
	@echo "  docker-up    Start docker compose services"
	@echo "  docker-down  Stop docker compose services"

test:
	GOCACHE=$$(pwd)/.gocache go test ./...

test-unit:
	GOCACHE=$$(pwd)/.gocache go test ./internal/service/...

run:
	go run ./cmd/api

run-mock:
	go run ./cmd/webhook-mock

migrate-up:
	@test -n "$(DB_DSN)" || (echo "DB_DSN is required"; exit 1)
	go run ./cmd/migrator -path ./migrations -database "$(DB_DSN)" up

migrate-down:
	@test -n "$(DB_DSN)" || (echo "DB_DSN is required"; exit 1)
	go run ./cmd/migrator -path ./migrations -database "$(DB_DSN)" down

docker-up:
	docker compose up --build

docker-down:
	docker compose down
