# templ + Datastar starter

Go and templ baseline for a GitHub template. The server renders a complete home page, a component gallery, a no-JS theme switch, shared design tokens, an in-memory Activity Board, `/healthz`, and local CSS/JS from one Go binary. It does not load Datastar yet.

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
| `make css` | Compile `assets/css/tailwind.css` into the served `assets/css/ui.css` with the pinned Tailwind CLI. Not required for `make test`. |

`make test` is the canonical check. `make test-e2e` is a production-binary smoke for BUILD-01, not a browser suite. Playwright coverage is a later milestone (M4-T2). This PR does not claim those browser tests passed.

## Run

```sh
make dev
```

Defaults:

- `ADDR=:8080`
- `BASE_URL=http://127.0.0.1:8080`

`BASE_URL` must be an absolute `http` or `https` origin with no userinfo, query, fragment, or path. Canonical links are that origin plus the page path. A filtered list keeps the normalized `q` and `category` query. The transient `created` acknowledgment is not part of the canonical URL.

```sh
curl -fsS http://127.0.0.1:8080/
curl -fsS http://127.0.0.1:8080/healthz
curl -fsS http://127.0.0.1:8080/activities
curl -fsS http://127.0.0.1:8080/activities/act-006
curl -fsS -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/assets/css/app.css
```

Production:

```sh
make build
ADDR=:8080 BASE_URL=https://example.com ./bin/server
```

The binary embeds `assets/css/tokens.css`, `assets/css/ui.css`, `assets/css/app.css`, `assets/js/app.js`, and the hashed `assets/js/shadcn-templ-*.js` behavior bundle. Changing those files requires a rebuild. There is no asset hash on the stylesheets, so static responses use a short `Cache-Control` (`max-age=300`). `assets/css/ui.css` is utilities only. It does not include Tailwind Preflight, so existing headings, paragraphs, and links keep their browser styles. `assets/css/tailwind.css` is the Tailwind entry. It is not served. `assets/css/tw-animate.css` is the vendored animation source, also not served.

## Tool pinning

| Tool | Pin | Where |
| --- | --- | --- |
| Go toolchain | 1.27.3 | `go.mod` `toolchain` |
| Go language | 1.26.0 | `go.mod` `go` |
| templ | v0.3.1100 | `go.mod` `tool` + `require` |
| shadcn-templ | v2.0.0 | `go.mod` `tool` |
| Datastar JS | v1.0.4, not served yet | M2-T1. Checksum in `docs/adr/0001-shadcn-templ-and-tokens.md` |
| Datastar Go SDK | not in this milestone | M2-T1 |
| Tailwind CLI | v4.3.4 | `make css`. linux-arm64 checksum in the ADR |
| Node.js | not used | no `package.json` |

This milestone serves the shadcn-templ v2.0.0 behavior bundle from this origin. It adds `github.com/Oudwins/tailwind-merge-go` v0.2.2, which the copied `utils` package uses to merge classes. It does not change the CSP and does not serve Datastar.

`assets/css/tokens.css` is the shared token file. The HTMX starter does not have that file yet, so byte identity is not verified. Copy this file as-is when that milestone lands. Do not edit it in only one repo.

Preset recorded in `components.json`: nova, base color neutral, lucide icons, system font stack. No remote font and no icon CDN.

## Security notes for this milestone

Responses send a strict CSP: `script-src 'self'` and `style-src 'self'`, with no `unsafe-eval` and no `unsafe-inline`. Datastar's default expression compiler needs `unsafe-eval`. A local spike of the pinned v1.0.4 bundle showed that nonce mode runs expressions without `unsafe-eval`, and that omitting the nonce is blocked. This page does not load Datastar, so it does not add a nonce. The behavior bundle is an external script on this origin, so it loads under `script-src 'self'`. An empty `nonce` attribute would block that script; the tag omits nonce until a later milestone sets one. See `docs/adr/0001-shadcn-templ-and-tokens.md`. The copied dialog overlay does not use the inline `user-select` style that this policy blocks.

