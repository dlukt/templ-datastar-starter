package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/dlukt/templ-datastar-starter/internal/views/layouts"
)

// Exercise the documented scoped expression and Core's own wider event
// targets, including listener replacement/disposal under actual server morphs.
func TestDatastarShortcutBrowser(t *testing.T) {
	chrome := findChrome(t)
	if chrome == "" {
		t.Skip("Chromium is unavailable; set CHROME to run the shortcut regression")
	}
	doc, err := os.ReadFile(filepath.Join(moduleRoot(t), "docs/extensions.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, section, ok := strings.Cut(string(doc), "## Scoped keyboard shortcuts — use native controls and Core")
	if !ok {
		t.Fatal("missing documented shortcut recipe")
	}
	_, fenced, ok := strings.Cut(section, "```html\n")
	if !ok {
		t.Fatal("missing shortcut HTML example")
	}
	recipe, _, ok := strings.Cut(fenced, "\n```")
	if !ok {
		t.Fatal("unterminated shortcut HTML example")
	}
	// These test-only global probes use an artificial key and never prevent
	// default. Changing their expressions makes duplicate/leaked listeners
	// observable even when a real action would otherwise be idempotent.
	probes := func(version int) string {
		return fmt.Sprintf(`<section id="shortcut-probes" data-version="%d">
			<i id="shortcut-window" data-on:keydown__window="if (evt.key === 'ShortcutProbe') window.__windowHits += %d"></i>
			<i id="shortcut-document" data-on:keydown__document="if (evt.key === 'ShortcutProbe') window.__documentHits += %d"></i>
		</section>`, version, version, version)
	}
	inner := mustHandler(t, "http://127.0.0.1:8080")
	fixture := withSecurityHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.URL.Path == "/shortcut-morph" {
			version := 2
			if r.URL.Query().Get("version") == "3" {
				version = 3
			}
			updated := strings.Replace(recipe, "const target =", fmt.Sprintf("/* morph %d */ const target =", version), 1)
			_, _ = w.Write([]byte(updated + probes(version)))
			return
		}
		children := templ.Raw(recipe + probes(1) + `<button id="shortcut-outside" type="button">Outside preview</button>
			<button id="shortcut-morph" data-on:click="@get('/shortcut-morph?version=2')">Morph fixture</button>`)
		if err := layouts.Base("Shortcut recipe", "Scoped keyboard interaction", "http://example.com/", "").Render(
			templ.WithChildren(r.Context(), children), w); err != nil {
			t.Errorf("render shortcut fixture: %v", err)
		}
	}))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/shortcut-") {
			fixture.ServeHTTP(w, r)
			return
		}
		inner.ServeHTTP(w, r)
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, chrome,
		"--headless=new", "--disable-gpu", "--no-sandbox",
		"--remote-debugging-port=0", "--remote-allow-origins=*",
		"--user-data-dir="+t.TempDir(), "about:blank",
	)
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var browser *cdpConn
	defer func() {
		if browser != nil {
			closeCtx, closeCancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer closeCancel()
			_ = browser.call(closeCtx, "Browser.close", map[string]any{}, nil)
			browser.Close()
		}
		done := make(chan struct{})
		go func() { _ = cmd.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			_ = cmd.Process.Kill()
			<-done
		}
	}()
	wsURL, err := waitDevtools(ctx, stderr)
	if err != nil {
		t.Fatal(err)
	}
	browser, err = dialCDP(ctx, wsURL)
	if err != nil {
		t.Fatal(err)
	}
	var target struct {
		TargetID string `json:"targetId"`
	}
	if err := browser.call(ctx, "Target.createTarget", map[string]any{"url": "about:blank"}, &target); err != nil {
		t.Fatal(err)
	}
	var attached struct {
		SessionID string `json:"sessionId"`
	}
	if err := browser.call(ctx, "Target.attachToTarget",
		map[string]any{"targetId": target.TargetID, "flatten": true}, &attached); err != nil {
		t.Fatal(err)
	}
	session := attached.SessionID
	call := func(method string, params map[string]any) {
		t.Helper()
		if err := browser.callSession(ctx, session, method, params, nil); err != nil {
			t.Fatal(err)
		}
	}
	run := func(expression string) {
		t.Helper()
		var result struct {
			Exception json.RawMessage `json:"exceptionDetails"`
		}
		if err := browser.callSession(ctx, session, "Runtime.evaluate", map[string]any{
			"expression": expression, "awaitPromise": true,
		}, &result); err != nil {
			t.Fatal(err)
		}
		if len(result.Exception) != 0 {
			t.Fatalf("shortcut JS failed: %s", result.Exception)
		}
	}
	assert := func(expression string) {
		t.Helper()
		message, _ := json.Marshal(expression)
		run(`if (!(` + expression + `)) throw new Error(` + string(message) + `)`)
	}
	wait := func(expression string) {
		t.Helper()
		if err := browser.waitExpr(ctx, session, expression); err != nil {
			var state string
			_ = browser.evalInto(ctx, session, `JSON.stringify({url: location.href,
				open: document.getElementById('preview-disclosure')?.open,
				focus: document.activeElement?.id, windowHits: window.__windowHits,
				documentHits: window.__documentHits, csp: window.__shortcutCSP})`, &state)
			t.Fatalf("%v; shortcut state: %s", err, state)
		}
	}
	press := func(id, key, code string, vk int, text string) {
		t.Helper()
		if err := pressFocus(ctx, browser, session, id); err != nil {
			t.Fatal(err)
		}
		if err := pressKey(ctx, browser, session, key, code, vk, text); err != nil {
			t.Fatal(err)
		}
	}
	call("Page.enable", map[string]any{})
	call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": `
		window.__shortcutCSP = []; window.__windowHits = 0; window.__documentHits = 0;
		document.addEventListener('securitypolicyviolation', e =>
			window.__shortcutCSP.push(e.violatedDirective + ' ' + e.blockedURI));`})
	call("Page.navigate", map[string]any{"url": srv.URL + "/shortcut-recipe"})
	wait(`document.getElementById('csp-probe')?.textContent === '1' && document.querySelector('#preview-shortcut > label')?.hidden === false`)
	call("Page.bringToFront", map[string]any{})
	assert(`!document.getElementById('preview-escape-enabled').checked`)
	press("preview-summary", "Enter", "Enter", 13, "\r")
	wait(`document.getElementById('preview-disclosure').open`)
	press("preview-action", "Escape", "Escape", 27, "")
	assert(`document.getElementById('preview-disclosure').open && document.activeElement.id === 'preview-action'`)
	press("preview-escape-enabled", " ", "Space", 32, " ")
	assert(`document.getElementById('preview-escape-enabled').checked`)
	press("preview-action", "Escape", "Escape", 27, "")
	assert(`!document.getElementById('preview-disclosure').open && document.activeElement.id === 'preview-summary'`)

	// Constructed events expose default cancellation and IME/modifier flags
	// directly, while trusted keyboard input above verifies normal user UX.
	run(`window.__sendKey = (id, options = {}) => {
		const node = document.getElementById(id);
		node.focus();
		const event = new KeyboardEvent('keydown', {key: 'Escape', bubbles: true, cancelable: true, composed: true, ...options});
		node.dispatchEvent(event);
		return event.defaultPrevented;
	};`)
	assert(`!window.__sendKey('preview-summary') && !document.getElementById('preview-disclosure').open`)
	press("preview-summary", " ", "Space", 32, " ")
	wait(`document.getElementById('preview-disclosure').open`)
	assert(`!window.__sendKey('shortcut-outside') && document.getElementById('preview-disclosure').open && document.activeElement.id === 'shortcut-outside'`)
	run(`for (const options of [
		{ctrlKey: true}, {metaKey: true}, {altKey: true}, {shiftKey: true}, {modifierAltGraph: true},
		{key: 'k', ctrlKey: true}, {key: 'l', metaKey: true}, {key: 'Tab'},
		{isComposing: true}, {keyCode: 229}, {repeat: true}
	]) {
		if (window.__sendKey('preview-action', options) || !document.getElementById('preview-disclosure').open)
			throw new Error('unmatched/composing/repeated key was consumed: ' + JSON.stringify(options));
	}`)

	// Each editor is focused, so editability is tested independently of the
	// outside-focus guard. Closed-shadow editors explicitly mark their host.
	run(`document.getElementById('preview-disclosure').insertAdjacentHTML('beforeend', ` + "`" + `
		<input id="shortcut-input" aria-label="Draft">
		<textarea id="shortcut-textarea" aria-label="Notes"></textarea>
		<select id="shortcut-select" aria-label="Choice"><option>One</option></select>
		<div contenteditable="true"><span id="shortcut-editable" tabindex="0">Editable</span></div>
		<div id="shortcut-textbox" role="textbox" tabindex="0">Custom textbox</div>
		<div id="shortcut-combobox" role="combobox" tabindex="0" aria-expanded="false">Custom combobox</div>
		<div id="shortcut-searchbox" role="searchbox" tabindex="0">Custom searchbox</div>
		<div data-shortcuts-ignore><button id="shortcut-ignored">Custom editor</button></div>
		<dialog id="shortcut-native-dialog"><button id="shortcut-dialog">Native dialog content</button></dialog>
		<div id="shortcut-popover" popover="auto"><button id="shortcut-popup">Native popup content</button></div>
		<details open><summary>Nested disclosure</summary><button id="shortcut-details">Nested action</button></details>
		<section data-local-keys><button id="shortcut-nested">Nested owner</button></section>
		<button id="shortcut-child">Child owns Escape</button>
		<div id="shortcut-shadow"></div><div id="shortcut-closed" data-shortcuts-ignore></div>
	` + "`" + `);
		for (const id of ['shortcut-input', 'shortcut-textarea', 'shortcut-select', 'shortcut-editable',
			'shortcut-textbox', 'shortcut-combobox', 'shortcut-searchbox', 'shortcut-ignored',
			'shortcut-details', 'shortcut-nested']) {
			if (window.__sendKey(id) || document.activeElement.id !== id || !document.getElementById('preview-disclosure').open)
				throw new Error('editing/native/nested scope lost its key or focus: ' + id);
		}
		for (const [id, mode] of [['shortcut-shadow', 'open'], ['shortcut-closed', 'closed']]) {
			const shadow = document.getElementById(id).attachShadow({mode});
			const editor = document.createElement('input');
			shadow.append(editor); editor.focus();
			const event = new KeyboardEvent('keydown', {key:'Escape', bubbles:true, composed:true, cancelable:true});
			editor.dispatchEvent(event);
			if (event.defaultPrevented || !document.getElementById('preview-disclosure').open)
				throw new Error('shadow editor key was consumed: ' + mode);
		}
		window.__childHits = 0;
		document.getElementById('shortcut-child').addEventListener('keydown', event => {
			if (event.key === 'Escape') { event.preventDefault(); window.__childHits++; }
		});`)
	run(`document.getElementById('shortcut-native-dialog').show()`)
	assert(`!window.__sendKey('preview-action') && !window.__sendKey('shortcut-dialog') && document.getElementById('preview-disclosure').open`)
	run(`document.getElementById('shortcut-native-dialog').close();
		document.getElementById('preview-action').focus();
		document.getElementById('shortcut-popover').showPopover()`)
	assert(`!window.__sendKey('shortcut-popup') && document.getElementById('preview-disclosure').open`)
	press("preview-action", "Escape", "Escape", 27, "")
	wait(`!document.getElementById('shortcut-popover').matches(':popover-open')`)
	assert(`document.getElementById('preview-disclosure').open && document.activeElement.id === 'preview-action'`)
	press("shortcut-child", "Escape", "Escape", 27, "")
	assert(`window.__childHits === 1 && document.getElementById('preview-disclosure').open && document.activeElement.id === 'shortcut-child'`)
	assert(`window.__sendKey('preview-action') && !document.getElementById('preview-disclosure').open && document.activeElement.id === 'preview-summary'`)

	// Real HTML responses reconfigure local and global handlers on the same
	// owners. Each wider target must receive exactly its current expression.
	run(`window.__probeKey = () => document.body.dispatchEvent(new KeyboardEvent('keydown', {key:'ShortcutProbe', bubbles:true, cancelable:true}));
		window.__probeKey(); window.__sameOwner = document.getElementById('preview-disclosure')`)
	assert(`window.__windowHits === 1 && window.__documentHits === 1`)
	for _, version := range []int{2, 3} {
		run(fmt.Sprintf(`document.getElementById('shortcut-morph').setAttribute('data-on:click', "@get('/shortcut-morph?version=%d')")`, version))
		// The next CDP call runs after MutationObserver reattaches the click.
		run(`document.getElementById('shortcut-morph').click()`)
		wait(fmt.Sprintf(`document.getElementById('shortcut-probes')?.dataset.version === '%d'`, version))
		run(`window.__probeKey()`)
		want := version * (version + 1) / 2
		assert(fmt.Sprintf(`window.__windowHits === %d && window.__documentHits === %d && document.getElementById('preview-disclosure') === window.__sameOwner`, want, want))
	}
	run(`document.getElementById('preview-escape-enabled').checked = true;
		document.getElementById('preview-disclosure').open = true`)
	press("preview-action", "Escape", "Escape", 27, "")
	assert(`!document.getElementById('preview-disclosure').open && document.activeElement.id === 'preview-summary'`)
	run(`window.__savedProbes = document.getElementById('shortcut-probes'); window.__savedProbes.remove()`)
	run(`window.__probeKey()`)
	assert(`window.__windowHits === 6 && window.__documentHits === 6`)
	run(`document.body.append(window.__savedProbes)`)
	run(`window.__probeKey()`)
	assert(`window.__windowHits === 9 && window.__documentHits === 9`)
	run(`document.getElementById('shortcut-window').removeAttribute('data-on:keydown__window');
		document.getElementById('shortcut-document').removeAttribute('data-on:keydown__document');
		document.getElementById('preview-disclosure').removeAttribute('data-on:keydown');
		document.getElementById('preview-disclosure').open = true`)
	run(`window.__probeKey()`)
	assert(`window.__windowHits === 9 && window.__documentHits === 9 && !window.__sendKey('preview-action') && document.getElementById('preview-disclosure').open`)
	assert(`!document.documentElement.hasAttribute('data-nonce') && window.__shortcutCSP.length === 0`)

	// Native summary activation works with scripts disabled, and the optional
	// key preference is hidden rather than exposing a non-working setting.
	call("Emulation.setScriptExecutionDisabled", map[string]any{"value": true})
	call("Page.navigate", map[string]any{"url": srv.URL + "/shortcut-nojs"})
	wait(`location.pathname === '/shortcut-nojs' && document.getElementById('preview-summary') !== null`)
	assert(`document.querySelector('#preview-shortcut > label').hidden && document.getElementById('csp-probe').textContent !== '1'`)
	press("preview-summary", "Enter", "Enter", 13, "\r")
	wait(`document.getElementById('preview-disclosure').open`)
	press("preview-summary", " ", "Space", 32, " ")
	wait(`!document.getElementById('preview-disclosure').open`)
}
