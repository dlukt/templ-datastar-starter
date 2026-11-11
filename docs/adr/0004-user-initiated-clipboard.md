# ADR 0004: Clipboard interactions — reassess reusable downstream behavior

Status: previous rejection withdrawn; implementation decision requires reassessment for [issue #9](https://github.com/dlukt/templ-datastar-starter/issues/9).

## Scope correction

The absence of copy controls in the demo is not a reason to reject a useful
capability in a general-purpose template. The earlier rejection used that
criterion and is withdrawn. A working local Clipboard API recipe proves one
implementation is possible; it does not establish that repeated downstream
applications should each maintain source/status/concurrency logic.

## Confirmed building blocks and limits

The [Core click recipe](../extensions.md#copying-public-text--use-the-clipboard-api)
uses `navigator.clipboard.writeText` on an explicit public text source, with
an accessible native button, visible manual-copy fallback, pending state,
success/failure feedback and stale-completion guards. It keeps focus during
pending work and never reads the clipboard.

Public share links, generated non-sensitive code snippets, public identifiers
and exportable result text are reusable downstream interaction patterns.
Compare the repeated accessible feedback, source selection, concurrency and
morph ownership against a small optional helper. Browser APIs remain the
transport; a helper cannot bypass gesture, secure-context or permission
requirements, or undo a write already handed to the browser.

## Next decision

Evaluate a reusable explicit plain-text source/status contract against the
local expression and native/manual UX across those application patterns.
Retain keyboard activation, accurate rejection handling, no read/paste or
secret/HTML copying, no global listeners, lifecycle-safe completion and the
SSR fallback. No demo consumer is required. This ADR does not claim a
clipboard extension has been implemented or that the issue is resolved.

## Existing evidence

`TestDatastarClipboardBrowser` tests the exact local recipe with actual
Chromium clipboard success and denial, keyboard/focus behavior, unavailable
API handling, controlled pending/morph cases, no-JS and strict nonce CSP.
Those are useful requirements and building blocks for the reassessment.
References: [Clipboard API](https://w3c.github.io/clipboard-apis/#dom-clipboard-writetext),
[writeText](https://developer.mozilla.org/en-US/docs/Web/API/Clipboard/writeText)
and pinned [Core event handling](https://github.com/starfederation/datastar/blob/v1.0.4/library/src/plugins/attributes/on.ts).
