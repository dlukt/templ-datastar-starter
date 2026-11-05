package http

import (
	"context"
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestGalleryBrowser(t *testing.T) {
	chrome := findChrome(t)
	if chrome == "" {
		t.Skip("no Chromium found; set CHROME to cover gallery keyboard behavior")
	}
	srv := httptest.NewServer(mustHandler(t, "http://127.0.0.1:8080"))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	for _, width := range []int{1280, 390} {
		t.Run(fmt.Sprintf("width-%d", width), func(t *testing.T) {
			if err := exerciseGallery(ctx, chrome, srv.URL, width); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func exerciseGallery(ctx context.Context, chrome, pageURL string, width int) error {
	profile, err := os.MkdirTemp("", "gallery-chrome-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(profile)

	cmd := exec.CommandContext(ctx, chrome,
		"--headless=new",
		"--disable-gpu",
		"--no-sandbox",
		"--remote-debugging-port=0",
		"--remote-allow-origins=*",
		"--user-data-dir="+profile,
		"about:blank",
	)
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	defer func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	}()

	wsURL, err := waitDevtools(ctx, stderr)
	if err != nil {
		return err
	}
	browser, err := dialCDP(ctx, wsURL)
	if err != nil {
		return err
	}
	defer browser.Close()

	var created struct {
		TargetID string `json:"targetId"`
	}
	if err := browser.call(ctx, "Target.createTarget", map[string]any{"url": "about:blank"}, &created); err != nil {
		return err
	}
	var attached struct {
		SessionID string `json:"sessionId"`
	}
	if err := browser.call(ctx, "Target.attachToTarget", map[string]any{
		"targetId": created.TargetID,
		"flatten":  true,
	}, &attached); err != nil {
		return err
	}
	session := attached.SessionID
	if err := browser.callSession(ctx, session, "Page.enable", map[string]any{}, nil); err != nil {
		return err
	}
	if err := browser.call(ctx, "Target.activateTarget", map[string]any{"targetId": created.TargetID}, nil); err != nil {
		return err
	}
	if err := browser.callSession(ctx, session, "Emulation.setFocusEmulationEnabled", map[string]any{"enabled": true}, nil); err != nil {
		return err
	}
	if err := browser.callSession(ctx, session, "Emulation.setDeviceMetricsOverride", map[string]any{
		"width":             width,
		"height":            800,
		"deviceScaleFactor": 1,
		"mobile":            width < 600,
	}, nil); err != nil {
		return err
	}
	if err := browser.callSession(ctx, session, "Page.navigate", map[string]any{"url": pageURL}, nil); err != nil {
		return err
	}
	if err := browser.waitExpr(ctx, session, "document.readyState === 'complete' && !!(window.templ && window.templ.dialog && window.templ.menu)"); err != nil {
		return err
	}
	if err := browser.eval(ctx, session, `(() => {
		window.__csp = [];
		document.addEventListener('securitypolicyviolation', (e) => {
			window.__csp.push(e.violatedDirective + ' ' + e.blockedURI);
		});
	})()`); err != nil {
		return err
	}

	var duration string
	if err := browser.evalInto(ctx, session, `getComputedStyle(document.querySelector('[data-slot="dialog-overlay"]')).animationDuration`, &duration); err != nil {
		return err
	}
	if duration != "0.15s" {
		return fmt.Errorf("overlay animation-duration = %q, want 0.15s from --motion-fast", duration)
	}
	if err := assertReadableType(ctx, browser, session); err != nil {
		return err
	}
	if err := browser.callSession(ctx, session, "Page.navigate", map[string]any{"url": pageURL + "/activities"}, nil); err != nil {
		return err
	}
	if err := browser.waitExpr(ctx, session, "!!document.querySelector('#activity-results h2 a')"); err != nil {
		return err
	}
	if err := assertDistinctLink(ctx, browser, session, "#activity-results h2 a"); err != nil {
		return err
	}
	if err := browser.callSession(ctx, session, "Page.navigate", map[string]any{"url": pageURL}, nil); err != nil {
		return err
	}
	if err := browser.waitExpr(ctx, session, "document.readyState === 'complete' && !!document.getElementById('gallery-dialog-open')"); err != nil {
		return err
	}
	if err := browser.eval(ctx, session, `(() => {
		window.__csp = [];
		document.addEventListener('securitypolicyviolation', (e) => {
			window.__csp.push(e.violatedDirective + ' ' + e.blockedURI);
		});
	})()`); err != nil {
		return err
	}
	if err := assertSharesPopover(ctx, browser, session); err != nil {
		return err
	}

	if err := pressFocus(ctx, browser, session, "gallery-dialog-open"); err != nil {
		return err
	}
	if err := pressKey(ctx, browser, session, "Enter", "Enter", 13, "\r"); err != nil {
		return err
	}
	if err := browser.waitExpr(ctx, session, "!!(document.activeElement && document.activeElement.closest('[role=dialog]'))"); err != nil {
		var state string
		_ = browser.evalInto(ctx, session, `(() => {
			const open = document.getElementById('gallery-dialog-open');
			const dlg = document.getElementById('gallery-dialog');
			return JSON.stringify({
				active: document.activeElement && document.activeElement.outerHTML.slice(0, 180),
				expanded: open && open.getAttribute('aria-expanded'),
				hidden: !!(dlg && dlg.closest('[hidden]')),
				scripts: [...document.scripts].map(s => s.src),
				csp: window.__csp || []
			});
		})()`, &state)
		return fmt.Errorf("dialog did not take focus: %w; %s", err, state)
	}
	var label string
	if err := browser.evalInto(ctx, session, `document.getElementById('gallery-dialog') ? (document.getElementById('gallery-dialog').getAttribute('aria-labelledby') || '') : 'missing'`, &label); err != nil {
		return err
	}
	if label == "" || label == "missing" {
		return fmt.Errorf("open dialog has no accessible name (%q)", label)
	}
	if err := pressKey(ctx, browser, session, "Escape", "Escape", 27, ""); err != nil {
		return err
	}
	if err := browser.waitExpr(ctx, session, "!!(document.activeElement && document.activeElement.id === 'gallery-dialog-open')"); err != nil {
		return fmt.Errorf("dialog did not return focus: %w", err)
	}

	if err := pressFocus(ctx, browser, session, "gallery-menu-trigger"); err != nil {
		return err
	}
	if err := pressKey(ctx, browser, session, "ArrowDown", "ArrowDown", 40, ""); err != nil {
		return err
	}
	if err := browser.waitExpr(ctx, session, "!!(document.activeElement && document.activeElement.id === 'gallery-menu-one')"); err != nil {
		return fmt.Errorf("menu did not focus the first item: %w", err)
	}
	if err := pressKey(ctx, browser, session, "Escape", "Escape", 27, ""); err != nil {
		return err
	}
	if err := browser.waitExpr(ctx, session, "!!(document.activeElement && document.activeElement.id === 'gallery-menu-trigger')"); err != nil {
		return fmt.Errorf("menu did not return focus: %w", err)
	}

	if err := pressFocus(ctx, browser, session, "gallery-tip-open"); err != nil {
		return err
	}
	if err := browser.waitExpr(ctx, session, "!!(document.getElementById('gallery-tip') && document.getElementById('gallery-tip').hasAttribute('data-open'))"); err != nil {
		return fmt.Errorf("tooltip did not open on focus: %w", err)
	}

	var violations string
	if err := browser.evalInto(ctx, session, "(window.__csp || []).join('; ')", &violations); err != nil {
		return err
	}
	if violations != "" {
		return fmt.Errorf("CSP violations: %s", violations)
	}

	if err := browser.callSession(ctx, session, "Emulation.setEmulatedMedia", map[string]any{
		"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}},
	}, nil); err != nil {
		return err
	}
	if err := browser.evalInto(ctx, session, `getComputedStyle(document.querySelector('[data-slot="dialog-overlay"]')).animationDuration`, &duration); err != nil {
		return err
	}
	if duration != "0s" {
		return fmt.Errorf("reduced-motion animation-duration = %q, want 0s", duration)
	}

	if err := browser.eval(ctx, session, `document.querySelector('button[value="dark"]').click()`); err != nil {
		return err
	}
	if err := browser.waitExpr(ctx, session, "document.documentElement.className === 'dark'"); err != nil {
		return err
	}
	return assertSharesPopover(ctx, browser, session)
}

func assertReadableType(ctx context.Context, browser *cdpConn, session string) error {
	var report string
	err := browser.evalInto(ctx, session, `(() => {
		const heading = parseFloat(getComputedStyle(document.querySelector('h1')).fontSize);
		const body = parseFloat(getComputedStyle(document.body).fontSize);
		const margin = parseFloat(getComputedStyle(document.querySelector('main p')).marginTop);
		if (!(heading > body)) return 'heading ' + heading + ' is not larger than body ' + body;
		if (!(margin > 0)) return 'paragraph margin is ' + margin;
		return '';
	})()`, &report)
	if err != nil {
		return err
	}
	if report != "" {
		return fmt.Errorf("page type was reset: %s", report)
	}
	return nil
}

func assertDistinctLink(ctx context.Context, browser *cdpConn, session, selector string) error {
	var report string
	err := browser.evalInto(ctx, session, fmt.Sprintf(`(() => {
		const link = document.querySelector(%q);
		if (!link) return 'missing link';
		const cs = getComputedStyle(link);
		const deco = cs.textDecorationLine || '';
		const distinct = deco.indexOf('underline') !== -1 || cs.color !== getComputedStyle(document.body).color;
		return distinct ? '' : deco + ' ' + cs.color;
	})()`, selector), &report)
	if err != nil {
		return err
	}
	if report != "" {
		return fmt.Errorf("activity link is not distinct from body text: %s", report)
	}
	return nil
}

func assertSharesPopover(ctx context.Context, browser *cdpConn, session string) error {
	var report string
	err := browser.evalInto(ctx, session, `(() => {
		const popup = document.querySelector('[data-slot="dialog-content"]');
		if (!popup) return 'missing dialog';
		const probe = document.createElement('div');
		probe.style.backgroundColor = 'var(--popover)';
		document.body.appendChild(probe);
		const equal = getComputedStyle(popup).backgroundColor === getComputedStyle(probe).backgroundColor;
		const detail = getComputedStyle(popup).backgroundColor + ' vs ' + getComputedStyle(probe).backgroundColor;
		probe.remove();
		return equal ? '' : detail;
	})()`, &report)
	if err != nil {
		return err
	}
	if report != "" {
		return fmt.Errorf("dialog background does not use --popover: %s", report)
	}
	return nil
}

func pressFocus(ctx context.Context, browser *cdpConn, session, id string) error {
	return browser.eval(ctx, session, fmt.Sprintf("document.getElementById(%q).focus()", id))
}

func pressKey(ctx context.Context, browser *cdpConn, session, key, code string, vk int, text string) error {
	for _, typ := range []string{"keyDown", "keyUp"} {
		params := map[string]any{
			"type":                  typ,
			"key":                   key,
			"code":                  code,
			"windowsVirtualKeyCode": vk,
			"nativeVirtualKeyCode":  vk,
		}
		if text != "" && typ == "keyDown" {
			params["text"] = text
		}
		if err := browser.callSession(ctx, session, "Input.dispatchKeyEvent", params, nil); err != nil {
			return err
		}
	}
	return nil
}
