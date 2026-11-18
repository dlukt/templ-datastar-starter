# Go + templ + Datastar Starter — Specification

Status: **Template-first draft v2**  
Applies to: `dlukt/templ-datastar-starter`  
Product: a **general-purpose GitHub template**, not the Activity Board application.

## 1. Goal and user experience

A developer selects **Use this template**, gives the repository a new name,
follows a short setup guide, and immediately has a working foundation for
**their own** server-rendered web application using Go, templ, Datastar and a
consistent UI system.

Success means the generated project:
- builds, starts and passes tests without editing unrelated demo code;
- has a clear place to add routes, handlers, views, configuration and features;
- works as semantic server-rendered HTML before JavaScript is applied;
- provides documented, composable patterns for Datastar and ordinary HTTP;
- is not coupled to activity entities, fixtures or a particular business domain.

A few attractive, working examples are useful **documentation**, not a second
product that every downstream application must maintain.

## 2. Core principles and architecture

The default foundation MUST remain small, dependable and broadly usable.

1. **One Go server:** Go `net/http` and `http.ServeMux`, `templ` views and a
   self-contained production binary serving the locally built/embedded assets.
2. **Server-side truth:** Go owns domain rules, authorization, validation and
   rendered HTML. Initial pages are complete and useful to browsers, users,
   crawlers and no-JS clients. Reusable templ components may also render
   Datastar fragment responses.
3. **Progressive enhancement:** Start with native links and GET/POST forms.
   Datastar Core supplies declarative signals, actions, events and DOM updates;
   JavaScript must not become a mandatory client-side rendering layer.
4. **UI foundation:** A documented, pinned shadcn-templ-compatible component
   set, Tailwind CSS and one authoritative set of semantic CSS design tokens.
   Accessible controls, responsive behavior, theme and reduced motion work
   together without application-specific styling hacks.
5. **Focused extensions:** Browser-only additions live in individually
   documented, independently removable ES modules. Do not grow a monolithic
   `app.js`, a general client router or a second framework.
6. **Reproducibility:** Pin Go/tooling, Datastar Core, Datastar Go SDK, UI
   components and build assets; serve required JS/CSS locally. No Node.js
   runtime or mandatory bundler is required for the running server.
7. **Secure defaults:** Untrusted input stays untrusted, server renders escape
   output, state-changing requests have a deliberate CSRF strategy, and the
   browser uses a strict tested CSP. No committed credentials.
8. **Optional integrations:** No database, identity service, cloud account or
   paid Datastar Pro feature is required to run the baseline starter. Added
   integrations must not make the minimal template unusable without them.

Neither the starter nor its demo should prescribe a domain model, database,
ORM, auth provider, cloud platform or deployment target.

## 3. Required starter foundation

### 3.1 Bootstrap and first run

- A fresh generated GitHub repository has an unambiguous **rename/setup
  workflow** for its Go module path and project identifiers. Template-relative
  references and generated templ code must resolve without manual grep/replace.
- Document the exact prerequisites and short commands for development, build,
  tests and production. Default configuration runs locally without external
  services; production configuration is explicit and validated. Provide
  optional Go/templ **hot restart** via Air for local development, without
  requiring Air or a browser reload proxy in production or basic setup.
- The resulting project has a generic, useful home page, health endpoint,
  shared layout, error handling, and obvious extension points for routing,
  view models, handlers and static assets.
- If setup renames files or module references, the workflow must be
  repeatable or fail safely; it must not damage user files or silently
  overwrite customizations.
- Creating an actual fresh repository from the template, applying setup and
  running its tests is a **release gate** (not merely testing the source repo).

### 3.2 Server rendering and HTTP patterns

Provide lean, domain-independent patterns and documentation for:
- complete SSR documents, canonical URLs, metadata, semantic navigation,
  a consistent 404 and safe error handling;
- native GET/POST forms with server validation, meaningful error feedback,
  appropriate redirects and no-JS operation;
- templ-rendered fragments and correct Datastar request negotiation,
  single/multi-target patches, finite SSE framing and explicit request
  cancellation **when those patterns are demonstrated**;
