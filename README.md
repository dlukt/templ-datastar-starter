# templ + Datastar starter

Go and templ baseline for a GitHub template. This milestone serves a complete HTML page, `/healthz`, and local CSS/JS from one Go binary. It does not yet include the Activity Board, shared design tokens, or Datastar.

`SPEC.md` is the shared contract. `PLAN.md` is the implementation plan. Do not weaken either to make a task pass.

## Prerequisites

Go is the only runtime. The `go` line in `go.mod` is 1.26.0; the pinned toolchain is Go 1.27.3. A newer Go toolchain downloads that version automatically.

templ is not a separate install. `go.mod` pins `github.com/a-h/templ/cmd/templ` at v0.3.1100, and the Make targets call `go tool templ`.

Node.js is not used. There is no production Node server and no `package.json`.

## Commands

| Command | What it does |
| --- | --- |
| `make dev` | Generate templ, then `go run ./cmd/server` |
| `make build` | Generate templ and write `bin/server` |
| `make test` | Generate templ, then `go test ./...` |
| `make test-e2e` | Build `bin/server` and HTTP-smoke the binary |
| `make fmt` | `templ fmt` and `gofmt` |
| `make tidy` | `go mod tidy` |

`make test` is the canonical check. `make test-e2e` is a production-binary smoke for BUILD-01, not a browser suite. Playwright coverage is a later milestone (M4-T2). This PR does not claim those browser tests passed.

## Run

```sh
make dev
```

Defaults:

- `ADDR=:8080`
- `BASE_URL=http://127.0.0.1:8080`

`BASE_URL` must be an absolute `http` or `https` origin with no userinfo, query, fragment, or path. The home page canonical link is that origin plus `/`.

```sh
curl -fsS http://127.0.0.1:8080/
curl -fsS http://127.0.0.1:8080/healthz
curl -fsS -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/assets/css/app.css
```

Production:

```sh
make build
ADDR=:8080 BASE_URL=https://example.com ./bin/server
```

The binary embeds `assets/css/app.css` and `assets/js/app.js`. Changing those files requires a rebuild. There is no asset hash yet, so static responses use a short `Cache-Control` (`max-age=300`).

## Tool pinning

| Tool | Pin | Where |
| --- | --- | --- |
| Go toolchain | 1.27.3 | `go.mod` `toolchain` |
| Go language | 1.26.0 | `go.mod` `go` |
| templ | v0.3.1100 | `go.mod` `tool` + `require` |
| Datastar JS | not in this milestone | M2-T1 |
| Datastar Go SDK | not in this milestone | M2-T1 |
| Tailwind / shadcn-templ | not in this milestone | M1-T2 |
| Node.js | not used | no `package.json` |

`assets/css/app.css` is a baseline stylesheet only. The shared byte-identical `tokens.css` belongs to M1-T2.

## Security notes for this milestone

Responses send a strict CSP: `script-src 'self'` and `style-src 'self'`, with no `unsafe-eval` and no `unsafe-inline`. Datastar's default expression compiler needs `unsafe-eval`; that is intentionally not enabled. Nonce CSP is a later compatibility gate, not a silent exception here.

The server sets `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, and `IdleTimeout`. The write timeout is fine for these short HTML and asset responses. A later streaming handler must not reuse it unchanged.

No secrets are read from the environment. `BASE_URL` with userinfo is rejected so credentials cannot land in the canonical link.

## Use this template

This repository is a GitHub template. Create a repo from it with the **Use this template** button, or open:

https://github.com/dlukt/templ-datastar-starter/generate

The module path is `github.com/dlukt/templ-datastar-starter`. After you create a repo from this template, change that path in `go.mod` and in the Go imports, then run `make tidy` and `make test`. Set `BASE_URL` to the public origin.

Screenshots, `COMPARISON.md`, and the full acceptance matrix are later milestones.

## What this milestone verifies

Verified here:

- `GET /` returns complete semantic HTML, including title, description, canonical URL, and a server-rendered heading.
- `GET /healthz` returns `200` and `ok`.
- `GET /assets/css/app.css` and `GET /assets/js/app.js` return the repo files from the Go process.
- `go test ./...` and the built binary smoke cover those routes.
- No CDN URL in the document or the local assets.
- No Node production server.

Not verified here:

- Browser execution with JavaScript disabled. The HTML contains the content without a script, but Playwright has not run.
- Activity Board routes, design tokens, Datastar, and SSE.
