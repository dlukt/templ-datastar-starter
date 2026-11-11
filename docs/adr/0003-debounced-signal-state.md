# ADR 0003: Debounced state — reassess reusable downstream behavior

Status: previous rejection withdrawn; implementation decision requires reassessment for [issue #8](https://github.com/dlukt/templ-datastar-starter/issues/8).

## Scope correction

This template is a foundation for many applications. Whether its bundled
Activity Board needs delayed state is not a valid decision gate. The earlier
no-extension conclusion used that criterion and is withdrawn. The Core
recipe and browser findings below remain useful evidence, not a substitute
for evaluating a reusable capability.

## Confirmed building blocks and limits

Core v1.0.4 can keep an input-bound signal immediate and copy it to another
signal through `data-on:input__debounce.300ms`. That covers a single input's
local preview; the [recipe](../extensions.md#debounced-values--use-core)
documents its initial values and types.

It does not solve arbitrary source changes from multiple controls, backend
patches or programmatic state. In this pin, debounced signal-patch handlers
apply filtering after timing, so unrelated patches can suppress a pending
source update. Event cleanup also leaves pending debounce callbacks alive.
An `el.isConnected` guard suppresses a detached write but does not cancel a
timer or handle in-place reconfiguration. Returning a function from a
`data-effect` expression is not a cleanup hook.

A component-local `effect` plus native timers is possible if the application
already owns teardown, but repeated implementations across search builders,
validation flows, chart controls and autosave state warrant evaluating a
shared lifecycle-safe source/output bridge. Debouncing a signal does not
itself provide request ordering or autosave correctness.

## Next decision

Compare the Core input recipe, an application-local lifecycle implementation
and a reusable attribute against these downstream patterns. Define explicit
source/output paths, safe scalar types, initial/delay semantics, one-way
reactivity, replacement of pending timers and cancellation on removal or
reconfiguration. Absence from the demo is irrelevant. This ADR does not
claim that an extension has been implemented or that the issue is resolved.

## Existing evidence

`TestDatastarDebounceBrowser` verifies Core input behavior, typed scalar
copies, rapid edits, timer cleanup limits, in-place morphs, signal-patch
filtering and nonce CSP. It does not validate a future debounce extension.
Source: pinned [timing wrappers](https://github.com/starfederation/datastar/blob/v1.0.4/library/src/utils/timing.ts),
[event handler](https://github.com/starfederation/datastar/blob/v1.0.4/library/src/plugins/attributes/on.ts),
[signal-patch handler](https://github.com/starfederation/datastar/blob/v1.0.4/library/src/plugins/attributes/onSignalPatch.ts)
and [reactive effects](https://github.com/starfederation/datastar/blob/v1.0.4/library/src/engine/signals.ts).
