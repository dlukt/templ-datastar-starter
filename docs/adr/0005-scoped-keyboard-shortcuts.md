# ADR 0005: Keep keyboard behavior native and scoped with Core

Status: accepted; discovery outcome for [issue #10](https://github.com/dlukt/templ-datastar-starter/issues/10).

## Decision

Do not add `data-dsx-shortcut`. Core v1.0.4 already binds keydown expressions
to an element, window or document. The starter has no requirement for a
combination parser, global shortcut registry or priority dispatcher beyond
those handlers. Existing dialog/menu components already own their keyboard
and focus behavior; duplicating those bindings would create conflicts.

The candidate convenience is closing a local preview disclosure with Escape.
Native `<details>/<summary>` already works with keyboard and no JavaScript.
If an application wants the extra key, the [Core recipe](../extensions.md#scoped-keyboard-shortcuts--use-native-controls-and-core)
keeps it user-enabled and confined to focus within that disclosure.
No default application shortcut is installed.

## Alternatives

| Approach | Fits | Boundary |
| --- | --- | --- |
| Native controls and the existing UI kit | Standard activation, navigation and dismissal | First choice; keep working controls when optional shortcuts are disabled |
| Scoped `data-on:keydown` | One local expression/action with an explicit key predicate | Application defines focus, editing, composition and conflict guards |
| Core `__window` or `__document` keydown | A proven application-wide requirement | Not required by this starter; global scope amplifies browser/OS/AT conflicts |
| Application-local `addEventListener` | An existing component's specialized keyboard behavior | Own teardown/reconfiguration and avoid duplicate listeners after morphs |
| New `dsx-shortcut` extension | Could unify several real consumers' combinations, remapping and priority | No distinct consumers justify another syntax/registry/lifecycle contract |

The example's complete matching rule is unmodified `evt.key === 'Escape'`,
with Ctrl, Meta, Alt, Shift and AltGraph false, no repeat/composition, an open owner,
focus/event origin in that owner's scope and an enabled user preference.
Child `defaultPrevented` takes priority; editors/native popups and the nearest
nested scope retain ownership. Only a permitted match prevents default.
Do not use Core's unconditional `__prevent` modifier as a key filter.
Any open native dialog/popover takes priority, including when its invoker
keeps focus outside the popup.

Ignore all input/textarea/select controls, contenteditable, text-like ARIA
widgets and marked custom editor hosts. Check the composed event origin so
open-shadow editors cannot masquerade as a non-editable host. Closed shadow
internals cannot be inspected; their hosts must opt out explicitly.

No generic chord can be promised safe across operating systems, browsers,
keyboard layouts and assistive technologies. Ship no reserved browser or
screen-reader commands, keep shortcuts optional and reveal their scope.
The regression verifies the recipe's event behavior, not compatibility with
every screen reader or operating system.

Core returns a listener disposer for all three targets. Synchronous handlers
need no extra cleanup, timers, global coordinator or changes to `app.js`.
Revisit an extension only when multiple real workflows cannot remain simple
Core expressions and need a documented, configurable combination syntax,
scope and conflict policy. Preserve the boundaries above and prove cleanup
through real morphs before enabling it.

## Evidence and validation

Source review: pinned Core's [event handler and cleanup](https://github.com/starfederation/datastar/blob/v1.0.4/library/src/plugins/attributes/on.ts),
the [WAI keyboard-interface guidance](https://www.w3.org/WAI/ARIA/apg/practices/keyboard-interface/),
[native disclosure behavior](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/details)
and [composition-state semantics](https://developer.mozilla.org/en-US/docs/Web/API/KeyboardEvent/isComposing).

`TestDatastarShortcutBrowser` runs the exact recipe under the real base layout
and strict nonce CSP. Chromium exercises native activation, opt-in, scoped
dismissal/focus return, editors and shadow origins, exact modifier matching,
composition/repeat, child/nested conflicts, morph reconfiguration and
removal. Separate test-only Core window/document probes verify one handler
per owner after repeated morphs and no handlers after cleanup.
Trusted CDP keyboard input covers user interaction; constructed cancelable
keyboard events cover composition and modifier/default-prevention details.
Scripts-disabled coverage retains native disclosure activation.

Run `make test` with Chromium installed (or `CHROME` set) and
`make test-e2e`. A skipped Chromium test is not browser evidence. No new
production JS, asset pin, framework or dependency is needed.
