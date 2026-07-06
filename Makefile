.PHONY: run build test test-integration lint up down

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./... -v

test-integration:
	DATABASE_URL=$${DATABASE_URL:-postgres://notify:notify@localhost:5433/notifydb?sslmode=disable} \
		go test -tags=integration ./... -v

lint:
	gofmt -l .
	go vet ./...

up:
	docker compose up -d postgres

down:
	docker compose down -v
