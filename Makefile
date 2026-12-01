.PHONY: run run-mock build test cover vet

run:
	go run ./cmd/translator -config configs/config.json

run-mock:
	go run ./cmd/translator -config configs/config.mock.json

build:
	go build -o bin/live-game-translator ./cmd/translator

test:
	go test -race ./...

cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

vet:
	go vet ./...
