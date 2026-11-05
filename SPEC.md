# Go + templ Starter — Shared Reference Specification

Status: Draft v1
Applies to:
- `dlukt/templ-htmx-starter`
- `dlukt/templ-datastar-starter`

## 1. Purpose

Build two **usable GitHub template repositories**, not two proof-of-concept snippets. They must deliver the same functional, accessible and visually consistent server-rendered application while differing primarily in how the browser requests, receives, and applies HTML updates:

- `templ-htmx-starter`: HTMX
- `templ-datastar-starter`: Datastar

Both must be suitable as foundations for SEO-sensitive websites with interactive application features. The comparison should reveal real maintenance and developer-experience trade-offs, not differences caused by unrelated architecture or visual design.

## 2. Non-negotiable architecture

- **Runtime:** Go, `net/http` (`ServeMux`) and `templ`; a single Go server owns all HTTP endpoints.
- **Rendering:** Initial page is complete semantic HTML rendered by Go; subsequent HTML fragments are rendered from the **same** reusable templ components and view models.
- **UI:** One shadcn-style design system, implemented with a compatible templ UI library where practical. Select and document the library and version before implementation. Do not silently mix incompatible component libraries.
- **Styling:** Tailwind CSS plus a shared set of semantic CSS custom-property tokens (see §4).
- **Browser behavior:** Framework-specific HTMX or Datastar transport; framework-neutral Web Components or focused vanilla-JS controllers for behavior that must persist or evolve without a server request (e.g. relative time).
- **No production Node.js server.** Node/Bun may be used for build-time tooling if the chosen UI stack needs it. Generated CSS and JS must be served as static assets by Go.
- **No React/Vue/Svelte SPA, no second rendering engine, no client-side copy of business rules.**
- **No database, authentication or external services required to run the demo.** Use deterministic in-memory fixtures and clearly isolated adapters to keep the starter lightweight.
- Prefer native HTML behavior first, then progressive enhancement. Preserve usable baseline navigation and forms with JavaScript disabled.

## 3. Shared reference application: Activity Board

Both repositories implement an **identical** responsive Activity Board demo: header, navigation, theme switcher, search/filter controls, activity list, entry creation, status region, and an interactive component gallery.

### A. SSR, navigation, and SEO

1. `GET /` returns a fully rendered page without requiring JavaScript or hydration.
2. Initial HTML contains meaningful headings, content, links, a unique page title, meta description, and canonical URL derived from a configured base URL.
3. `GET /activities` provides a shareable, crawlable list URL with query-string filters; direct loading, refresh, and browser Back/Forward work.
4. Every activity has a stable URL (`/activities/{id}`) and is reachable through a normal `<a href>`.
5. Without JavaScript: navigation, GET-based filtering and the basic create form still work using normal HTTP responses/redirects. Enhancements must not replace these fundamentals.

### B. HTML partials and forms

1. Searching or filtering updates the activity list and result count **without full-page navigation** when JavaScript is available.
2. A single interaction can update **two distinct DOM targets** (list and count) without an application-specific imperative DOM manipulation function.
3. Creating an activity validates input on the server and renders success or validation errors; preserve user-entered values on error.
4. Show `loading`, `empty`, `success`, and `error` states with consistent UI and `aria-live` where appropriate.
5. Support a **Load more** action that appends activities with stable identities and avoids duplicates.
6. All state that belongs in the URL (filters, pagination cursors where applicable) remains linkable and behaves properly with Back/Forward.

### C. Reactive client-only behavior: relative timestamps

This is a **hard acceptance test**, inspired by the HTMX time-ago issue:

1. A button creates a new activity with a server-provided **absolute UTC timestamp** (ISO 8601 in a `<time datetime="...">` or equivalent semantic element).
2. The UI displays a localized relative representation such as “now”, “1 minute ago”, “2 minutes ago”.
3. **All previously displayed relative timestamps continue to advance automatically in the browser**, even if no new server requests occur. Creating a second or third activity must not leave earlier entries frozen at “now”.
4. Dynamically inserted and morphed entries must initialize/update correctly without duplicate timers, detached observers or memory leaks.
5. Preserve a meaningful absolute or formatted timestamp as the no-JavaScript fallback; the server must **not** pre-render a relative string as the only source of truth.
6. Prefer a reusable framework-neutral Web Component (`<relative-time>`) or a well-supported equivalent. Use a single shared scheduler or appropriately managed lifecycle; respect locale, `Intl.RelativeTimeFormat`, and accessible `title`/date details.

