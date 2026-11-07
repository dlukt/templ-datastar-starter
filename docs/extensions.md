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
