# templ + Datastar starter

Go and templ baseline for a GitHub template. The server renders a complete home page, a component gallery, a no-JS theme switch, shared design tokens, an in-memory Activity Board, `/healthz`, and local CSS/JS from one Go binary. The pinned Datastar core bundle is served from this origin. Optional independent Datastar Core extensions demonstrate URL sync, SSR navigation, browser storage, media-query signals and intersection visibility without introducing an application JavaScript controller. GET filters are now progressively enhanced; create actions still use ordinary POST and redirects.

`SPEC.md` is the standalone contract. `PLAN.md` is the implementation plan. Do not weaken either to make a task pass.

## Prerequisites

Go is the only runtime. The `go` line in `go.mod` is 1.26.0; the pinned toolchain is Go 1.27.4. A newer Go toolchain downloads that version automatically.

templ is not a separate install. `go.mod` pins `github.com/a-h/templ/cmd/templ` at v0.3.1100, and the Make targets call `go tool templ`.

Node.js is not used. There is no production Node server and no `package.json`.

## Commands

| Command | What it does |
| --- | --- |
| `make dev` | Generate templ, then `go run ./cmd/server` (no additional development tools) |
| `make dev-watch` | Optional Air live Go-server restart with automatic templ regeneration |
| `make build` | Generate templ and write `bin/server` |
| `make test` | Generate templ, then `go test ./...` |
| `make test-e2e` | Build `bin/server` and HTTP-smoke the binary |
| `make fmt` | `templ fmt` and `gofmt` |
| `make tidy` | `go mod tidy` |
| `make css` | Compile `assets/css/tailwind.css` into the served `assets/css/ui.css` with the pinned Tailwind CLI. Not required for `make test`. |

`make test` is the canonical check. `make test-e2e` is a production-binary smoke for BUILD-01, not a browser suite. Chromium/CDP regression tests live in `internal/http/*_browser_test.go` and run with `go test ./...` when Chromium is available; otherwise they skip. `make test-e2e` remains the production-binary HTTP smoke, not the Chromium suite.

## Run

```sh
make dev
```

### Optional hot restart during development (Air)

Air is a **development-only** tool; it is not required by a freshly generated
project, the Go tests, or the production binary. Install the pinned version
once, then use the optional watcher:

```sh
go install github.com/air-verse/air@v1.67.4
make dev-watch
```

Ensure `$(go env GOPATH)/bin` is on your `PATH` to run the installed `air`.
The checked-in `.air.toml` rebuilds and restarts the Go server whenever
non-test `.go` or `.templ` sources, embedded JavaScript/CSS or Go module
metadata change. It runs `go tool templ generate` before each build and
ignores generated `*_templ.go` files to prevent rebuild loops. Restart
artifacts go into ignored `.air-tmp/`.

The project serves **embedded** JS/CSS, so an Air restart is needed for
changes to served assets. The Tailwind *source* CSS still requires
`make css` (with the separately installed pinned standalone Tailwind CLI);
that command updates `assets/css/ui.css`, which Air then rebuilds.

**Browser reload:** Air's optional proxy currently injects a nonce-less
inline script. That conflicts with this template's strict nonce-based CSP.
We deliberately disable the proxy; Air hot-restarts the server, and you
refresh the browser manually. Do not weaken the CSP with `unsafe-inline`
for development convenience. The original `make dev` remains available
without Air.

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

The binary embeds `assets/css/tokens.css`, `assets/css/ui.css`, `assets/css/app.css`, `assets/js/app.js`, `assets/js/datastar.js`, the modules under `assets/js/extensions/`, and the hashed `assets/js/shadcn-templ-*.js` behavior bundle. Changing those files requires a rebuild. There is no asset hash on the stylesheets or on `datastar.js`, so static responses use a short `Cache-Control` (`max-age=300`). `assets/css/ui.css` is utilities only. It does not include Tailwind Preflight, so existing headings, paragraphs, and links keep their browser styles. `assets/css/tailwind.css` is the Tailwind entry. It is not served. `assets/css/tw-animate.css` is the vendored animation source, also not served.

## Tool pinning

| Tool | Pin | Where |
| --- | --- | --- |
| Go toolchain | 1.27.4 | `go.mod` `toolchain` |
| Go language | 1.26.0 | `go.mod` `go` |
| templ | v0.3.1100 | `go.mod` `tool` + `require` |
| shadcn-templ | v2.0.0 | `go.mod` `tool` |
| Datastar JS | v1.0.4 core, served from `/assets/js/datastar.js` | Checksums in `docs/adr/0002-datastar-request-contract.md` |
| Datastar Go SDK | v1.2.2 | `go.mod` |
| Tailwind CLI | v4.3.4 | `make css`. linux-arm64 checksum in the ADR |
| Node.js | not used | no `package.json` |

