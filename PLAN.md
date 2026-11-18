# Implementation Plan — Go + templ + Datastar Template

Status: **Template-first plan v2**  
Repository: `dlukt/templ-datastar-starter`  
Source of truth: [SPEC.md](SPEC.md)  
Scope of this plan revision: **documentation and reprioritization only**.  
No authentication implementation, demo removal or new application code in the
current documentation PR.

## 1. Objective

Ship a **general-purpose GitHub starter template** that a developer can use
immediately for a new Go + templ + Datastar web application.

The default project must have good architecture, usable UI building blocks,
progressive enhancement, security and a repeatable bootstrap. The Activity
Board is existing demonstration material, **not** a roadmap of mandatory
business features.

**Do less, better:** complete a small reusable foundation and validate a
fresh generated repository before implementing another demo workflow.

Success is defined by `SPEC.md` gates `TPL-01` through `DOC-01`, not by
the number of Activity Board endpoints, cursors, cards or SSE jobs.

## 2. Current baseline and known gaps

The repository already has a substantial, tested foundation:

| Existing | Status / disposition |
| --- | --- |
| Go `net/http` + `templ`, full SSR pages, health route | Preserve and generalize |
| Datastar Core v1.0.4, Datastar Go SDK, local embedded JS | Preserve pinned integration |
| shadcn-templ components, Tailwind, semantic tokens, theme | Preserve independent UI foundation |
| Strict nonce CSP, HTTP tests, real Chromium/CDP regressions | Preserve and extend where needed |
| `dsx-query`, `dsx-navigate`, `dsx-persist`, `dsx-media`, `dsx-intersect` | Keep independent and opt-in |
| Activity Board list/detail/create, filters and fixtures | **Demo only**, remove coupling to starter core |
| README, SPEC and old plan | Refocus on a generated project's first run |

Known release blockers to verify or address:
- Module path and related identifiers are still presented as **manual
  post-generation edits**; no tested end-to-end rename/bootstrap flow.
- Generic layout, HTTP wiring and tests must be inspected for imports and
  assumptions that make Activity Board removal unsafe.
- Tests currently demonstrate the **source repository**. The release gate
  must also test a clean project created from this template, with renamed
  module path and **without demo content**.
- The README still describes activity-specific milestone status and lacks
  a proven template bootstrap/demo-removal walkthrough.
- There is currently **no authentication implementation**. Auth is a
  separately scoped follow-up; it must not be advertised as available.
- Some original `SPEC.md` milestones (activity cursor pagination, three
  relative-time cards, a particular progress job) are intentionally **not**
  required by the new template scope.

Do not mark a gate complete solely because a source-repo unit test passes
or an optional browser test is skipped.

## 3. Target separation and ownership

Preserve a small distinction between reusable code and optional examples.

```text
cmd/server/                 # Entrypoint and minimal server initialization
internal/http/              # Shared HTTP wiring, security, errors and adapters
internal/datastar/          # Protocol helpers and reusable SSE/patch contracts
internal/views/layouts/     # Generic document shell and shared metadata
internal/views/components/  # Generic component wrappers
components/                 # Vendored/pinned UI components
assets/css/                 # Shared tokens, compiled styles and source
assets/js/extensions/       # Optional independent Datastar Core plugins
examples/                   # Optional recipes or demo application (target)
docs/                       # Setup, recipes, ADRs and extension documentation
```

This is a **direction**, not permission to make a sweeping directory rename.
Keep package names and layout stable where they already serve this goal.

Rules:
- Generic packages must **not import** or depend on activity models or
  fixtures. Demo packages may depend on generic rendering and transport.
- Demo routes are opt-in or easily removable from router construction.
- Keep only a minimal useful landing page and `/healthz` in a bare starter.
- Provide a straightforward switch or documented procedure for enabling/
  deleting examples; no hidden generated imports left behind.
