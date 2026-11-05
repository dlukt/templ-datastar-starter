// Local baseline script. The page is usable with this file blocked.
// Colors come from tokens.css. This file must not hardcode them.
document.documentElement.dataset.baseline = "ready";

class ThemeSample extends HTMLElement {
  connectedCallback() {
    const mine = getComputedStyle(this).color;
    const root = getComputedStyle(document.documentElement).color;
    this.dataset.sharesTokens = mine === root ? "true" : "false";
  }
}

if (!customElements.get("theme-sample")) {
  customElements.define("theme-sample", ThemeSample);
}
