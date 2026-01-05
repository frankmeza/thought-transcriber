.PHONY: run dev build test migrate-up migrate-down

run:
	go run main.go

dev:
	@if [ -f .env ]; then \
		set -a && . ./.env && set +a && go run main.go; \
	else \
		echo "Error: .env file not found. Copy .env.example to .env and add your API keys."; \
		exit 1; \
	fi

build:
	go build -o bin/api main.go

test:
	go test ./...

migrate-up:
	psql $(DATABASE_URL) -f migrations/001_init_schema.sql

migrate-down:
	psql $(DATABASE_URL) -c "DROP TABLE IF EXISTS formats CASCADE; DROP TABLE IF EXISTS transcriptions CASCADE; DROP TABLE IF EXISTS recordings CASCADE;"

deps:
	go mod download
	go mod tidy