- Server/domain state is not a Datastar signal store. Shared adapters
  transport/render; they do not contain business logic.
- No global app controller, new client framework or mandatory Node runtime.
- New abstraction requires at least one real reusable use case.

## 4. Ordered implementation tracks

### T0 — Update specification and plan (this PR)

**Changes**
1. Rewrite `SPEC.md` around a general GitHub template and explicit
   requirements for a freshly generated project.
2. Replace Activity Board acceptance IDs with template gates:
   `TPL`, `SSR`, `HTTP`, `DS`, `EXT`, `UI`, `SEC`, `BUILD`,
   `TEST` and `DOC`.
3. Rebase the plan against that contract, inventory existing functionality
   and identify focused cleanup work.
4. Record authentication as the next separate feature decision, **without
   selecting or installing an auth provider**.

**Exit:** no application code change; one coherent template-first contract
and roadmap. README implementation-status edits belong with the later
refactor that actually changes behavior.

### T1 — Template bootstrap and clean-generated-repository test

Priority: **high / release blocker**. Proposed implementation PR: focused.

**Tasks**
- Define a simple setup mechanism for repository name, Go module path and
  relevant source references. Prefer Go/native tooling; no mandatory Node.
- Handle templ-generated Go files correctly: regenerate with the configured
  module path rather than relying on users hand-editing generated source.
- Update generated-project instructions for development, production,
  `BASE_URL` or equivalent server config, `go tool templ generate`,
  `make test` and `make test-e2e`. Preserve an optional Air `make dev-watch`
  workflow for automatic templ generation and Go hot restart. Air must
  remain strictly development-only; do not require it to build or run
  the generated project.
- Run bootstrap against an isolated fresh template copy with a **different
  module path**, then build/test it. Ensure no references to the template
  repository path remain in source imports or generated code.
- Ensure repeat runs are safe or fail with a useful explanation; avoid
  overwriting user edits.

**Exit:** `TPL-01` and `TPL-02` proven with a reproducible clean-copy
test. Source-repo-only checks are insufficient.

### T2 — Uncouple optional demos from the reusable starter

Priority: **high / release blocker**. Split into small PRs if needed.

**Tasks**
- Audit source for Activity Board-specific imports in generic router,
  middleware, layout, UI components, Datastar helpers and tests.
- Separate optional demonstration routes, handlers, pages, models and
  fixtures from reusable packages without changing their behavior
  accidentally.
- Provide a generic default home page and an optional example entry point;
  preserve current examples while migrating, then make removal safe.
- Validate a bare generated application with example packages and routes
  disabled/removed: compilation, health endpoint, templates, static assets,
  CSP and extension tests must still succeed.
- Keep the component gallery only if it adds reusable value without
  coupling the main entry point to a demo domain.

**Exit:** `TPL-03` and `SSR-01`. A user should not have to learn the
Activity Board model to add their first route.

### T3 — Establish reusable HTTP/Datastar examples

Priority: **medium / target patterns, not a full sample product**.

Use a *few* concise recipes or optional examples rather than implementing
every old Activity Board acceptance case.

**Tasks**
- Document/demonstrate complete SSR page + reusable templ fragment.
- Document native GET and POST form handling, server validation and
  redirects. Where enhanced, prove correct Datastar form encoding,
  success/error response contracts, and no-JS parity.
- Show correct single and multi-target Datastar patch/SSE framing using
  the existing SDK. For finite streams, document cancellation, terminal
  state and the pinned Core retry/visibility caveats.
- Demonstrate client-only signals and one or two existing optional
  extensions without requiring example-specific globals.
- Validate URL/history/back-forward behavior for examples that opt into
  enhanced navigation; keep the canonical server URL authoritative.

**Exit:** `HTTP-01` and `DS-01`. Avoid loading the bare template with
extra activity CRUD routes solely to prove protocol features.

### T4 — First-class authentication (separate follow-up PR)