- URL/history coordination for opt-in enhanced navigation, without Datastar
  Pro or duplicated server-side filtering logic;
- one clear home for application-specific code, with no demo-owned
  dependencies hidden in generic HTTP middleware or layouts.

Not every pattern requires a distinct route in the default project.
A small optional examples area or clearly removable demonstration is
acceptable. Example correctness is required **when an example is included**.

### 3.3 Design system and accessibility

- Version and document the chosen shadcn-templ preset, Tailwind build, icons
  and component behavior assets.
- Keep colors, focus, typography, spacing, radii, animation and elevations in
  shared semantic design tokens; do not hardcode them into JavaScript.
- Offer useful component examples (e.g. dialog, menu, tooltip, form controls)
  while keeping examples removable without deleting shared UI primitives.
- Keyboard, focus return, Escape, accessible names, status announcements,
  mobile layout, system theme preference and reduced motion must be checked.
- DOM morphs must not strand UI-kit listeners or duplicate subscriptions.

### 3.4 Optional Datastar extensions

The template currently offers these **independent opt-in modules**:

| Module | Responsibility |
| --- | --- |
| `data-dsx-query` | Client-only URL query synchronization |
| `data-dsx-navigate` | Enhanced GET/SSR navigation with safe URL/history |
| `data-dsx-persist` | Explicit safe scalar signal persistence in browser storage |
| `data-dsx-media` | CSS media query results as boolean signals |
| `data-dsx-resize` | Content-box dimensions and hysteretic compact state from an explicit element |
| `data-dsx-intersect` | Intersection visibility as boolean signals |
| `data-dsx-scroll` | Explicit window/container scroll state with frame coalescing and hysteresis |
| `data-dsx-debounce` | Lifecycle-safe trailing scalar state from explicit source/output signals |
| `data-dsx-clipboard` | User-initiated plain-text copy from an explicit public source with accessible feedback |
| `data-dsx-network` | Browser connectivity hint as a predeclared boolean signal |

They must remain inert without matching markup and removable without
breaking native navigation, server rendering or unrelated components.
Every extension documents signal ownership, SSR fallback, browser support,
lifecycle cleanup, CSP and tests. Never duplicate built-in Datastar features
just to add an extension. Ideas tracked in separate GitHub issues are **not**
mandatory release requirements.

Evaluate reusable capabilities against realistic applications generated
from this template. Their absence from the bundled demo is not evidence
that a general-purpose capability is unnecessary. Compare against Core and
native alternatives, including lifecycle, accessibility and repetition
across downstream applications; examples illustrate these decisions rather
than defining the product's limits.

## 4. Examples are replaceable, not the product

The existing **Activity Board** is allowed as a temporary/reference example,
but it MUST NOT define the starter's public architecture or acceptance criteria.

- Its activity types, routes, fixtures, ordering rules, filters, fake
  persistence and UI wording are **demo-only**, not dependencies of generic
  packages, root layout, config or setup tooling.
- A downstream user can remove all example routes, handlers, pages, fixtures
  and their tests without damaging shared components, middleware, Datastar
  extensions, normal build or the generic home/health routes.
- Prefer a compact example gallery or standalone recipes for: an SSR page,
  accessible form, Datastar partial/SSE interaction and client-only signal.
  Examples do not have to implement a complete CRUD product.
- **Not required for template completion:** Activity Board load-more cursors,
  filtered create races, three live relative-time cards, a simulated
  multi-stage background job, or any specific activity-business behavior.
  Such features may be implemented only to demonstrate a reusable pattern
  with a clear maintenance benefit.
- Preserve behavior of existing examples during refactoring, or document
  their intentional removal and update affected tests. Do not discard
  security/accessibility checks just because the demo is optional.

## 5. Authentication: planned separate feature

Authentication is desired as a **first-class, reusable starter capability**,
but implementation and protocol/provider choices belong in a **separate
focused PR after the template-first cleanup**. This documentation-only
re-scope does not implement or silently enable authentication.

The follow-up design must decide:
- opt-in vs local default mode, with an out-of-the-box app still runnable
  without an external identity provider;
