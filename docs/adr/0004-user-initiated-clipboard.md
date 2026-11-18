# ADR 0004 — User-initiated clipboard writes

**Status** Accepted for [issue #9](https://github.com/dlukt/templ-datastar-starter/issues/9).

## Options

| Approach | Use and trade-off |
| --- | --- |
| Native selection and Copy | Works in server-rendered HTML with a read-only field. Users select the value and invoke their browser or OS Copy command. |
| Datastar Core click expression | A reasonable fit for a one-off button or custom interaction. Each consumer maintains source selection, permission and pending feedback, focus, and stale completion checks. |
| Optional `data-dsx-clipboard` | Uses a button, a read-only source and a status element. The module owns the shared write and lifecycle behavior. |

## Decision

Use the [optional attribute](../extensions.md#data-dsx-clipboard--copy-explicit-public-text)
when apps need repeatable copy controls. A public share URL needs a single-line
canonical value, while a generated example needs selectable multiline text.
Public reference IDs can use the same single-line form. All of these controls
have the same activation, permission, focus, pending and morph requirements.
The same two ID references cover both field types and replace the full
Core click expression in each control.

Keep the native selectable field as the baseline and retain the
[Core recipe](../extensions.md#copying-public-text--use-the-clipboard-api)
for one-off behavior. The extension invokes `navigator.clipboard.writeText`
from the trusted click and treats rejection or an unavailable API as copy
failure. The button owns its status and pending write. A changed binding,
target node or source value invalidates stale feedback. A browser write
already in flight can still complete after a morph.

## Evidence

`TestDatastarClipboardBrowser` exercises the documented Core recipe and
extension in Chromium under the starter's nonce CSP. It covers real clipboard
success and denial, Enter and Space activation, pending focus, unsupported API
and secure-context checks, stale completions after a Datastar morph, and
selectable server-rendered text with JavaScript disabled. The extension cases
verify multiline text, independent controls and attribute removal.

See the [Clipboard API specification](https://w3c.github.io/clipboard-apis/#dom-clipboard-writetext)
and [pinned Core event handling](https://github.com/starfederation/datastar/blob/v1.0.4/library/src/plugins/attributes/on.ts).
