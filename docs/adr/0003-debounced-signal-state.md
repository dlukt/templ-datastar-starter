# ADR 0003: Prefer Core debounce over a signal extension

Status: accepted; discovery outcome for [issue #8](https://github.com/dlukt/templ-datastar-starter/issues/8).

## Decision

Do not add `data-dsx-debounce`. No current template use case justifies another
plugin. Core v1.0.4 already provides trailing event debounce and throttle.
An input can update its bound signal immediately while a debounced handler
copies that value to an explicitly named output signal.

The concrete candidate is a client-only preview: typing remains responsive,
while expensive preview consumers observe `settledDraft` after typing stops.
This is expressible with Core and one assignment; see the
[recipe](../extensions.md#debounced-values--use-core).
The Activity Board submits server-owned filters through a GET form and does
not currently need a second, delayed filter signal.

## Alternatives checked against the pinned bundle

| Approach | Fits | Limits / cost |
| --- | --- | --- |
| `data-on:input__debounce.300ms` plus `data-bind` | Immediate input and a separate delayed scalar; debounced actions | Triggered by input events, not arbitrary signal writes; pending timers need an ownership guard when removing the element |
| `data-on-signal-patch__debounce.300ms` with a source filter | Apparently offers arbitrary-source debounce | In v1.0.4 timing runs **before** filtering: a later unrelated patch can replace the pending source patch and suppress the assignment. Cleanup removes the listener but does not cancel a pending timer |
| Application-local `effect` plus native `setTimeout` / `clearTimeout` | Arbitrary source writers, explicit timer ownership | Requires the application's component lifecycle to call a disposer on morph/removal; a `data-effect` expression's returned function is **not** a cleanup hook in v1.0.4 |
| New `dsx-debounce` attribute | Could package source/output validation and lifecycle cleanup | Adds API, path/type/delay validation, ownership rules and timer maintenance without an established consumer |

For an application that already owns component setup/disposal, this is the
small timer portion of an arbitrary-source implementation (inside its own
optional module, importing from the existing local Core):

```js
import { effect, getPath, mergePaths } from "/assets/js/datastar.js";

// Declare draft and settledDraft first. Call stopSettling() from the
// component's cleanup BEFORE replacing/removing its owner.
let timer;
const stopWatching = effect(() => {
  const value = getPath("draft");
  clearTimeout(timer);
  timer = setTimeout(() => mergePaths([["settledDraft", value]]), 300);
});
const stopSettling = () => {
  stopWatching();
  clearTimeout(timer);
};
```

This schedules the initial source value, captures each scalar without string
interpolation, reads only the source (no output subscription/cycle), and
replaces the previous timer on each change. It is a sketch for an **existing
application lifecycle**, not a drop-in morph-safe attribute. Do not paste it
into `app.js` or assume Datastar will call `stopSettling` automatically.

## Lifecycle boundary

The pinned Core cancels a superseded debounce timer when another input event
arrives. Removing/replacing an owner or its handler attribute removes the
event listener, but **does not cancel a callback already scheduled**.
The recipe's `el.isConnected` guard suppresses writes from a detached owner;
it does not cancel the timer, handle removing/re-adding the same node, or
invalidate a handler changed by an in-place morph. Keep that recipe's handler
stable. A component requiring stronger guarantees must explicitly dispose
its timer before reconfiguration/removal.

Revisit the extension only with a concrete consumer whose sources have
multiple writers and whose morph/reconfiguration lifecycle cannot be handled
simply in the application. That proposal must define distinct source/output
paths, scalar types, initial-value and delay semantics, one-way ownership,
and cancellation on changes, in-place reconfiguration and removal. It must
include Chromium regressions before being enabled. Core's timer cleanup
limitation alone is not evidence of a template-level need.

## Evidence and checks

The source review uses the pinned v1.0.4 implementation, not current unpinned
documentation:

- [Timing wrappers](https://github.com/starfederation/datastar/blob/v1.0.4/library/src/utils/timing.ts)
- [Event handler and cleanup](https://github.com/starfederation/datastar/blob/v1.0.4/library/src/plugins/attributes/on.ts)
- [Signal-patch filtering after timing](https://github.com/starfederation/datastar/blob/v1.0.4/library/src/plugins/attributes/onSignalPatch.ts)
- [Effect attribute](https://github.com/starfederation/datastar/blob/v1.0.4/library/src/plugins/attributes/effect.ts) and [reactive effect disposal](https://github.com/starfederation/datastar/blob/v1.0.4/library/src/engine/signals.ts)

`TestDatastarDebounceBrowser` exercises the served bundle in real Chromium:
immediate bound input; rapid edits producing one trailing output; string,
number and boolean values; pending callbacks after owner removal and handler
replacement; guarded detached-owner writes; signal-patch filtering's timing
boundary; and nonce CSP without policy violations. Test-only markup keeps
the starter free of another demo or production script.

Run `make test` with Chromium installed (or `CHROME` set); a skipped browser
test is not browser evidence. `make test-e2e` checks the production binary,
including the pinned Core checksum and strict CSP.
