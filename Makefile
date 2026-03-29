.PHONY: build run dev test lint docs migrate-up migrate-down

BINARY=bin/api
MAIN=./src/cmd/api

build:
	go build -o $(BINARY) $(MAIN)

run: build
	./$(BINARY)

dev:
	go run $(MAIN)

test:
	go test ./src/... -count=1 -timeout 60s

lint:
	golangci-lint run

docs:
	swag init -g src/cmd/api/main.go -o src/docs

migrate-up:
	migrate -path migrations -database "$(DB_DSN)" up

migrate-down:
	migrate -path migrations -database "$(DB_DSN)" down 1

tidy:
	go mod tidy
