# Optional Datastar extensions

Extensions register through Datastar v1.0.4's exported plugin API. They require no
Node runtime, bundler, changes to the pinned core or central application JS.

## `data-dsx-query` — client-only URL state

Source: `assets/js/extensions/query.js`. The base layout includes this small
ES module. Remove its script tag if the generated application does not need it.
Without a matching attribute the extension is inert.

Example markup:

```html
<div data-signals="{view: 'list', pageSize: 20}" data-dsx-query="view,pageSize">
  <button type="button" data-on:click="$view = 'grid'">Grid</button>
  <button type="button" data-on:click="$view = 'list'">List</button>
  <output data-text="$view"></output>
</div>
```

- Only explicitly listed, predeclared **scalar** signals are synchronized.
  Supported types: string, boolean and finite number. Other values are rejected.
- URL parameters override defaults at initialization. On signal change, only
  listed query parameters are updated with `history.replaceState`; pathname,
  hash, unrelated query params and the existing history state are preserved.
  A signal equal to its initial default is omitted from the URL.
- `popstate` restores signal values, including defaults for absent parameters.
  Invalid numbers/booleans fall back to the declared default.
- Datastar's attribute cleanup removes the reactive effect and the event listener
  after DOM removal/morph. Each query parameter should have a single owner.
- Never bind private data, passwords, auth/session tokens or PII to the URL.

**Boundary:** this extension does **not** fetch server fragments, coordinate
requests, or re-render SSR data on Back/Forward. It is appropriate for purely
client-side presentation state (layout, density, expanded section), **not**
for Activity Board `q`, `category`, pagination or other server-owned filters.
For those, use native GET navigation until a separate history + Datastar
request-coordination adapter is implemented and verified. This is not a
drop-in replacement for Datastar Pro's full `data-query-string` functionality.

The `dsx-` namespace avoids collisions with official Datastar plugins.
Future extensions should document lifecycle, SSR/history implications, CSP
and browser regression tests before being enabled.

## `data-dsx-navigate` — server-backed GET navigation

Source: `assets/js/extensions/navigate.js`, loaded independently in the base
layout. The module is optional; without it or with JavaScript disabled,
the form continues to submit normally using GET. No SPA router, Node build
or custom SSE parser is introduced.

The smallest working integration uses a regular GET form:

```html
<form method="get" action="/activities" data-dsx-navigate="navigationURL">
  <input name="q" type="search" />
  <button type="submit">Filter</button>
  <p data-dsx-navigation-status role="status" aria-live="polite"></p>
</form>
```

The Go handler responds to a request marked `Datastar-Request: true` with a
**finite** Datastar SSE stream containing (1) at least one element patch and
(2) a signals patch with a top-level string `navigationURL` containing the
**normalized canonical path**. For example:

```json
{"activityPending": false, "navigationURL": "/activities?q=ship"}
```

The attribute value names that top-level signal field. Datastar Core handles
the SSE stream and DOM morphs. The extension delegates the fetch to the
existing Datastar `get` action using form encoding and a per-request
`AbortController`, so requests to different URLs cancel one another within
this form. Only the latest successful request can push a URL, and the URL is
committed **after** both the HTML patch and canonical path arrive. An
incomplete or interrupted stream **after any DOM patch** triggers a reload
of the last committed URL, including when the Datastar request rejects.
That "uncommitted DOM" state is retained across canceled requests: if the
replacement fails before receiving any patches of its own, the client still
reloads the last committed SSR URL instead of leaving the predecessor's
partially rendered results on screen.

Finite navigation disables **Datastar-level** transport retries with
`retryMaxCount: 0` (the pinned Datastar Core transport otherwise retries
network exceptions even with `retry: "never"`). Browsers may transparently
retransmit an idempotent GET if the TCP connection closes **before any HTTP
response headers**. That network-layer behavior is outside Datastar and
JavaScript retry controls; it must not be confused with Datastar-level
retries. The browser regression therefore starts an SSE response before
truncating it and checks for zero Datastar `retrying` events.

URLs are restricted to a **same-origin absolute path on the form's route**.
The client does not accept an arbitrary host, fragment, or the internal
`datastar` signal parameter as a canonical URL. Query strings are
server-authored, not guessed from form input.

`popstate` deliberately performs a **full document reload** so the URL,
input values, list, count, errors, and canonical link always agree. This
does not preserve client-only DOM state or implement a SPA router; normal
links and page refresh work unchanged.

### Dependent state

When server-owned filters change without a page reload, existing forms and
hidden redirect fields can otherwise keep a stale URL. Explicitly mark
elements that should follow the committed path:

- `data-dsx-navigation-sync="action"` on a form updates its action.
- `data-dsx-navigation-sync="value"` on a hidden input updates its value.
- `data-dsx-navigation-sync="hide-without-query"` on a link hides it when
  the committed path has no query parameters.
- `data-dsx-navigation-sync="clear-text"` clears transient status text after
  navigation, without affecting any submitted form fields.

The current page also keeps its `<link rel="canonical">` in sync while
preserving the configured public origin. The Activity Board uses these
markers for its create form, theme redirect and Clear filter link. It
also patches its error notice through templ on every filter response.

**Scope and limits:** Use one enhanced GET-form owner for a shared result
region. This is not a generic client-side router, and it does not enhance
POST/create flows, infinite scrolling, or cross-route navigation. Named
submitters and buttons overriding form submission retain native behavior.
When a native submitter is used during an in-flight enhanced GET, the plugin
first aborts and awaits the Datastar transport's submit-listener cleanup,
then reissues the native form submission with its original submitter.
This avoids the pinned Datastar transport swallowing the fallback submit.
A failed request leaves the last committed URL and results unchanged and
shows a short accessible status. Do not include confidential data in URL
filters. Browser tests cover normal submission, Back/Forward, stale
responses from different URLs, failure handling and CSP compatibility.
