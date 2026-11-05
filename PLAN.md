# Implementation Plan — Go + templ + Datastar Starter

Status: **Proposed — architecture review required before implementation**  
Repository: `dlukt/templ-datastar-starter`  
Baseline: `SPEC.md` (shared contract, identical to HTMX starter)  
Counterpart: `dlukt/templ-htmx-starter`  
Scope of this PR: **documentation only**; no application implementation or task issues.

## 1. Purpose and constraints

Implement the same functional, accessible, responsive **Activity Board** in `SPEC.md`, but use **Datastar** rather than HTMX as the browser-facing reactive/hypermedia layer. The result must be a real, reusable GitHub template, not a framework showcase that weakens the shared requirements.

The comparable HTMX implementation is described in [its PLAN.md](https://github.com/dlukt/templ-htmx-starter/blob/main/PLAN.md). Architectural commonalities are intentional; Datastar-specific transport, signal ownership, patching, cancellation and browser-history decisions are **not** copied from HTMX.

Non-negotiables:

1. Go `net/http` with `http.ServeMux`, `templ`, complete SEO-friendly initial HTML and normal crawlable links.
2. Normal GET forms and POST creation must **work without JavaScript**. Datastar progressively enhances the same business operations.
3. Backend owns activities, validation, ordering, pagination, filter semantics and view models. No duplicate JS domain state.
4. Frontend signals are ephemeral, untrusted presentation/input state; canonical **query strings** own shareable filter/pagination state.
5. Shared shadcn-style design system and a byte-identical `assets/css/tokens.css` file with the HTMX starter.
6. Framework-neutral Web Component for autonomous relative time. Use Datastar's signals for appropriate local UI reactivity, not for a second client-side domain model.
7. No production Node.js process, mandatory paid Datastar Pro features, live database, auth provider or external services. Build/test tooling may need a JS runtime.
8. Version pinning, accessibility, security, tests and review before implementation merges. No edits to `SPEC.md` merely to accommodate Datastar.

## 2. Stack choices and decision gates

| Concern | Proposed choice | Verification before implementation |
| --- | --- | --- |
| Backend | Go, `net/http` / `ServeMux` | Native routing, handlers independently testable |
| Rendering | `github.com/a-h/templ` | Complete documents and fragments share view models |
| Browser | Pinned **Datastar 1.x** (free/core bundle) | Verify current published version, bundle and action semantics |
| Go integration | Official `starfederation/datastar-go` SDK | Pin tested Go module revision; use SDK for SSE event framing |
| UI | **shadcn-templ 2.x**, conditional | Beta compatibility gate; match HTMX style/preset and vendor script behavior |
| Styling | Tailwind CSS 4 + shared semantic tokens | Exact token file and same font/icon/preset |
| Local client reactivity | `data-signals`, `data-bind`, `data-indicator`, `data-show` / `data-class` | Reserve signals for local UI / explicitly submitted inputs |
| Backend patches | Datastar element patches; SSE for grouped or progressive updates | Default morph by stable IDs, explicit modes for append/replace |
| Browser-owned time | Small shared `<relative-time>` Custom Element | Must work across replace **and retained-node morph** |
| E2E | Playwright | Same scenario definitions, viewports and measurements as HTMX |
| State | In-memory demo service + injected Clock | Deterministic fixture, explicit non-persistence |

### 2.1 Datastar version/API gate

Before writing feature code:
- Pin an **actual tested release** of the core JS bundle and Go SDK; do not use floating CDN tags or `@latest` in release builds.
- Verify the pinned release's `@get` / `@post` action options, `contentType:'form'` semantics, `Datastar-Request` header, signals serialization, `requestCancellation`, `retry`, `openWhenHidden`, HTML patch modes and SSE event support.
- Identify which attributes are **Datastar Pro**. Notably, **`data-query-string` / `data-replace-url` are Pro**; the baseline starter **must not** depend on them. Document the trade-off and implement free/native URL/history behavior with a narrowly scoped browser adapter if necessary.
- Verify Go SDK SSE lifecycle and API against the chosen version, not copied code from an obsolete tutorial. Render templ into a writer/buffer and let the SDK frame patch events (no hand-built fragile SSE strings).
- Test use alongside the pinned shadcn-templ 2.x beta, including its generated behavior bundle, overlays, scripts scanning injected DOM, styling and CSP.
- Record versions, bundle choice, licenses and any limitation in an ADR and the README.

References:
- [Datastar getting started](https://data-star.dev/guide/getting_started)
- [Backend requests](https://data-star.dev/guide/backend_requests)
- [Actions, cancellation and form encoding](https://data-star.dev/reference/actions)
- [Attributes](https://data-star.dev/reference/attributes)
- [SSE events](https://data-star.dev/reference/sse_events)
- [Datastar security/CSP mode](https://data-star.dev/reference/security)
- [Official Go SDK](https://github.com/starfederation/datastar-go)
- [shadcn-templ installation](https://shadcn-templ.com/docs/installation)

### 2.2 UI kit and cross-repository design gate

Do **not** blindly assume shadcn-templ 2.x beta is compatible. M1 must validate installation, component generation, pinned scripts bundling, dialog/dropdown/tooltip focus, overlays, animation, and repeated Datastar morphs. The matching HTMX UI choice and preset should be copied when available; if the counterpart is not implemented yet, coordinate the choice before diverging.

Record the selected preset, codegen version, base color, font, icon library, semantic token names and expected interactive dependencies. If the beta fails, document a decision and use the **same** fallback UI foundation in both starter repos.

## 3. Architecture and project structure

```text
Browser (initial SSR HTML; no JS required for canonical workflows)
  ├── native <a href>, GET filters, POST create, browser history
  ├── Datastar core: signals, actions, reactive attributes, DOM patches
  ├── UI-kit JS: accessible menus/dialogs/tooltips, transitions
  └── independent Web Component: local time-ago updates
      ⇅ HTTP full HTML / text/html patches / Datastar SSE
Go net/http
  ├── router + full/partial response negotiation
  ├── Datastar adapter: signal parsing, patch/event streaming, cancellation
  ├── handlers -> view models -> templ HTML
  └── activity service + deterministic fixture store + injectable Clock
```

Suggested layout (can be adjusted with justification):

```text
cmd/server/main.go
internal/http/                # handlers, router, security headers, canonical/Datastar negotiation
internal/datastar/            # thin signal/patch/stream adapter; no business rules
internal/activity/            # service, fixture repository, Clock interface
internal/views/
  layouts/                   # complete documents + SEO metadata
  pages/                     # direct SSR views
  components/                # shared templ UI components
  fragments/                 # reusable patch targets / view-model presentation
internal/ui/                  # optional wrappers/controller contracts
assets/
  css/tokens.css             # versioned, byte-identical to HTMX starter
  css/app.css
  js/components/             # shared relative-time Web Component
  js/navigation.js           # only if native/Datastar core insufficient for URL history
  js/datastar.js             # pinned/local production bundle
public/                      # production assets served/embedded by Go
tests/e2e/
docs/adr/
SPEC.md
PLAN.md
COMPARISON.md
README.md
```

**Layering:** domain/services never import Datastar, know DOM IDs, or construct SSE frames. A small adapter owns transport details. The same `templ` components render full pages and targeted fragments; do not introduce JSON-to-HTML rendering in JavaScript.

## 4. Shared design system and client lifecycle

### 4.1 Consistent design

- One shadcn-templ preset and one typography/icon choice in both starters; byte-identical `tokens.css` initially.
- Semantic CSS variables for backgrounds, text, cards, borders, inputs, focus rings, disabled/error states, radii, elevation, typography, animation durations/easings.
- Light/dark toggle with system preference initial value and persist user override where appropriate; both templ output and custom elements inherit variables.
- Prefer **Light DOM** for behavior-only Web Components so Tailwind/shadcn styling applies. Any Shadow DOM requires a documented variable/`::part()` styling contract.
- UI-kit owns overlays, focus traps and tooltip/menu JS; Datastar only requests/patches HTML and manages simple local signals. Avoid double-owning the same open/closed state.

### 4.2 Signal ownership

Datastar signal usage must be explicit and minimal:
- **Server authoritative:** entity data, validation errors, result count, result order, page cursor and canonical filter interpretation.
- **URL authoritative:** current shareable search/filter values and pagination context. Signals may mirror these for controls but may **not silently diverge**.
- **Client-only:** pending/indicator, ephemeral UI state (e.g. selected tab) and optional live input; no replicated activity store, computed count or client-only filter result list.
- Treat every incoming signal as **untrusted input**. Never place secrets or arbitrary server/private objects in public signal attributes. Avoid sending every unrelated signal by default; choose named fields/form encoding when appropriate.
- Keep signal names scoped and compatible with multiple components sharing the page. Avoid introducing durable global state solely to update text or button labels.
- Datastar can receive JSON signal patches, but **HTML should remain the source of truth** for server-rendered business content.

### 4.3 Relative time — mandatory acceptance case

Server renders an ISO UTC datetime and meaningful no-JS fallback, e.g.:

```html
<relative-time datetime="2026-11-05T09:00:00Z">
  <time datetime="2026-11-05T09:00:00Z">5 Nov 2026, 09:00 UTC</time>
</relative-time>
```

The Custom Element formats locally with `Intl.RelativeTimeFormat` and refreshes **all old entries** without another network request. Use one shared scheduler or equivalent resource-safe lifecycle; disconnect unsubscribes.

**Morph ownership is critical:** Datastar's default element patch may **retain an existing Custom Element instance**, so `connectedCallback()` alone does not update it. Observe changes to `datetime` via `observedAttributes` / `attributeChangedCallback`. Reconcile if the morph changes fallback child HTML but not the timestamp, without recursively reacting to the element's own enhanced label. Distinguish server-owned absolute/fallback content and component-owned live label.

Required browser regressions:
1. Insert three entries over time; older labels continue advancing with **zero network requests** after insertion.
2. Default morph preserves element object identity; changing its `datetime` updates displayed relative time immediately.
3. Morph retains same `datetime` but restores fallback child HTML; live label is re-established, not left stale.
4. Repeated remove/reinsert/morph: no duplicate timers or detached observers.
5. No JavaScript: readable absolute timestamp remains visible and accessible.

An injectable Go clock and controllable browser test time avoid 60-second flaky waits.

## 5. HTTP, progressive enhancement, and URL/history

The **same canonical URLs** must return complete, SEO-relevant HTML on direct navigation. Enhanced responses are selected explicitly through Datastar request negotiation; never force a crawler to run JavaScript to see activities.

| Route | Native/no-JS | Datastar-enhanced |
| --- | --- | --- |
| `GET /` | Complete HTML landing / gallery | Same SSR document |
| `GET /activities?...` | Complete SSR filtered list | `Datastar-Request`: targeted element patches / finite SSE |
| `GET /activities/{id}` | Complete semantic detail HTML | Optional enhanced navigation, not mandatory |
| `POST /activities` | Normal form; 303 PRG success and full validation error page | Form-encoded Datastar action; patch validation/form/result/status |
| `GET /activities?cursor=...` | Canonical next-page navigation, preserving filters | Append patch and replace next cursor/control |
| `GET /demo/progress` | Full fallback / meaningful non-JS response | Finite `text/event-stream` with progressive patches |
| `GET /healthz` | 200 | Same |

### 5.1 Response and form contracts

- Distinguish document versus enhanced request using **documented Datastar headers** (especially `Datastar-Request: true`), content negotiation and explicit endpoint intention. Preserve the full SSR page for ordinary GET, direct link loads, copied URLs, crawlers and refresh.
- For plain one-target patch use `text/html` with a top-level stable ID; when multiple targets must be updated together, use **one response** containing multiple stable-ID patches (Datastar SSE events) so the server renders list + count from one view model. Test exact delivery behavior against the pinned client.
- Do **not** emit `text/javascript` responses to perform redirects or DOM manipulation, although Datastar supports that response type. Prefer correct HTTP semantics or narrowly scoped native browser behavior.
- Native `<form action="/activities" method="post">` uses URL-encoded payload. The enhanced submit must use documented `@post(..., {contentType:'form'})` or equivalent so normal and enhanced submissions share one validation parser. Avoid accidentally defaulting to all-signals JSON and silently breaking no-JS parity.
- On errors, Datastar's fetch action retry policy and response processing must be tested against actual `4xx`/`5xx` behavior. Validation error patches must be visible; no swallowed response or automatic mutation retries.
- If full/partial GET variants are cacheable, set correct `Vary` / cache headers; choose conservative noncacheable enhanced and mutation responses initially.

### 5.2 Canonical URL/history contract without Datastar Pro

**Important:** Datastar Pro's `data-query-string`, its `__history` modifier and `data-replace-url` are **not available as assumed core features**. The starter must function with free/core Datastar.

- The query string from `GET /activities?q=...` is canonical. SSR full-page forms/links already work with JS disabled.
- Enhanced filtering must commit a normalized, shareable URL only after accepting the intended search/filter state. A **tiny, isolated navigation adapter** may use the native History API (`pushState` / `replaceState`) and `popstate` to coordinate the Datastar fetch and a reload/rehydration as necessary. No general client router or second templating layer.
- For Back/Forward, make both the URL **and the displayed list/count/filter controls** correspond to the restored state. A full normal navigation on popstate is an acceptable **documented fallback** if a small adapter cannot guarantee correctness; record that trade-off in `COMPARISON.md` instead of claiming SPA-like behavior. Do not depend on stale DOM snapshots.
- Normal links and manual URL entry always work. Test copied URLs, reload, Back/Forward, rapid filter edits and cursor/next-page navigation.
- Avoid exposing transient Datastar `datastar=<JSON>` signal payloads in canonical URLs. Keep the data submitted to actions distinct from the canonical shareable query parameters. Do not leak private/local signals to addresses or logs.

**Review gate:** validate whether the no-Pro adapter adds more complexity than the framework saves. Count its LOC explicitly; do not hide it in generic browser code to make the Datastar comparison artificially favorable.

### 5.3 Filters and multi-target updates

- Render result list and count (plus next-page link/empty-state/status if necessary) from **one activity snapshot**. Patch the stable top-level IDs with Datastar's `datastar-patch-elements` events in one fetch response; do not recompute results/count in signals.
- Keep the filter/sort state and cursor associated with the active canonical query.
- **Synchronize competing requests.** Default Datastar cancellation is **per HTTP method + request URL argument**, not a universal cross-operation policy. A search and load-more request to different routes/URLs can overlap and corrupt the view. Define a stable request endpoint or explicit shared `AbortController`/generation policy for all read-only list mutations. On filter changes invalidate the old cursor, abort superseded load-more and suppress any late stale patches. Never accidentally abort a committed write to protect the UI.
- If relying on same-URL default cancellation, prove every competing request really shares that action URL. Do not assume equality of generated query strings or action URIs.
- A generation/context guard at the patch boundary is acceptable when native cancellation is insufficient; document any focused JS and test it rather than inventing a broad state framework.
- **Adversarial Playwright test:** hold old load-more, change filter and commit new list, then deliver old response **last**. The old response must not append results, overwrite count, or restore stale cursor. Also test fast successive filter edits.

### 5.4 Create under active filters

- Pass the active normalized filter query to POST explicitly, e.g. query string in form action; do not infer it from `Referer` or trust a client-side signal as authoritative business state.
- Native success uses **303 PRG**, preserving relevant filtered-view context. Native error returns complete 422 HTML with input values and field errors.
- Enhanced success does **not** blindly append the new activity. Recompute list, count and cursor from the same canonical view model and patch all three, plus status/form feedback. Matching entries appear in correct sort position; **nonmatching entries do not appear**, but the user sees a successful create confirmation.
- Disable or otherwise coordinate filter changes during pending POST; do not cancel a possibly committed POST merely to prevent a stale view response. On response, avoid overwriting a newer filter state and restore usable controls.
- Browser tests create both matching and nonmatching entries with a filter active and compare Datastar-enhanced content against a full reload. Validate 422, 303 no-JS, escaping, no duplicated rows and unchanged canonical filter.

### 5.5 Load more and append

- Stable ordering + cursor containing original normalized filter context. A native next-page `<a href>` works without JavaScript.
- The Datastar action uses a targeted `append` patch for **new rows only** and a separate `outer` patch for the load-more control. Avoid full-list repaint if the task is meant to demonstrate append.
- Reject/ignore duplicate IDs, stale cursors and responses whose filter context is no longer current. Use request synchronization from `5.3 and test out-of-order responses.
- Any signals used for a `loading` indicator must be ephemeral and never treated as data source for rendering results.

### 5.6 Client reaction versus server reaction

Include a small demonstration of **genuinely local signal reactivity**, e.g. an immediately updating form field counter or locally toggled filter-details panel, to show Datastar's distinctive capability **without** violating the shared SPEC or adding an unfair user-facing feature. Keep it in the comparison notes as Datastar-specific behavior, and measure its size separately. Do not turn the Activity Board into a client-side activity store.

## 6. Streaming, request cancellation and lifecycle

Datastar's action requests can receive **`text/event-stream`**; the Go SDK produces `datastar-patch-elements` and, where appropriate, `datastar-patch-signals` events.

- A simulated task sends at least three **distinct intermediate** progress states plus success, with reliable HTTP flushing and context cancellation.
- A reproducible error path produces accessible error status and terminates rather than silently reconnecting.
- **Finite stream:** explicitly set the action's retry policy to `retry:'never'` or equivalent, and verify tab visibility handling. Datastar GET actions normally may close/reopen connections when page becomes hidden; for this finite reference task choose/test appropriate `openWhenHidden` behavior or a documented alternative so switching tabs never restarts a canceled task.
- Provide a real Cancel button with a **request-owned AbortController** passed to the documented `requestCancellation` option. It must abort the active fetch, not merely hide the progress region. Keep the controller client-local and out of serialized signals (e.g. an underscore-scoped local signal if compatible with the pinned release); otherwise use a tiny CSP-compatible external controller.
- On abort, Go handler observes `r.Context().Done()`, ends immediately and releases resources; canceled request is terminal, not resumed or automatically reconnected.
- Browser E2E must cancel mid-stream, confirm the handler termination (test observability), absence of later patches/reconnect, then start another successful run. Separately verify error and disconnect scenarios.
- Server emits HTML from the same templ components used for the initial markup. No server-sent executable JS.

## 7. Testing, accessibility, security and deployment

### Go and integration tests

- `go test ./...`, deterministic fixture and injected clock.
- Full document HTML: title, description, canonical, headings, links, status and content type.
- Datastar request/response negotiation, signal/form parsing, SDK SSE framing, two-target patch ordering and 422 validation patches.
- POST no-JS redirect and filtered create (matching and nonmatching); stable cursor / duplicate rejection.
- Out-of-order filter/load-more and rapid-search races.
- Terminal/error/cancellation progress behavior and `r.Context()` shutdown.
- No bundled Node.js runtime required for production server.

### Browser tests (same baseline as HTMX)

- Playwright with JS enabled/disabled, desktop/mobile, keyboard-only interactions, Back/Forward, reload and copied URLs.
- Screenshots in light/dark, shared tokens, accessible dropdown/modal/tooltip behavior after patches; `prefers-reduced-motion`.
- Relative-time: three old labels advance offline; retained element identity and changed `datetime` after morph; server fallback child restoration; no duplicate scheduler.
- No stale load-more after a filter change even if old response arrives last.
- Active-filter matching/nonmatching creation equals full-page reload; invalid form preserves input.
- Real Cancel button aborts SSE, Go handler exits, no late patches/reconnect; restart works.
- No console errors, unexpected external CDN requests or accidental browser execution of server-sent JS.
- If CI browser tests are opt-in due to minutes, distinguish locally run tests from unverified claims.

### Security and CSP — explicit Datastar distinction

- **Datastar default expression compilation uses `Function()` and requires CSP `'unsafe-eval'`.** Do **not** silently enable unsafe-eval merely to make the demo work.
- Datastar documents **CSP mode** using a fresh, unpredictable per-document server nonce (`<html data-nonce="...">` matching CSP `script-src 'nonce-...'`). Evaluate and test this against the pinned core bundle and shadcn-templ generated JS. All full-document page responses need a new nonce; targeted fragments should not inject a new document nonce.
- User input must never be interpolated into executable Datastar attribute expressions. Use templ escaping / context-safe serialization and signals for data values; reject untrusted HTML.
- All signals (including submitted client-side state) are attacker-controlled; validate on Go side. Do not transmit secrets, auth tokens or private fields as signal state.
- Do not respond with executable JavaScript or dynamically construct scripts from activity data.
- Document CSRF protection needed for real cookie-authenticated writes; no auth/session in the demo. Keep privacy, security headers, CSP and template defaults explicit.

### Build and distribution

- Go executable serves or embeds all built assets and runs without Node server.
- Pin Datastar bundle, shadcn-templ tools/scripts, templ and Tailwind build tool; commit necessary source/manifest and reproducible lock metadata.
- Document `dev`, `build`, `test`, `test-e2e` and production quickstart. No checked-in secrets.
- Treat external dependencies and dev-only browser automation honestly in `COMPARISON.md`.

## 8. Milestones and issue mapping (same 4+15 breakdown)

**Do not create issues until the plan PR has been reviewed and merged.** Afterward, create four parent issues and 15 individually scoped task issues, each with a focused PR and acceptance IDs.

### M1 — Baseline & design system (4 tasks)

- **M1-T1: Bootstrap Go + templ + pinned build** — SSR server, local static assets, `/healthz`, build/test commands.
- **M1-T2: shadcn-templ compatibility and shared design tokens** — evaluate beta with Datastar; match HTMX preset and tokens; document CSP gate.
- **M1-T3: SSR Activity Board** — in-memory service, SEO, native filters/create, stable detail URLs, injectable clock.
- **M1-T4: Accessible UI gallery** — dialog/dropdown/tooltip, theme, keyboard/focus, reduced motion.

**Exit:** SEO-01/02, PE-01, BUILD-01, theme/accessibility baseline; no Datastar enhanced requests yet.

### M2 — Datastar patches, forms and URL/history (5 tasks)

- **M2-T1: Datastar 1.x adapter and request contracts** — pinned JS/Go SDK, Datastar header negotiation, templ→patch response, SSE framing, CSP mode and signal/form input parsing.
- **M2-T2: Filters + two-target patches and history** — list/count from one snapshot, URL/history without Datastar Pro, deliberate stale request race test. Coordinate read-only requests with M2-T4.
- **M2-T3: Enhanced create + validation under filters** — shared form parsing with no-JS, visible 422 errors, matching/nonmatching create, no stale POST overwrites.
- **M2-T4: Load more + request coordination** — cursor-based append/control patches, stale response defense, no duplicates and native fallback.
- **M2-T5: Pending/empty/success/error states** — `data-indicator` etc., 5xx/offline handling, retry policy and accessible feedback.

**Exit:** PART-01/02, FORM-01, correct canonical URL/Back/Forward/no-JS behavior.

### M3 — Client lifecycle and animation (3 tasks)

- **M3-T1: Reusable relative-time Web Component** — shared scheduler, absolute fallback, locale, lifecycle, no requests.
- **M3-T2: Morph/retention lifecycle hardening** — retained custom element identity, `datetime` changes, child fallback reconciliation; interactive overlay/focus after patches.
- **M3-T3: Shared theme/motion/accessibility audit** — screenshots, reduced motion, keyboard, Light DOM/Shadow DOM contract.

**Exit:** TIME-01/02, UI-01/02, THEME-01, MOTION-01.

### M4 — Finite SSE, quality and comparison (3 tasks)

- **M4-T1: SSE task progress, browser abort and restart** — Datastar action streaming; terminal/error/disconnect; actual AbortController and handler shutdown test.
- **M4-T2: E2E + CI + production verification** — Go/Playwright tests, reproducible bundle, strict nonce-CSP tests and all mandatory browser regressions.
- **M4-T3: README and COMPARISON measurements** — documented template use, output sizes, dependency/LOC and network measurements, explicit Datastar Free vs Pro trade-offs.

**Exit:** SSE-01, TEST-01 and full `SPEC.md` acceptance matrix.

### Definition of done for each implementation PR

1. Links its task issue and the exact `SPEC.md` acceptance IDs.
2. Includes relevant Go and/or browser evidence; does not hide failing tests.
3. Preserves SSR, no-JS behavior, correct canonical URLs, theme and accessible HTML.
4. Explains new dependencies, browser JS/controller code, any Pro-only feature exposure, security/CSP implications.
5. Undergoes **normal automatic Codex PR review** (if enabled). Do **not** issue an additional manual initial `@codex review`. A targeted follow-up review after fixes is allowed.
6. Keeps scope focused; does not weaken `SPEC.md` to make a task pass.

## 9. Fair comparison with HTMX starter

Both repos must run the same Activity Board functionality, fixtures, initial document content, UI preset/tokens, screen sizes, UX behaviors, error cases and acceptance tests. Differences that arise from Datastar architecture **must be recorded rather than hidden**.

`COMPARISON.md` must capture actual measured results with reproducible scripts:
- minified/compressed production JS and CSS transfer size **including UI-kit scripts and all navigation/controller code**;
- runtime and build-time dependency counts, Go SDK cost, free/core vs Pro restrictions;
- non-generated Go/templ lines separately from transport adapter, Datastar expressions and focused browser JS;
- requests/response bytes and timing for filters, creation, load-more and progress stream;
- history/URL semantics (does Back/Forward refetch or use native full navigation?), SEO/no-JS behavior;
- partial morph lifecycle and retained-node behavior;
- CSP differences, initial nonce cost, possible signal data exposure;
- accessible UI, testability, agent-generated code maintenance, technical complexity.

**Don't add features to one repo solely to win metrics.** A small local reactive demo may be present to illustrate Datastar's strengths but should be measured separately and never replace the same acceptance scenarios.

## 10. Architecture review request and risk register

This is a **plan-only PR**. Reviewers should challenge the following before any issue creation:

| Risk / question | Mitigation to evaluate |
| --- | --- |
| **Datastar Pro URL-history features** | Can the small free/core navigation bridge pass Back/Forward and filter coherency without building an SPA router? |
| **Signals vs canonical query state** | Can the server and client disagree on active filters? How are arbitrary signals excluded from shareable URLs and logs? |
| **Cross-URL request cancellation** | Can slow load-more append after newer filter? Is default per-method+URL cancellation sufficient, or must we use a shared controller/generation guard? |
| **Mutation while filters change** | Can an enhanced POST commit and later overwrite a different currently filtered view? |
| **Datastar form encoding** | Does `@post(..., {contentType:'form'})` truly reuse native validation/form handling with a useful 422 fragment response? |
| **SSE terminal/error/visibility semantics** | Can a hidden tab or retry resume a finite canceled task? Is the controller truly aborting the request and handler? |
| **Retained Custom Element morph** | Are datetime attribute and fallback children reconciled while object identity remains constant? |
| **CSP and shadcn-templ beta** | Does Datastar CSP nonce mode really avoid `unsafe-eval` with the pinned bundle and UI-kit script behaviors? |
| **SDK and JS pinning** | Are Go SDK/event framing and current action semantics correctly represented for the chosen versions? |
| **Starter reuse** | Does a clean checkout run in Go-only production and preserve proper module/theme/tooling instructions? |

**Explicit reviewer questions:**

1. Does the plan meet every `SPEC.md` acceptance test **without Datastar Pro**, especially shareable filter URLs and Back/Forward?
2. Are Datastar signals appropriately scoped, validated and not used to clone the server domain model?
3. Are multi-target patching, request cancellation, form encoding, SSE and CSP accurately described for the pinned core/Go SDK?
4. Are the four Codex findings from the HTMX plan proactively covered (stale request races, filtered create, retained element morph, real browser abort)?
5. What is unnecessarily complex? Could a simpler native navigation fallback or smaller number of Datastar abstractions produce a better starter?
6. Which blockers require a plan revision **before** creating issues?

Review → revise `PLAN.md` as needed → merge → create four parent issues and 15 task issues → implement via small, automatically reviewed PRs.