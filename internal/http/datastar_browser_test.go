package http

import (
	"context"
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestDatastarNonceModeInBrowser(t *testing.T) {
	chrome := findChrome(t)
	if chrome == "" {
		t.Skip("no Chromium found; set CHROME to cover Datastar nonce mode")
	}
	srv := httptest.NewServer(mustHandler(t, "http://127.0.0.1:8080"))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	violations, probe, nonceLeft, err := exerciseDatastarCSP(ctx, chrome, srv.URL+"/")
	if err != nil {
		t.Fatal(err)
	}
	if probe != "1" {
		t.Fatalf("csp probe = %q, want 1; nonce mode did not run the static expression", probe)
	}
	if nonceLeft {
		t.Fatal("Datastar left data-nonce on html; CSP mode did not engage")
	}
	for _, v := range violations {
		if strings.Contains(v, "unsafe-eval") || strings.Contains(v, "eval") {
			t.Fatalf("CSP violation: %s", v)
		}
	}
}

func exerciseDatastarCSP(ctx context.Context, chrome, pageURL string) (violations []string, probe string, nonceLeft bool, err error) {
	profile, err := os.MkdirTemp("", "datastar-chrome-")
	if err != nil {
		return nil, "", false, err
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
		return nil, "", false, err
	}
	if err := cmd.Start(); err != nil {
		return nil, "", false, err
	}
	defer func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	}()

	wsURL, err := waitDevtools(ctx, stderr)
	if err != nil {
		return nil, "", false, err
	}
	browser, err := dialCDP(ctx, wsURL)
	if err != nil {
		return nil, "", false, err
	}
	defer browser.Close()

	var created struct {
		TargetID string `json:"targetId"`
	}
	if err := browser.call(ctx, "Target.createTarget", map[string]any{"url": "about:blank"}, &created); err != nil {
		return nil, "", false, err
	}
	var attached struct {
		SessionID string `json:"sessionId"`
	}
	if err := browser.call(ctx, "Target.attachToTarget", map[string]any{
		"targetId": created.TargetID,
		"flatten":  true,
	}, &attached); err != nil {
		return nil, "", false, err
	}
	session := attached.SessionID
	if err := browser.callSession(ctx, session, "Page.enable", map[string]any{}, nil); err != nil {
		return nil, "", false, err
	}
	if err := browser.callSession(ctx, session, "Page.addScriptToEvaluateOnNewDocument", map[string]any{
		"source": `window.__csp = [];
document.addEventListener('securitypolicyviolation', (e) => {
  window.__csp.push(e.violatedDirective + ' ' + e.blockedURI);
});`,
	}, nil); err != nil {
		return nil, "", false, err
	}
	if err := browser.callSession(ctx, session, "Page.navigate", map[string]any{"url": pageURL}, nil); err != nil {
		return nil, "", false, err
	}
	if err := browser.waitExpr(ctx, session, `!!(document.getElementById('csp-probe') && document.getElementById('csp-probe').textContent === '1')`); err != nil {
		return nil, "", false, fmt.Errorf("probe did not become 1: %w", err)
	}
	var got struct {
		Probe     string   `json:"probe"`
		NonceLeft bool     `json:"nonceLeft"`
		CSP       []string `json:"csp"`
	}
	if err := browser.evalInto(ctx, session, `({
		probe: document.getElementById('csp-probe').textContent,
		nonceLeft: document.documentElement.hasAttribute('data-nonce'),
		csp: window.__csp || []
	})`, &got); err != nil {
		return nil, "", false, err
	}
	return got.CSP, got.Probe, got.NonceLeft, nil
}