Priority: **planned immediately after the template cleanup is stable**.
This is desired for the starter, but **not part of this docs-only PR**.

First, write a short auth design decision: what can be used without
configuration, whether authentication is opt-in, what identity provider
integration is sensible and what runtime dependencies it introduces.

**Implementation gate**
- Keep the newly generated starter runnable with no identity provider.
  No embedded development users or insecure default credentials.
- Prefer provider-neutral Go request identity/access-control boundaries;
  consider standard OIDC/OAuth2 Authorization Code with PKCE if appropriate
  to the actual integration use case. Do not precommit to Keycloak or any
  vendor as a hard dependency.
- Require secure session cookies, expiration/rotation, logout, CSRF and
  authorization behavior in Go, correct trust of reverse-proxy headers,
  safe redirect validation, state/nonce/PKCE where applicable.
- Verify strict nonce-CSP compatibility, complete SSR and Datastar
  enhanced requests for protected routes; test authenticated, anonymous,
  expired-session and logout cases.
- Document deployment secrets, provider setup and the security model.
  Never serialize auth credentials in Datastar signals, browser Web Storage
  or URL query parameters.
- Add separate auth acceptance criteria once its contract is chosen.
  An illustrative login form does not count as secure authentication.

**Exit:** a real, tested authentication capability with an explicit
configuration/deployment contract; no silent breakage of no-auth starter.

### T5 — Quality gate and template release

Priority: **high / release blocker**, after bootstrap and separation.

**Tasks**
- Cover baseline SSR and no-JS paths, representative enhanced requests,
  CSP, escaping, keyboard/focus, reduced motion and responsive UI.
- Run available real Chromium/CDP regressions for the existing optional
  modules, including listener cleanup and DOM morph cases. An absent
  browser must be reported as skipped, not represented as a passing gate.
- Validate `go test ./...`, production binary smoke and real-browser
  tests in the **generated** project.
- Audit dependency/build reproducibility, documented toolchain and
  self-hosted JS/CSS, asset embedding, security and caching.
- Rewrite README for a template consumer: Use this template, rename/setup,
  minimal first route, application structure, examples, optional extensions,
  production run, removal guide and known limitations.
- Capture a small visual reference for desktop/mobile and light/dark.
- Complete a traceable checklist for all `SPEC.md` template acceptance
  gates. Publish a version/tag only once they are verifiably satisfied.

**Exit:** `UI-01`, `SEC-01`, `BUILD-01`, `TEST-01` and `DOC-01`,
alongside T1–T3 gates.

## 5. Optional extension backlog

Already present:
- `dsx-query`, `dsx-navigate`, `dsx-persist`, `dsx-media`, `dsx-intersect`.
- #8 `dsx-debounce` — lifecycle-safe trailing scalar state from arbitrary
  signal writers, explicit output ownership, timer cancellation and cycle
  rejection. See [ADR 0003](docs/adr/0003-debounced-signal-state.md).
- #11 `dsx-scroll` — opt-in window/container scroll state for downstream
  application behavior, including frame coalescing, direction deadband,
  threshold hysteresis and morph-safe cleanup. See [ADR 0006](docs/adr/0006-scroll-observation.md).
- #9 `dsx-clipboard` — user-initiated copy of explicit public text, with shared
  feedback and morph-safe cleanup. See [ADR 0004](docs/adr/0004-user-initiated-clipboard.md).

Potential extensions have **separate issues**, not mandatory milestones:
- #12 `dsx-network` — browser connectivity **hint**, not proof of reachability.
- #13 `dsx-resize` — ResizeObserver-based element size signal, if CSS
  container queries do not suffice.

Reassess prior discovery conclusions against downstream applications:
- #10 `dsx-shortcut` — application-wide scopes, configurable combinations and
  conflict/editing guards need evaluation beyond one local Escape example.
  See [ADR 0005](docs/adr/0005-scoped-keyboard-shortcuts.md).

