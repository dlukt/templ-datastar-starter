# ADR 0005 — Focus-scoped keyboard shortcuts

**Status** Accepted for [issue #10](https://github.com/dlukt/templ-datastar-starter/issues/10).

## Options

| Approach | Use and trade-off |
| --- | --- |
| Native and UI-kit controls | Keep their established keys and focus behavior. A disclosure, dialog or menu already supplies its own keyboard interaction. |
| Datastar Core keydown expressions | Element, document and window listeners already invoke actions and clean up on morphs. An isolated interaction can keep its guards inline, as in the [Escape recipe](../extensions.md#scoped-keyboard-shortcuts--use-native-controls-and-core). |
| Application-local keyboard handling | A fit for an editor or command palette with its own keymap, focus model and conflict rules. |
| Optional `data-dsx-shortcut` | Reuses key matching, editability and composition guards, nested scope priority and listener cleanup. Applications supply the action and user preference. |

## Decision

Use the [optional attribute](../extensions.md#data-dsx-shortcut--focus-scoped-keyboard-expressions)
for repeated shortcuts in focused downstream workspaces. A dashboard timeline
can move one or four weeks with arrow combinations. An inspection pane can
use Escape to dismiss its preview while focus stays in that pane. An app that
hosts both can nest their scopes and remap or disable each independently.
With Core alone, every binding repeats the guards and needs to coordinate
which region owns the key.

A scope listens for bubbling keydown events from its focused element or a
focused descendant. A child handler that cancels the event gets priority,
followed by the nearest marked scope. Native dialogs and popovers retain
priority even with focus on an invoker outside the popup. The expression
chooses whether to cancel default behavior after the match passes the guards.
Datastar owns listener teardown when attributes or elements change.

The module starts with no bindings and restricts the combinations to Escape
and arrows with or without Shift. Applications document their chosen keys,
keep the regular controls accessible and let users disable or remap bindings.
Browser, OS and assistive technology commands vary, so scope and a key
allowlist work together with the user's preference.

## Evidence

`TestDatastarShortcutBrowser` exercises the Core recipe and the documented
extension in Chromium under the real layout's nonce CSP. The tests cover
focus, modifier and composition guards, editor and popup priority, nested
scope conflicts, conditional default prevention and listener cleanup after
Datastar server morphs. The Core recipe also covers native activation with
JavaScript disabled.

See the [pinned Core event handler](https://github.com/starfederation/datastar/blob/v1.0.4/library/src/plugins/attributes/on.ts)
and [WAI keyboard-interface guidance](https://www.w3.org/WAI/ARIA/apg/practices/keyboard-interface/).
