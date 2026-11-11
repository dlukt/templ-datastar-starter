# ADR 0005: Keyboard shortcuts — reassess reusable downstream behavior

Status: previous rejection withdrawn; implementation decision requires reassessment for [issue #10](https://github.com/dlukt/templ-datastar-starter/issues/10).

## Scope correction

The template supports applications beyond its example pages. A local Escape
recipe and the absence of application-wide bindings in the demo do not settle
whether downstream command palettes, editors, dashboards and navigation
workflows benefit from shared shortcut handling. The earlier rejection based
on demo requirements is withdrawn.

## Confirmed building blocks and limits

Core v1.0.4 provides element, window and document keydown expressions and
listener cleanup. Native controls and the existing UI kit should retain
their standard keyboard behavior. The [local recipe](../extensions.md#scoped-keyboard-shortcuts--use-native-controls-and-core)
shows opt-in Escape dismissal with editing/composition guards, modifier
matching, nested/child priority and native popup precedence.

Core event targets do not themselves provide reusable configurable chord
matching, common editor/IME exclusions, scope arbitration or remapping.
Repeating those policies across downstream applications is a legitimate
reason to evaluate a focused extension, without requiring the demo to use it.
A global shortcut framework is not implied by an optional local attribute.

## Next decision

Compare native controls, explicit Core expressions, application-local
listeners and a reusable scoped helper against those downstream workflows.
Define combination/modifier syntax, focus scope and conflict priority before
implementation. Preserve editor/IME guards, native dialog/popover priority,
conditional default prevention, opt-out/remapping and teardown on morphs.
No chord can be promised universally free of browser/OS/AT conflicts; do not
install reserved commands by default. This ADR does not claim an extension
has been implemented or that the issue is resolved.

## Existing evidence

`TestDatastarShortcutBrowser` checks the local recipe's focus, native controls,
modifier/IME/editing guards, conflicts, Core window/document cleanup, real
morphs, no-JS and nonce CSP. It does not prove a reusable shortcut API.
References: pinned [Core event handling](https://github.com/starfederation/datastar/blob/v1.0.4/library/src/plugins/attributes/on.ts)
and [WAI keyboard-interface guidance](https://www.w3.org/WAI/ARIA/apg/practices/keyboard-interface/).
