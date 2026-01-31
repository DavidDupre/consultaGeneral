APP_NAME ?= ms-consultaGeneral
APP_PORT ?= 8082
GO_VERSION ?= 1.22

.PHONY: run build test tidy lint
.PHONY: docker-up docker-down docker-logs docker-restart docker-clean

run:
	APP_PORT=$(APP_PORT) go run ./cmd/server

build:
	go build -o bin/$(APP_NAME) ./cmd/server

test:
	go test ./...

tidy:
	go mod tidy

lint:
	golangci-lint run ./...

# Docker Compose commands
docker-up:
	docker compose up -d --build

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f

docker-restart:
	docker compose restart

docker-clean:
	docker compose down -v

.DEFAULT_GOAL := run