### D. Component interactions and animations

The same component gallery and styling must demonstrate:

1. Accessible dropdown menu (keyboard navigation, focus management, Escape-to-close).
2. Accessible modal dialog (focus trap/return, Escape, overlay behavior).
3. Tooltip (pointer and keyboard focus, no essential information shown only on hover).
4. Theme switcher (light/dark; `prefers-color-scheme` as initial preference; persist preference if appropriate).
5. Smooth open/close animations using shared motion tokens, including graceful handling of `prefers-reduced-motion: reduce`.
6. **After a partial swap or morph, all interactions still work**; no lost listeners, double initialization or stuck open state.

Use native browser APIs, selected UI-kit behavior and framework-neutral controllers wherever possible. Create custom Web Components only where they provide clear lifecycle or encapsulation benefits. Prefer **Light DOM** for controls that should inherit Tailwind/shadcn styles; document each use of Shadow DOM and how tokens/parts are exposed.

### E. Streaming / server-originated updates

1. Provide a demo action simulating a task with at least three progress states and completion.
2. Show incremental updates in the browser, using SSE or the transport natively recommended by each framework; keep the server interface testable.
3. Clearly distinguish a finite streaming response from an ongoing subscription, if both are demonstrated.
4. Handle disconnect, cancellation and terminal/error states; do not leak handlers or keep a connection alive unnecessarily.
5. Keep the functionality equivalent, even if the wire protocol differs between frameworks.

## 4. Shared design system

The two demos must look deliberately indistinguishable at the same viewport/theme. Avoid separate copies of hand-tuned styling that drift over time.

- Semantic CSS tokens: `--background`, `--foreground`, `--card`, `--card-foreground`, `--popover`, `--popover-foreground`, `--primary`, `--primary-foreground`, `--secondary`, `--muted`, `--muted-foreground`, `--accent`, `--destructive`, `--border`, `--input`, `--ring`, `--radius` (and needed semantic variants).
- Motion tokens: shared duration and easing variables (e.g. `--motion-fast`, `--motion-normal`, `--motion-ease`) with reduced-motion handling.
- Shared typography scale, spacing, radii, focus styles, disabled/error states, and overlay elevation/stacking rules.
- Theme switching changes CSS variables centrally; all templ-generated and Web Component content follows the same theme.
- Do **not** hardcode colors or animation timings inside JS component logic.
- Maintain a small visual reference page/screenshot baseline for desktop and mobile, in light and dark mode.

Recommended source-of-truth: a versioned `assets/css/tokens.css` file kept **byte-identical** between the two repositories initially. Later extraction to a shared package is optional and should not be required for users of either starter.

## 5. HTTP contracts and project structure

Use routes and names consistent with Go idioms. Suggested paths (transport-specific endpoints may differ):

- `GET /` — home and component gallery
- `GET /activities` — SSR list, filters
- `GET /activities/{id}` — SSR detail
- `POST /activities` — form-backed creation with normal HTTP fallback
- `GET /_fragments/activities` — optional fragment endpoint (or content negotiation on the canonical URL)
- `GET /demo/progress` — finite progress stream (or framework-conventional equivalent)
- `GET /healthz` — simple health endpoint

Suggested layout:

```text
cmd/server/main.go
internal/http/                # routes, handlers, middleware
internal/activity/            # domain/service + fixtures
internal/views/pages/         # templ full pages
internal/views/components/    # shared templ components
internal/views/fragments/     # templ fragment composition
assets/css/tokens.css
assets/css/app.css
assets/js/components/         # framework-neutral browser behaviors
assets/js/                   # HTMX OR Datastar integration
web/                          # optional public/static output
```

