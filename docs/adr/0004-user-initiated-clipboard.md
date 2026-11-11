# ADR 0004: Use native text copy with a Core click handler

Status: accepted; discovery outcome for [issue #9](https://github.com/dlukt/templ-datastar-starter/issues/9).

## Decision

Do not add `data-dsx-clipboard`. The candidate use case is copying an
explicit public canonical share URL. Core v1.0.4 already supplies the click
handler; the browser supplies `navigator.clipboard.writeText`. There are no
existing copy controls or multiple real consumers in the starter that would
benefit from another attribute/action API.

The [documented recipe](../extensions.md#copying-public-text--use-the-clipboard-api)
adds a copy button to visible, selectable SSR text. It handles unavailable
APIs, rejected writes, accessible status and stale asynchronous completion
locally. It requires neither Datastar Pro's `@clipboard` action nor another
module. It is documentation, not a new default application demo.

## Alternatives

| Approach | Benefit | Cost / boundary |
| --- | --- | --- |
| Visible readonly text, native selection and browser Copy | Works with no JavaScript, no permissions and no secure-context Clipboard API | A few manual actions; retain this as the fallback |
| Direct `navigator.clipboard.writeText` in `data-on:click` | One explicit source; native keyboard/pointer button; no dependency | The application supplies pending/success/failure UI and guards asynchronous completion |
| Small application-local native click listener | Same browser behavior; suitable for an existing component lifecycle | Own setup/disposal and avoid duplicate listeners after morphs |
| New `dsx-clipboard` attribute/action | Could standardize repeated status and source selection | New API, ownership, concurrency and lifecycle contracts without multiple established consumers; cannot remove browser permission/gesture restrictions |

No hidden textarea, global keyboard handler, automatic clipboard read,
HTML-copy path, permission preflight or `execCommand` fallback is added.
Public text remains available when the optional button cannot copy.

## Boundaries

The button calls the write API synchronously within a trusted activation,
before its first `await`. The recipe also requires a secure context and
active user activation, even where a browser's permission grant might allow
background writes. Browser permission prompts and policy differ; handle
rejection as normal and announce success only on fulfillment.

The source is an explicit readonly input containing a server-escaped public
URL. Copy no secrets, credentials, tokens, private data, arbitrary HTML or
implicit full browser URLs. No clipboard data is read by the recipe.

Mark the pending button `aria-disabled` and block repeated activation in
the handler, retaining keyboard focus. Keep
asynchronous state scoped to the original elements and latest attempt;
skip completion feedback if nodes detach or the source/handler changes.
Core disposes its element listener on removal/morph. Clipboard writes have
no abort operation: a morph cannot undo a write already handed to the
browser. Source changes should render a fresh empty status.

Revisit an extension when multiple real features repeat this behavior and
a shared source/status/ownership contract meaningfully simplifies them.
Any implementation must preserve these boundaries, native/manual fallback,
strict nonce CSP and real success/failure browser coverage.

## Evidence and validation

The implementation contracts checked are the
[Clipboard API specification](https://w3c.github.io/clipboard-apis/#dom-clipboard-writetext),
[writeText documentation](https://developer.mozilla.org/en-US/docs/Web/API/Clipboard/writeText),
and pinned Core's [event handler](https://github.com/starfederation/datastar/blob/v1.0.4/library/src/plugins/attributes/on.ts)
and [expression compiler](https://github.com/starfederation/datastar/blob/v1.0.4/library/src/engine/engine.ts).

`TestDatastarClipboardBrowser` renders the exact documented HTML with the
starter's real base layout, local Core and nonce CSP. Chromium checks trusted
Enter/Space activation, a real clipboard write and permission denial,
unavailable-API feedback, pending and stale completion across DOM changes,
inert synthetic clicks, and the selectable SSR fallback with scripts
disabled. Permission overrides and controlled promises belong only to the
test browser; real permission success/failure tests do not replace the API.

Run `make test` with Chromium installed (or `CHROME` set) and
`make test-e2e`. Missing Chromium is reported as skipped coverage, not
browser evidence. No production script, layout, asset pin or dependency
changes are necessary.
