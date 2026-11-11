# ADR 0006: Prefer native scrolling and CSS until signals have a consumer

Status: accepted; discovery outcome for [issue #11](https://github.com/dlukt/templ-datastar-starter/issues/11).

## Decision

Do not add `data-dsx-scroll`. The starter has no current consumer of scroll
offset, accumulated direction or threshold signals. A header that remains
visible and decorative reading progress are visual requirements: CSS sticky
positioning and a scroll timeline cover them without introducing client
state. They are documented in the [CSS recipe](../extensions.md#scroll-driven-appearance--prefer-css),
not installed as another default demo.

This does not claim CSS provides arbitrary behavioral scroll state. A header
that hides only after sustained downward movement and reappears after a
different upward distance needs an explicit direction/hysteresis contract.
That behavior is not required by the starter, and hiding navigation needs
additional focus/accessibility design rather than a speculative plugin.

## Alternatives

| Approach | Fits | Limits / ownership |
| --- | --- | --- |
| Native scrolling and `position: sticky` | Keep a heading/navigation visible | Sticky follows its nearest scrolling ancestor; no signal needed |
| CSS scroll timeline | Purely visual progress or position-based decoration | Feature-detect and respect reduced motion; not accumulated direction, velocity or behavioral hysteresis |
| Core `data-on-intersect` / existing `dsx-intersect` | Sentinel actions / viewport visibility state | Not general position/direction; the existing extension does not configure custom observer roots |
| Core passive scroll expression | A simple application-local event/action | The application still owns initial state, coalescing and any scheduled cleanup; window and container events are distinct |
| Application-local passive listener with rAF | A proven specialized behavioral requirement in an existing component | Own one pending frame, lifecycle disposal, sampling and write deduplication |
| New `dsx-scroll` module | Could package repeated behavioral signal ownership | No existing consumer justifies the source/axis/path/hysteresis/lifecycle API |

## Current behavior and future decision gate

The recipe binds a named block-axis timeline to each reader container.
Nested readers resolve their own nearest named ancestor, and window/outer
scrolling does not become their offset. The heading stays available on
initial SSR, with scripts disabled and when CSS timelines are unsupported.
Reduced motion disables only the optional decoration. CSS uses current
native position, including at the top or a restored scroll position; no
boolean, number or direction signal has an invented initial value.

No passive application listener or rAF work is necessary for this decision.
Removing/morphing the DOM lets the browser dispose/recompute its CSS
animations; no queued callback can write stale application signals.
Scrolling is not automatically persisted to history, URL or browser storage.

Reopen the extension proposal with a concrete **non-visual** consumer and
show why CSS, a sentinel or a small application-local handler is insufficient.
Before implementation, its contract must explicitly choose:

- Window versus a particular scrolling element, axis/coordinates and one
  owner for each predeclared output signal. A nested container's scroll
  must not leak into its parent's or the window's state.
- Usable SSR defaults, first sampling of restored positions, top/zero-range
  behavior and when the initial direction becomes meaningful.
- Direction deadband/accumulation and separate enter/exit thresholds for
  hysteresis, including reversal, tiny movements and a return to the top.
  No universal tolerance is selected without the consumer's UX needs.
- Passive listening, at most one pending frame, unchanged-value write
  suppression and explicit cancellation/disposal on removal or source/
  attribute reconfiguration. A connected-node check alone is not disposal.
- Real Chromium coverage of those signal semantics, nested roots, stale
  callbacks, morph cleanup and strict nonce CSP. No automatic persistence,
  new framework/bundler or additions to `app.js`.

## Evidence and checks

References: [sticky positioning](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/position),
[named scroll timelines](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/scroll-timeline),
[animation timeline/reset semantics](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/animation-timeline),
and Core v1.0.4's [event target, passive option and cleanup](https://github.com/starfederation/datastar/blob/v1.0.4/library/src/plugins/attributes/on.ts).

`TestDatastarScrollCSSBrowser` serves the exact documented HTML and CSS under
the real base layout and CSP. Chromium checks sticky geometry, progress
in both directions and at the top, independent nested/window scrolling,
native keyboard scrolling, reduced motion, a forced baseline stylesheet,
server morph/removal and scripts-disabled behavior. It also checks that
scrolling emits no Datastar signal patches or URL/history/storage changes.
If Chromium lacks named timelines, the test reports that limitation while
still verifying the static baseline; it does not claim enhanced coverage.

Run `make test` with Chromium installed (or `CHROME` set) and
`make test-e2e`. No production assets, dependencies or layout are changed.