The server sets `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, and `IdleTimeout`. The write timeout is fine for these short HTML and asset responses. A later streaming handler must not reuse it unchanged.

`POST /theme` and `POST /activities` are the state-changing routes. Both require a same-origin `Origin` or `Referer`. Responses use `Referrer-Policy: same-origin`, so a real same-origin form post still sends `Origin`. `no-referrer` would make the browser send `Origin: null` and the post would be rejected. A cross-site post, including `Origin: null`, is rejected. There is no session. This is the CSRF check for the theme cookie and for creating an activity, not an auth system.

The activity store is in memory. A restart drops created entries and restores the six fixtures. There is no database and no identity provider. Create fields are `title` (required, 80 characters), `body` (required, 500 characters), and `category` (`note`, `task`, or `event`). Fixture ids, titles, categories, and timestamps in `internal/activity/fixtures.go` are the contract for the HTMX starter. That repo does not have this file yet, so identity is unverified.

No secrets are read from the environment. `BASE_URL` with userinfo is rejected so credentials cannot land in the canonical link.

## Use this template

This repository is a GitHub template. Create a repo from it with the **Use this template** button, or open:

https://github.com/dlukt/templ-datastar-starter/generate

The module path is `github.com/dlukt/templ-datastar-starter`. After you create a repo from this template, change that path in `go.mod` and in the Go imports, then run `make tidy` and `make test`. Set `BASE_URL` to the public origin.

Screenshots, `COMPARISON.md`, and the full acceptance matrix are later milestones.

## What this milestone verifies

Verified here:

- `GET /` returns complete semantic HTML, including title, description, canonical URL, a server-rendered heading, the shared token stylesheet, a no-JS theme form, a `<theme-sample>` element styled from those tokens, and the component gallery.
- The gallery SSR includes a dialog, a menu, and a tooltip. Accessible names and roles are in the HTML. The tooltip sentence is also visible without opening it. The dialog overlay has no inline style.
- `POST /theme` sets an HttpOnly cookie and redirects. A later `GET /` renders `class="dark"` or `class="light"`, or no theme class for system. A `next` value is accepted only for `/`, `/activities` (optional `q` and `category`), and `/activities/{id}`.
- `GET /activities` returns a complete list with title, description, canonical URL, fixture links, and a result count. `q` and `category` filter that list through a normal GET form. Ordering is newest first, then higher id.
- `GET /activities/{id}` returns one activity with its own title, description, canonical URL, and an absolute UTC `<time datetime>`. An unknown id is a 404 HTML page.
- `POST /activities` with invalid input returns 422, keeps the submitted values, and stores nothing. A valid post returns 303 to the filtered list. A created entry that does not match the filter is acknowledged and is not inserted into that list.
- User-entered titles, details, and filter values are escaped. The HTML does not embed an activity store in a script.
- `GET /healthz` returns `200` and `ok`.
- `GET /assets/css/tokens.css`, `GET /assets/css/ui.css`, `GET /assets/css/app.css`, `GET /assets/js/app.js`, and the hashed behavior script return the repo files from the Go process.
- `go test ./...` covers those routes. The built binary smoke covers `/`, `/healthz`, `/activities`, `/activities/act-006`, and the local assets.
- No CDN URL in the document or the local assets.
- No Node production server. CSP is unchanged, with no `unsafe-eval` and no `unsafe-inline`. The new module requirement is `tailwind-merge-go` v0.2.2.
- shadcn-templ v2.0.0 components are copied into this repo. Datastar is still not served. Tailwind v4.3.4 compiled `assets/css/ui.css`.
- A local Chromium load covers keyboard open, focus, and Escape for the dialog and menu, tooltip open on focus, shared `--popover` in light and dark, and `prefers-reduced-motion` forcing the overlay duration to `0s`. That is not the Playwright suite and it did not run in CI. The same checks run at 1280px and 390px when Chromium is present. `go test` skips them when it is not.

Not verified here:

- A browser with JavaScript disabled was not driven. Filtering, creating, and detail links are normal HTML, but that path was not clicked in a browser. Refresh and Back/Forward were not driven either; they are ordinary document navigations.
- Byte identity of `tokens.css` and of the activity fixtures with the HTMX starter. Those copies do not exist there yet.
- Tooltip popup geometry, and menu box size after a morph. Keyboard open, focus, and Escape were checked locally in Chromium for this gallery. Morph after a Datastar patch is a later issue.
- Datastar, relative-time labels, and load-more. Those are later issues.
