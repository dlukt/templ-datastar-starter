# ADR 0003: Reusable debounced scalar signal state

Status: accepted; implements [issue #8](https://github.com/dlukt/templ-datastar-starter/issues/8).

## Downstream use case and decision

A search/filter builder keeps a responsive draft while users type, select
presets, toggle controls or load a saved query through an SSE signal patch.
A normalized/computed draft may be consumed by expensive validation or a
chart preview only after a quiet period. One named source has several writers;
other components need a separate, typed settled signal. When a panel is
morphed, reconfigured or removed, its pending publication must be canceled.

Ship an independent opt-in `data-dsx-debounce` module for this repeated
application behavior. It observes scalar source state, not DOM input events.
It preserves Core's existing event debounce/throttle and introduces no event
runner, HTTP client, framework, bundler or additions to `app.js`. The demo's
requirements do not limit this general-purpose template capability.

## Alternatives checked

| Approach | Fits | Boundary |
| --- | --- | --- |
| Core `data-on:input__debounce` | A local input action or copy | Other controls, programmatic/computed changes and SSE patches do not emit that input event |
| Core debounced signal-patch handler with a filter | An event-based expression | In v1.0.4 timing precedes filtering, so unrelated patches can replace/suppress the pending source patch; cleanup leaves pending callbacks alive |
| Local effect plus native timers | A component already owning setup/disposal | Every application must repeat type checks, timer replacement, untracked output reads, source/output ownership and morph teardown |
| `data-dsx-debounce` | One explicit scalar source/output pair with lifecycle-safe trailing state | No request ordering, autosave protocol or arbitrary object snapshotting |

A tiny `data-effect` timer expression does not acquire a disposal hook by
returning a function in this pin. An `el.isConnected` guard alone neither
cancels a timer nor invalidates an in-place attribute change. Those lifecycle
and reactive-ownership requirements make the reusable bridge useful beyond
the simple [Core input recipe](../extensions.md#debounced-values--use-core).

## Contract

The [module documentation](../extensions.md#data-dsx-debounce--derived-scalar-state)
defines `source.path -> output.path`, default/custom delay, scalar types and
initial-value behavior. Both signals must be predeclared with the same type;
the output is ordinary writable state, while computed values may be sources.
Keep the output's SSR/current value until the first valid source value
settles; do not replace it synchronously on initialization. Equal values
need no timer/write. Source changes cancel the previous timer; delay zero
still defers publication to a later task.

The effect tracks source value/path presence. Output comparisons are untracked;
changed values publish once, with no source mutation or string interpolation.
Invalid runtime source types/non-finite numbers cancel pending work and leave
the output unchanged until a valid value returns. Outputs have one owner;
reject overlapping paths and direct/indirect cycles among active bindings.
Chains/fan-out are permitted when acyclic. Synchronous feedback from a
publication into its own source is suppressed; arbitrary application or
asynchronous feedback must still be designed as an acyclic dependency graph.

Remove/reconfigure an owner or modifier: dispose the effect, cancel its timer,
release ownership and make saved stale callbacks inert. Cleanup retains the
last settled output. A replacement owner starts a fresh delay from its actual
source. No URL/history/storage or automatic action is involved.

## Evidence and validation

`TestDatastarDebounceBrowser` retains the existing Core comparison, including
its timer and signal-patch filtering limits. The extension regression uses
real Chromium and the local bundle for responsive input, non-input and SSE
changes, typed/falsy values, computed sources, chains/cycle rejection,
coalescing, stale callbacks, real morph/reconfiguration/removal and nonce CSP.
Controlled timer delivery supplements real timer tests to expose canceled
callbacks deliberately. HTTP and production smoke verify the new asset.

Run `make test` with Chromium installed (or `CHROME` set), then
`make test-e2e`. Core pin, SDK and `app.js` remain unchanged.

Sources: pinned [timing wrappers](https://github.com/starfederation/datastar/blob/v1.0.4/library/src/utils/timing.ts),
[event handler](https://github.com/starfederation/datastar/blob/v1.0.4/library/src/plugins/attributes/on.ts),
[signal-patch handler](https://github.com/starfederation/datastar/blob/v1.0.4/library/src/plugins/attributes/onSignalPatch.ts)
and [reactive effects](https://github.com/starfederation/datastar/blob/v1.0.4/library/src/engine/signals.ts).
