.PHONY: dev build test test-e2e generate fmt tidy

.DEFAULT_GOAL := test

generate:
	go tool templ generate

fmt: generate
	go tool templ fmt .
	gofmt -w .

tidy:
	go mod tidy

dev: generate
	go run ./cmd/server

build: generate
	mkdir -p bin
	go build -o bin/server ./cmd/server

test: generate
	go test ./...

test-e2e: build
	go test -tags e2e -count=1 ./tests/e2e