Handlers should obtain data from services, build view models, and render; avoid mixing transport-specific selectors/headers with domain logic.

## 6. Quality, accessibility, security

- Responsive layouts at mobile and desktop widths; keyboard-only usability.
- Use meaningful HTML, labels, focus-visible styles and appropriate ARIA; avoid unnecessary ARIA when native HTML suffices.
- Escape untrusted input, do not use unsafe HTML insertion or inline executable responses for redirects/DOM manipulation.
- State-changing requests using cookies must have a clear CSRF strategy; document the approach even if the initial demo has no authentication.
- Handle validation errors, unavailable data, malformed input and server errors without broken UI state.
- Prefer a CSP-compatible implementation; document any restrictions or necessary exceptions.
- Keep JavaScript bundles small, use explicit dependencies, pin versions, provide reproducible builds.
- `go test ./...` passes, including handler tests with `httptest`.
- Browser smoke/E2E tests cover critical client behavior (Playwright or equivalent; tool only needed at test/build time).

## 7. Required acceptance checks

The two repos must satisfy the **same** checks:

| ID | Check | Pass condition |
| --- | --- | --- |
| SEO-01 | Load `/activities` with JS disabled | Useful server-rendered content and navigable links |
| SEO-02 | Direct-load detail URL | Full HTML with title and metadata |
| PE-01 | Filter with JS disabled | Results change through normal form navigation |
| PART-01 | Filter with JS enabled | Activity list and result count update without full reload |
| PART-02 | Load more | New entries appended without duplicates |
| FORM-01 | Invalid create request | Visible errors, preserved input, no creation |
| TIME-01 | Create three entries over time | Older relative labels keep updating without requests |
| TIME-02 | Replace/morph list | Relative-time behavior survives without duplicate timers |
| UI-01 | Dropdown/dialog/tooltip | Keyboard, focus and Escape behavior correct |
| UI-02 | Partial update with controls | Interactions still work; no duplicate handlers |
| THEME-01 | Toggle light/dark | All components and Web Components share tokens |
| MOTION-01 | Reduced-motion preference | Non-essential animation is suppressed/reduced |
| SSE-01 | Start simulated job | At least three progressive states, success and error handling |
| BUILD-01 | Production run | Go serves built static assets; no Node server |
| TEST-01 | Automated checks | Go tests + browser smoke tests pass |

## 8. Fair comparison: record the trade-offs

Every repository includes a `COMPARISON.md` recording the **same** measures after implementation:

- Production JS/CSS transfer size (minified + compressed, state measurement method).
- Number of direct browser dependencies and build-time tooling dependencies.
- Line counts for transport-specific integration, Web Component/controller code, handlers, and templ components (separately; don't conflate generated code).
- Network round trips for search/filter, create, load more and progress demo.
- Browser lifecycle issues observed after swap/morph and how they were resolved.
- Progressive-enhancement limitations, SEO/URL behavior, streaming complexity, accessibility issues.
- Short qualitative notes: API clarity, ease of testing, ease of using code-generation tools.

Do not optimize the implementation to win a metric at the cost of functionality or maintainability. Avoid premature performance claims; benchmark under equivalent conditions.

## 9. Delivery and definition of done

Each starter must contain:

- `README.md` with screenshots, quickstart, architecture diagram, production build/run instructions and example of creating a new repo from the GitHub template.
- `SPEC.md` (this contract, identical across both repos).
- `COMPARISON.md` with framework-specific findings and actual measurements.
- A small set of clear make/task targets (`dev`, `build`, `test`, `test-e2e`) or equivalent documented commands.
- Working Activity Board with the acceptance cases above.
- No secrets or environment-specific values committed.

**Milestones:**

1. **Baseline:** Go server + templ SSR + shared tokens + component gallery + no-JS behavior.
2. **Partials:** filter, count, create, errors, load more, URL/history behavior.
3. **Client lifecycle:** relative-time Web Component, overlays, animation and swap/morph stability.
4. **Streaming + tests:** progress demo, cancellation/error handling, test automation, comparative measurements.

Framework-specific choices should be documented in each repo's README/COMPARISON, not by weakening the shared acceptance criteria.