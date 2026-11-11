# ADR 0006: Reusable scroll state for applications built from the template

Status: accepted; implements [issue #11](https://github.com/dlukt/templ-datastar-starter/issues/11).

## Decision and scope correction

Ship an independent, opt-in `data-dsx-scroll` bridge for downstream application
behavior. The previous rejection based on the demo having no consumer is
withdrawn. The product is a general-purpose template; its example pages do
not define which reusable capabilities are useful.

Log/chat readers need observable distance from the end to suspend auto-follow
while someone reads older entries. Dashboards and contextual controls can
need sustained direction plus a threshold state to coordinate behavior.
These are application signals rather than CSS appearance. Reimplementing
passive listening, frame coalescing, jitter suppression, output ownership
and morph-safe cancellation in each application is meaningful repeated work.
The module supplies that bridge without owning rendering, requests, history,
storage or the application's auto-follow/interaction policy.

## Alternatives and boundaries

| Approach | Good use | Boundary |
| --- | --- | --- |
| Native scrolling and sticky positioning | Persistent visible headings/controls | No behavioral signals |
| CSS scroll timelines | Decorative position-based progress/appearance | No observable direction or hysteretic application state |
| Core intersection / existing `dsx-intersect` | Sentinel actions and viewport visibility | Not position/range/direction; existing bridge has no configurable custom root |
| Core passive scroll expression | A small local action | Does not package coalescing, initialization, ownership, deadbands and pending-work teardown |
| Local listener with rAF | A specialized component with its own lifecycle | Duplicates the bridge's common coordination in each application |
| Optional `dsx-scroll` | Reusable behavioral state from window or nested containers | Vertical only; consumers own UI, content-update timing and actions |

Retain the [CSS recipe](../extensions.md#scroll-driven-appearance--prefer-css)
for purely visual requirements. It is an alternative for that use case,
not grounds for rejecting the broader signal capability.

## Public contract

The [module documentation](../extensions.md#data-dsx-scroll--observable-windowcontainer-state)
defines selected `y`, `max`, `direction` and `past` output paths; window versus
container source; scalar types; synchronous initial sampling; passive/frame
semantics; direction extrema/deadband; enter/exit hysteresis; explicit refresh
after content-only changes; and cleanup. Outputs have one owner, and unrelated
nested scroll events cannot become another source's position.

Initial direction is idle at the actual first sample, not calculated from an
SSR placeholder. A return to the top resets direction/threshold. Stationary
direction persists; there is no inactivity timer. Thresholds have distinct
enter/exit values. These defaults are documented and configurable rather
than dependent on any example application's business rules.

Remove listeners, observers and pending frames on owner/attribute changes,
release output ownership, and make stale callbacks inert. Keep the last
snapshot on removal; a new owner initializes from its source. No automatic
URL/history/storage sync, HTTP action, framework, bundler or `app.js` change.

## Validation

Real Chromium exercises initial/restored positions, direction deadband and
threshold boundaries, independent window/nested sources, content refresh,
passive options, write deduplication, frame coalescing, canceled/stale callbacks,
source/attribute reconfiguration, ownership validation, cleanup and nonce CSP.
The CSS regression separately retains sticky/timeline, reduced-motion and
no-JS coverage. Production smoke checks serve and reference the optional
module. Run `make test` with Chromium and `make test-e2e`.

References: pinned [Core plugin/event API](https://github.com/starfederation/datastar/blob/v1.0.4/library/src/plugins/attributes/on.ts),
[scroll events](https://developer.mozilla.org/en-US/docs/Web/API/Element/scroll_event),
[requestAnimationFrame](https://developer.mozilla.org/en-US/docs/Web/API/Window/requestAnimationFrame)
and [CSS timelines](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/scroll-timeline).