This server serves the shadcn-templ v2.0.0 behavior bundle and the Datastar v1.0.4 core bundle from this origin. It adds `github.com/Oudwins/tailwind-merge-go` v0.2.2, which the copied `utils` package uses to merge classes, and `github.com/starfederation/datastar-go` v1.2.2, which frames SSE patches. It does not enable SDK compression.

`assets/css/tokens.css` is this starter's authoritative token file. Components and application styles should reuse those semantic tokens.

Preset recorded in `components.json`: nova, base color neutral, lucide icons, system font stack. No remote font and no icon CDN.

## Optional Datastar extensions

`assets/js/extensions/query.js` registers the `data-dsx-query` attribute with the
existing local Datastar core. It synchronizes **explicitly selected client-only
scalar signals** with query parameters using `replaceState` and `popstate`.
It has no Node/bundler dependency and does not modify `assets/js/app.js`.

It must **not** be used to mirror server-owned Activity Board filters: browser
history alone cannot refresh SSR results. The extension is opt-out by removing
its module script tag, and inert without `data-dsx-query` markup.
The separate `data-dsx-navigate` extension progressively enhances GET forms using Datastar's own SSE client, commits server-authored canonical URLs after successful patches, and reloads a full SSR document on Back/Forward. The Activity Board enables it for search filters only.

`data-dsx-persist` is a third, independent, optional ES module. It stores **explicitly selected non-sensitive scalar UI signals** in `localStorage` or `sessionStorage`, with application namespaces and safe recovery from invalid or unavailable storage. It must not persist server-owned filters, credentials or private data.

`data-dsx-media` is the fourth, standalone module. It maps CSS media queries
(e.g. dark-color-scheme preference, reduced motion and viewport breakpoints)
to explicitly declared boolean Datastar signals. It updates automatically,
cleans up listeners on DOM removal, and does not change the server's theme
cookie, browser history or stored preferences.

`data-dsx-intersect` is the fifth optional extension. It maps viewport
visibility to a predeclared boolean signal, supports once-only latching,
percent thresholds and pixel root margin, and cleans up the observer when
its owner is removed. The pinned Datastar Core already has
`data-on-intersect` for fetch/actions; do not duplicate its HTTP client
for infinite scroll.

See [docs/extensions.md](docs/extensions.md) for syntax, limitations and
security considerations.

