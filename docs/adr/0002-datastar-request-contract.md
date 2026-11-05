# ADR 0002: Datastar request and patch contract

Status: accepted for M2-T1. Filter actions, history, and enhanced create success are later issues.

## Decision

Serve the pinned Datastar **core** bundle from this origin and negotiate enhanced responses with a thin adapter. Do not add `unsafe-eval`. Do not depend on Datastar Pro.

| Piece | Pin | License |
| --- | --- | --- |
| Datastar core bundle | v1.0.4 | MIT |
| Upstream file | `raw.githubusercontent.com/starfederation/datastar/v1.0.4/bundles/datastar.js` | sha256 `727844adfc825ee651fb93c544a2a739986f9a21820a94524b35f0cac470cf91` |
| Vendored file | `assets/js/datastar.js` | sha256 `27fb94cd95af4bc2d5039223df237debb8e5828e881e8334903e391851c50d23` |
| Go SDK | `github.com/starfederation/datastar-go` v1.2.2 | MIT |

The upstream file ends with `sourceMappingURL=datastar.js.map`. That map 404s. The vendored file has that line removed and nothing else changed. Rocket is a separate free bundle and is not vendored. Pro attributes and Pro actions are not used.

The Go SDK and the JS bundle do not share a version number. There is no published compatibility matrix. The v1.2.2 SDK frames `datastar-patch-elements` and `datastar-patch-signals`, and those event names are in the v1.0.4 bundle. This page was loaded in local headless Chromium against the vendored file.

## What the server accepts

`Datastar-Request: true` selects an enhanced response. Any other value, including absence, stays a full document. `GET /activities/{id}` ignores the header. Enhanced detail is not this issue.

GET and DELETE signals arrive as the `datastar` query parameter. It must be a JSON object of at most 16KiB. Values are untrusted data. They are not the filter, not the create payload, and not copied into the canonical URL or into an attribute expression. A missing parameter is fine. Invalid JSON, a non-object, or an oversized value is a 400 that does not echo the payload.

A mutation that carries `Datastar-Request: true` must use `application/x-www-form-urlencoded` (`contentType: 'form'`, charset optional). That is the same body the no-JS form posts. A JSON signal body on `POST /activities` is 415 and is not reflected. The SDK helpers `GetSSE` and `PostSSE` omit `contentType: 'form'`. Do not use them for the create form.

Filter and create fields stay `q`, `category`, `title`, `body`. They are read from the query string or `PostForm`, never from signals.

## What the server emits

| Request | Response |
| --- | --- |
| Ordinary GET | Full `text/html` document. `Cache-Control: no-cache`. |
| `GET /activities` with `Datastar-Request: true` | `text/event-stream` from the SDK. Two `datastar-patch-elements` events, `#activity-results` and `#activity-count`, from one list snapshot. One `datastar-patch-signals` event, `{"activityPending":false}`. |
| Invalid `POST /activities` with the header and a form body | `200` `text/html` patch of `#create-activity`. The pinned client returns before reading `Content-Type` when status is not 200, including `retry: 'never'`. Ordinary posts stay 422. |
| Valid `POST /activities` | 303, enhanced or not. The success patch is M2-T3. |

Negotiated routes set `Vary: Datastar-Request`. The SDK flushes `Cache-Control: no-cache` on the event stream before this process can replace it. HTML patches set `no-store` and `Datastar-Selector` / `Datastar-Mode: outer`.

Patch mode emitted here is `outer` only. Append, inner, and the other SDK modes are not used. `text/javascript` is not emitted. `ExecuteScript`, `Redirect`, and `Console*` are not called.

`activityPending` is the only signal this server writes. It is cleared on a completed list response so a later indicator cannot stick. It is not the activity list and it is not read back as filter state. The loading attribute itself is M2-T5.

## Attributes, actions, and events this starter uses

Loaded on every full document, from this origin:

```html
<script type="module" src="/assets/js/datastar.js"></script>
```

Core attributes used now:

- `data-nonce` on `<html>`, removed by Datastar after it reads it
- `data-signals:cspprobe`, `data-text`, and `data-init` on a hidden probe whose expression is the static `$cspprobe = 1`

Core actions the pinned bundle documents, and this server is ready for, but which are **not** attached to a control yet:

- `@get`, `@post`, `@put`, `@patch`, `@delete`, `@query`
- Options that matter here: `contentType: 'form'`, `filterSignals`, `headers`, `openWhenHidden`, `retry`, `requestCancellation`
- Default `@post` sends every non-local signal as JSON. This server rejects that on create.

Stream events this server writes:

- `datastar-patch-elements` (`selector`, `elements`; `mode outer` is the default and is omitted by the SDK)
- `datastar-patch-signals` (`signals`)

Not used, and not a dependency:

- Pro: `data-query-string`, `data-replace-url`, `@clipboard`, `@fit`, `@intl`
- Rocket
- `text/javascript` responses
- View transitions

## CSP

Full documents get a new 16-byte hex nonce. The policy is `script-src 'self' 'nonce-...'` and `style-src 'self'`. No `unsafe-eval`. No `unsafe-inline`. The same nonce is on `data-nonce` and on the three external scripts. An empty `nonce` attribute is not emitted.

Fragment and event-stream bodies do not contain `<html>` or `data-nonce`. Their CSP header still has a nonce, because the middleware sets it on every response. That header does not become the document policy.

A local headless Chromium load of this server showed the probe text become `1`, `data-nonce` removed, and no `unsafe-eval` violation. Removing `data-nonce` made that check time out. That run is not CI. M4-T2 owns the browser suite.

User input is templ-escaped and is not interpolated into `data-*` expressions. The probe expression is a static string in the layout.

## Not in this issue

- `@get` on the filter and the history adapter (M2-T2)
- `@post` on the create form and the enhanced success patch (M2-T3)
- Append / load-more (M2-T4)
- `data-indicator` and retry policy for 5xx (M2-T5)
- A long-lived stream. `cmd/server` still uses a 30s write timeout. M4-T1 must not reuse that unchanged.
