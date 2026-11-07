.PHONY: dev dev-watch build test test-e2e generate fmt tidy css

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

# Optional Air hot-restart workflow; plain `make dev` requires no extra tool.
# Air is not a production dependency and the browser proxy stays off (nonce CSP).
dev-watch:
	@command -v air >/dev/null 2>&1 || { echo 'Air is not installed. Run: go install github.com/air-verse/air@v1.67.4'; exit 1; }
	air -c .air.toml

build: generate
	mkdir -p bin
	go build -o bin/server ./cmd/server

test: generate
	go test ./...

test-e2e: build
	go test -tags e2e -count=1 ./tests/e2e

# Rebuild Tailwind utilities into the served stylesheet.
# Not part of make test. The committed assets/css/ui.css is what the binary embeds.
# Pin: Tailwind CSS v4.3.4 standalone CLI.
# linux-arm64 sha256 f6d7baae1d350ed3a2defe98d0b5cc58e37400c0173b2e38d42f690ccc4bbfe1
# https://github.com/tailwindlabs/tailwindcss/releases/download/v4.3.4/tailwindcss-linux-arm64
css:
	tailwindcss -i assets/css/tailwind.css -o assets/css/ui.css --minify
	python3 -c 'import pathlib; p=pathlib.Path("assets/css/ui.css"); t=p.read_text(); s=t.find("/*!"); e=t.find("*/", s); p.write_text((t[:s]+t[e+2:]) if 0<=s<e else t)'