A template capability does not need a consumer in the bundled demo. Assess
realistic applications generated from this template, Core/native alternatives
and the value of shared lifecycle/accessibility behavior. The demo must not
define the template's product boundary.

## 6. Security and API boundaries to retain

The re-scope does **not** relax existing implementation quality.

- Use pinned Datastar Core, pinned SDK and SDK-produced SSE events;
  avoid improvised executable JS responses.
- Authenticate/authorize and validate on Go side whenever applicable.
  Datastar signals are untrusted presentation state, not domain authority.
- Maintain CSRF protection for cookie-authenticated writes, safe output
  encoding and strict per-document CSP nonces without `unsafe-eval`.
- Shareable filters belong in canonical URLs; private signals, tokens,
  session objects and arbitrary JSON do not.
- Explicitly coordinate/cancel competing async operations **if** a recipe
  contains them. No automatic retries of side-effecting writes.
- Native GET/POST must keep sensible behavior without JavaScript.
- Browser extension effects/listeners must be disposed after templ/Datastar
  morphs; no stale callbacks or duplicate subscriptions.
- Use correct cache and `Vary` behavior for document vs Datastar requests.
- For auth design, treat forwarded headers, proxy boundaries, redirects and
  identity-provider configuration as security-relevant.

## 7. Definition of done for future PRs

Each feature/refactor PR should:

1. Link the relevant `SPEC.md` template gates and any task issue.
2. Explain exactly which code is generic vs example-only and whether
   generated-project setup or example removal is affected.
3. Preserve no-JS SSR, safe forms, theme, accessible HTML and CSP as relevant.
4. Provide Go and real-browser evidence where behavior requires it; explicitly
   list tests not run and skipped browser coverage.
5. Document additional assets/dependencies, lifecycle, and how to disable
   optional components.
6. Prefer small, reviewable changes over sweeping rewrites. Follow normal
   automatic Codex PR review if enabled; no duplicate manual initial review.
7. Avoid adding a generic abstraction unless it meaningfully simplifies
   downstream applications.

## 8. Risk register and design questions

| Risk | Decision / evidence required |
| --- | --- |
| Template modules retain original GitHub module imports | Test a renamed generated project and regenerated templ sources |
| Activity demo remains wired into generic routes | Prove example removal with build/tests |
| Too many optional modules become mandatory JS overhead | Confirm modules are inert/removable; measure bundle/asset budget |
| Datastar Core vs Pro capability mismatch | Pin and verify features; keep free/native fallbacks |
| Enhanced requests diverge from canonical server URLs | Browser checks for reload/Back/Forward and error recovery |
| SSR markup works but browser lifecycle fails after morph | Chromium regression, cleanup and accessibility |
| Auth becomes a mandatory external-service requirement | Set explicit opt-in/configuration decision before implementation |
| Auth adds insecure dev defaults or client-held tokens | Threat model, Go-owned authorization, secure sessions, no secrets |
| CI marks skipped Chromium tests green | Distinguish Go suite pass from actual browser acceptance |
| Documentation promises unimplemented features | Update README alongside working code, not ahead of it |
| Developer hot reload weakens strict CSP | Keep Air's nonce-less inline browser proxy disabled; watch/rebuild server without changing CSP |

### Review checkpoints

- Can a developer generate a repository, rename it and begin implementing
  a different business domain **without first deleting an Activity Board**?
- Is every core module genuinely reusable outside of its current example?
- Does optional auth remain secure and practical without forcing a hosted
  provider on local first run?
- Are Datastar and browser features already in Core before a new extension
  is proposed?
- Are the template acceptance gates tested from the consumer's point of
  view, not only on the source repository?

**Next implementation target:** T1/T2 cleanup, starting with a fresh-template
bootstrap/removal test. Authentication follows as its own design and
implementation PR after the baseline is suitably decoupled.
