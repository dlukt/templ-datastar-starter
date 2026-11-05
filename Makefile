.PHONY: dev build test test-e2e generate fmt tidy css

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

# Rebuild Tailwind utilities. Not part of make test or the production binary.
# Pin: Tailwind CSS v4.3.4 standalone CLI.
# linux-arm64 sha256 f6d7baae1d350ed3a2defe98d0b5cc58e37400c0173b2e38d42f690ccc4bbfe1
# https://github.com/tailwindlabs/tailwindcss/releases/download/v4.3.4/tailwindcss-linux-arm64
css:
	tailwindcss -i assets/css/tailwind.css -o bin/tailwind.css --minify
