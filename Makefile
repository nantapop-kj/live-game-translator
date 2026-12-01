.PHONY: run run-mock build test vet

run:
	go run ./cmd/translator -config configs/config.json

run-mock:
	go run ./cmd/translator -config configs/config.mock.json

build:
	go build -o bin/live-game-translator ./cmd/translator

test:
	go test -race ./...

vet:
	go vet ./...
