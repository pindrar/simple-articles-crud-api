.PHONY: run tidy migrate

## run: start the local HTTP server (requires .env)
run:
	go run ./cmd/main.go

## tidy: download and tidy Go module dependencies
tidy:
	go mod tidy

## migrate: apply the SQL migration against the local DB (requires mysql CLI)
migrate:
	mysql -u$$DB_USER -p$$DB_PASSWORD $$DB_NAME < db/migrations/001_create_posts_table.up.sql

## build: compile a binary to ./bin/server
build:
	go build -o bin/server ./cmd/main.go