- provider-neutral authentication boundaries and a practical OIDC/OAuth2
  integration path where appropriate;
- session creation, expiration, renewal and logout, secure/HttpOnly/SameSite
  cookies, CSRF, state/nonce/PKCE where applicable, and access control in Go;
- user identity vs authorization roles, test doubles for protected routes,
  deployment secrets and failure/redirect behavior;
- coexistence with strict CSP, templ SSR, Datastar fragment requests and
  progressive enhancement.

Never mistake client signals for authority, expose tokens to browser storage,
or treat a demo login screen as production-ready authentication. Auth requires
its own threat model, tests and documentation before the README can advertise
it as a working feature.

## 6. Quality, security and maintenance

- Run unit/HTTP integration tests with `go test ./...`; test handlers and
  templ rendering with `httptest` where practical.
- Verify the production binary serves the necessary CSS/JS locally, with
  correct MIME types and no Node runtime.
- Maintain real Chromium/browser regressions for Datastar interactions,
  morph cleanup, nonce CSP, keyboard and reduced motion. Browser tests
  that skip because Chromium is unavailable are **not a passing browser gate**.
- Protect state-changing endpoints with an appropriate CSRF approach.
  Validate/sanitize inputs server-side and escape untrusted output. Avoid
  executable server-sent JavaScript; keep SSR and enhanced requests coherent.
- Give every response an appropriate security/cache contract; canonical URLs
  must not expose arbitrary client signals, auth tokens or private data.
- Keep builds and module/toolchain changes reproducible, dependencies
  visible, and documentation truthful about tests actually run.
- Favor removal of obsolete adapters, demo coupling and duplicated
  responsibilities over adding generic abstractions without a use case.

## 7. Template acceptance gates

These replace the old **Activity Board-specific** acceptance matrix.
They apply to the **generated template**, not to how feature-rich a demo is.

| ID | Pass condition |
| --- | --- |
| `TPL-01` | A new GitHub-template-derived repository can be initialized with its own module path/project name through documented setup. |
| `TPL-02` | Fresh setup builds, starts and runs Go tests without external services or unrelated demo editing. |
| `TPL-03` | Demo-specific handlers, routes and fixtures are removable without breaking generic routes, layout, extensions or build. |
| `SSR-01` | Generic pages render complete accessible semantic HTML with metadata and working links, including without JS. |
| `HTTP-01` | Generic HTTP error, form/validation and templ rendering patterns are documented and independently reusable. |
| `DS-01` | Included Datastar patterns use pinned Core + Go SDK and SSR-compatible progressive enhancement; no mandatory Pro features. |
| `EXT-01` | Each included optional extension is isolated, lifecycle-safe, tested and inert without its attribute. |
| `UI-01` | Shared components/theme/tokens behave correctly at mobile/desktop sizes, keyboard interaction and reduced-motion settings. |
| `SEC-01` | CSP, input escaping, CSRF approach, correct response headers and no-committed-secrets checks pass. |
| `BUILD-01` | Production Go binary embeds/serves all required assets with no Node.js server. |
| `TEST-01` | Go tests, production smoke and applicable real-browser tests pass; missing browser coverage is reported, not hidden. |
| `DOC-01` | README explains template creation, setup, structure, extension points, example removal, security boundaries and production run. |

## 8. Definition of done and delivery

Template v1 is ready when **all applicable template acceptance gates** pass
in a clean generated repository. Required deliverables include:

- working Go/templ/Datastar foundation and a generic, minimal starting UI;
- pinned local assets, shared component/theme system and opt-in extensions;
- documented setup, build, test, production run and demo-removal workflow;
- automated tests including browser checks where required;
- no hidden service, paid dependency, credentials or copied Activity Board
  logic necessary to start a new application.

Delivery priorities are: **template bootstrap → demo/core separation →
reusable pattern hardening → release verification**. Authentication is the
next separately scoped design/implementation track and should not block
this cleanup PR.

`PLAN.md` is the implementation plan for this specification. Future optional
extensions and examples belong in focused issues, not in mandatory
domain-specific acceptance tests.