The optional `data-dsx-scroll` module exposes explicitly selected window or
container position, range, direction and hysteretic threshold signals for
applications built from this template. It uses passive listeners, frame
coalescing and lifecycle cleanup; it is inert without its attribute. See the
[scroll-state contract](docs/extensions.md#data-dsx-scroll--observable-windowcontainer-state)
and [ADR 0006](docs/adr/0006-scroll-observation.md). CSS sticky positioning and
scroll timelines remain useful alternatives for appearance alone.

The optional `data-dsx-debounce` module publishes explicitly named scalar
source state to a separate output after a quiet period. It observes changes
from controls, computed values, programmatic code and SSE patches, and cancels
pending work on changes or DOM reconfiguration/removal. See the
[derived-state contract](docs/extensions.md#data-dsx-debounce--derived-scalar-state)
and [ADR 0003](docs/adr/0003-debounced-signal-state.md). Core's event debounce
remains the simpler choice for one input action.

The optional `data-dsx-clipboard` module binds a native copy button to an
explicit public plain-text source and a live status. It gives share URLs and
multiline snippets the same gesture, permission and morph handling. The
server-rendered source stays selectable for manual copy. See the
[copy contract](docs/extensions.md#data-dsx-clipboard--copy-explicit-public-text)
and [ADR 0004](docs/adr/0004-user-initiated-clipboard.md).

The optional `data-dsx-shortcut` module binds a small set of keys to Datastar
expressions within an explicit focus scope. It leaves native controls,
editors and open native dialogs/popovers in charge of their keys. See the
[shortcut contract and Core recipe](docs/extensions.md#data-dsx-shortcut--focus-scoped-keyboard-expressions)
and [ADR 0005](docs/adr/0005-scoped-keyboard-shortcuts.md).

The optional `data-dsx-network` module mirrors the browser's online/offline
hint to a predeclared boolean. Applications can use it to say that the browser
appears offline. Actual requests determine server and endpoint reachability.
See the [offline notice recipe](docs/extensions.md#data-dsx-network--browser-connectivity-hint).

The optional `data-dsx-resize` module publishes an opted-in element's size
or compact state as Datastar signals. A chart in a split pane can use its
own width to choose how many samples to render at a fixed viewport size.
Use CSS container queries for appearance. See the
[element size contract](docs/extensions.md#data-dsx-resize--element-size-signals).

## Security notes for this milestone

Responses send a CSP of `script-src 'self' 'nonce-...'` and `style-src 'self'`, with no `unsafe-eval` and no `unsafe-inline`. Each full document gets a new nonce on `<html data-nonce>` and on its external scripts. Datastar's default compiler needs `unsafe-eval`; nonce mode does not. A local Chromium load of this server ran the hidden `$cspprobe = 1` expression, removed `data-nonce`, and reported no `unsafe-eval` violation. Omitting `data-nonce` made that check time out. That run is not CI. See `docs/adr/0002-datastar-request-contract.md`.

The server sets `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, and `IdleTimeout`. The write timeout is fine for these short HTML and asset responses. A later streaming handler must not reuse it unchanged.

`POST /theme` and `POST /activities` are the state-changing routes. Both require a same-origin `Origin` or `Referer`. Responses use `Referrer-Policy: same-origin`, so a real same-origin form post still sends `Origin`. `no-referrer` would make the browser send `Origin: null` and the post would be rejected. A cross-site post, including `Origin: null`, is rejected. There is no session. This is the CSRF check for the theme cookie and for creating an activity, not an auth system.

The activity store is in memory. A restart drops created entries and restores the six fixtures. There is no database and no identity provider. Create fields are `title` (required, 80 characters), `body` (required, 500 characters), and `category` (`note`, `task`, or `event`). Fixture ids, titles, categories, and timestamps are defined in `internal/activity/fixtures.go`.

No secrets are read from the environment. `BASE_URL` with userinfo is rejected so credentials cannot land in the canonical link.

## Use this template

This repository is a GitHub template. Create a repo from it with the **Use this template** button, or open:

https://github.com/dlukt/templ-datastar-starter/generate

The module path is `github.com/dlukt/templ-datastar-starter`. After you create a repo from this template, change that path in `go.mod` and in the Go imports, then run `make tidy` and `make test`. Set `BASE_URL` to the public origin.

Screenshots and the full acceptance matrix are later milestones.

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
- `GET /assets/css/tokens.css`, `GET /assets/css/ui.css`, `GET /assets/css/app.css`, `GET /assets/js/app.js`, `GET /assets/js/datastar.js`, and the hashed behavior script return the repo files from the Go process. The Datastar file matches the vendored v1.0.4 checksum.
- `go test ./...` covers those routes. The built binary smoke covers `/`, `/healthz`, `/activities`, `/activities/act-006`, and the local assets, including `datastar.js`.
- No CDN script URL in the document. The vendored bundle contains `http://www.w3.org/1999/xhtml` and `https://data-star.dev/errors`. It does not load them.
- No Node production server. CSP is `script-src 'self' 'nonce-...'` with no `unsafe-eval` and no `unsafe-inline`. New module requirements are `tailwind-merge-go` v0.2.2 and `datastar-go` v1.2.2.
- shadcn-templ v2.0.0 components are copied into this repo. Tailwind v4.3.4 compiled `assets/css/ui.css`.
- An ordinary `GET /activities` is a full document. The same URL with `Datastar-Request: true` is an SDK event stream that patches the result list, count and unknown-category notice from one snapshot, plus `{"activityPending":false,"navigationURL":"..."}`. An invalid enhanced form post is a 200 HTML patch of the create form, because the pinned client drops any non-200 body. A no-JS invalid post stays 422. A JSON body on an enhanced post is 415. User data in the patch is escaped and is not an attribute expression. Signals do not change the filter.
- A local Chromium load covers keyboard open, focus, and Escape for the dialog and menu, tooltip open on focus, shared `--popover` in light and dark, and `prefers-reduced-motion` forcing the overlay duration to `0s`. The same browser ran the nonce-mode probe. That is not the Playwright suite and it did not run in CI. Gallery checks run at 1280px and 390px when Chromium is present. `go test` skips them when it is not.

Not verified here:

- A browser with JavaScript disabled was not driven. Filtering, creating, and detail links are normal HTML, but that path was not clicked in a browser. Refresh and Back/Forward were not driven either; they are ordinary document navigations.
- Tooltip popup geometry, and menu box size after a morph. Keyboard open, focus, and Escape were checked locally in Chromium for this gallery. Morph after a Datastar patch is a later issue.
- Enhanced create (`@post`), load-more, relative-time labels, and a no-reload Back/Forward strategy. GET filter navigation is implemented with an SSR fallback; its Chromium regression test is included but still needs to be run with the pinned Go toolchain.
