# ADR 0001: shadcn-templ gate and shared tokens

Status: accepted for the design-system foundation. Component gallery is M1-T4. Datastar request adapter is M2-T1.

## Decision

Adopt shadcn-templ v2.0.0 (MIT) as the UI kit. Do not fall back to a second component library.

Shared choices, for the HTMX starter to copy:

- Style: named preset `nova` (`base-nova`)
- Base color: `neutral`
- Icons: `lucide`, inline SVG, no icon-font CDN
- Font: `ui-sans-serif, system-ui, sans-serif`. No remote font.
- Token file: `assets/css/tokens.css`

The plan called this a beta gate. v2.0.0-beta.16 was published on 2026-10-29. v2.0.0, the stable tag that closed that beta, was published on 2026-10-30. The spike ran against v2.0.0, not a floating `@latest` and not a superseded beta.

## Pins

| Piece | Pin | License |
| --- | --- | --- |
| shadcn-templ CLI | v2.0.0, `go tool shadcn-templ` | MIT |
| templ | v0.3.1100 | existing pin |
| Datastar core bundle | v1.0.4, sha256 `727844adfc825ee651fb93c544a2a739986f9a21820a94524b35f0cac470cf91` | MIT |
| Tailwind standalone CLI | v4.3.4 | MIT |
| Tailwind linux-arm64 | sha256 `f6d7baae1d350ed3a2defe98d0b5cc58e37400c0173b2e38d42f690ccc4bbfe1` | MIT |

Datastar is not served by this binary. M2-T1 owns the production bundle. The checksum is the bundle fetched from `raw.githubusercontent.com/starfederation/datastar/v1.0.4/bundles/datastar.js` during the spike. That file ends with `sourceMappingURL=datastar.js.map`; requesting the map 404s. Strip that line when the bundle is vendored.

`make css` compiles `assets/css/tailwind.css` with the pinned CLI. It is not part of `make test`. The production binary does not run Node or Tailwind. Verified locally: v4.3.4 compiled the entry in 88ms and emitted the shared custom properties. amd64 checksum was not measured on this host.

## What the spike actually ran

A throwaway module, not this repository, ran `shadcn-templ init --preset nova --base-color neutral` and `shadcn-templ add dialog dropdown-menu tooltip button`. Generated templ was rendered with a per-document nonce. CSP was `script-src 'self' 'nonce-...'` and `style-src 'self'`, with no `unsafe-eval` and no `unsafe-inline`. Chromium was Playwright's `chromium-1234` headless build. This was a local run, not CI. M4-T2 owns the browser suite.

Verified:

- With `data-nonce` matching the CSP nonce, Datastar removed the attribute and `$count++` ran. The policy did not contain `unsafe-eval`.
- Without the attribute, Datastar used `Function()` and Chromium blocked it (`EvalError`, `unsafe-eval` is not allowed). The count stayed `0`.
- An empty `data-nonce` made Datastar throw `NonceRequired` and did not fall back to `Function()`. The count stayed `0`.
- Three `text/html` morphs of `#board` updated the generation marker. The fragment had no `<html>` and no `data-nonce`.
- After those morphs, the dialog opened, focus moved to `#dialog-inside`, Escape closed it, and focus returned to `#dialog-open`.
- Before morphs, the menu opened, ArrowDown focused the `menuitem` `#menu-one`, and Escape closed it. After morphs, ArrowDown still focused `#menu-one` and Escape cleared `aria-expanded`.
- shadcn-templ's generated scripts do not call `eval` or `Function`. `components.Scripts()` emits `nonce` from `templ.GetNonce`.

A local Chromium load of this repository's binary, after the spike, confirmed the cookie changes computed background colors for both `html` and `<theme-sample>`, and that the two share the foreground token. No console error on that page. That check is not CI.

Not verified, and not claimed:

- Tooltip popup geometry. Focus set `data-open` on `#spike-tip`, but that node was not `hidden` to start with; the `hidden` attribute is on the portal ancestor. Without compiled Tailwind, a box-size check is not evidence.
- Menu box visibility after morph. Keyboard focus worked. `getBoundingClientRect` was empty because this harness did not load compiled utilities.
- Byte identity with `dlukt/templ-htmx-starter`. That repo has no `tokens.css` yet. This file is the contract to copy. Do not edit it unilaterally.
- Playwright in CI. There is no workflow for that in this milestone.

## CSP

Do not add `unsafe-eval`. Default Datastar mode cannot run under the current policy, and nonce mode can.

Do not add `unsafe-inline` to silence the dialog overlay. The generated overlay had `style="user-select: none"`. Under `style-src 'self'` Chromium blocks that attribute and logs a violation. M1-T4 deleted that attribute. `assets/css/app.css` sets `user-select: none` on `[data-slot="dialog-overlay"]` instead. The behavior bundle is an external file under `script-src 'self'`. This page still does not load Datastar, so it does not add a nonce. `components.Scripts()` omits the nonce attribute when the document has none; an empty nonce would block the bundle.

A morph GET included `?datastar={"count":1}`. Signals are untrusted query data. M2-T1 must not interpolate them into attribute expressions.

## Fallback

Not taken. The beta-compatibility gate passed for installation, generation, nonce CSP, and repeated morphs of dialog and menu keyboard behavior. The gallery itself is M1-T4. Init command for that work, so it does not rewrite the served stylesheet or `tokens.css`:

```sh
go tool shadcn-templ init --preset nova --base-color neutral --css assets/css/tailwind.css
```
