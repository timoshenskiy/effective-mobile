.PHONY: tidy build test cover swag run up down logs

GO       ?= go
BIN_DIR  ?= bin

tidy:
	$(GO) mod tidy

build:
	$(GO) build -trimpath -ldflags="-s -w" -o $(BIN_DIR)/api ./cmd/api

test:
	$(GO) test -race -count=1 ./...

cover:
	$(GO) test -race -count=1 -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html

swag:
	swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal

up:
	docker compose up --build

down:
	docker compose down -v

logs:
	docker compose logs -f api
