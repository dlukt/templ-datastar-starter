package http

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestGalleryDocument(t *testing.T) {
	h := mustHandler(t, "http://127.0.0.1:8080")
	rec := get(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`id="component-gallery"`,
		`id="gallery-heading"`,
		`id="gallery-dialog"`,
		`id="gallery-dialog-open"`,
		`id="gallery-dialog-inside"`,
		`id="gallery-dialog-summary"`,
		`role="dialog"`,
		`aria-haspopup="dialog"`,
		`id="gallery-menu"`,
		`id="gallery-menu-trigger"`,
		`id="gallery-menu-one"`,
		`role="menu"`,
		`role="menuitem"`,
		`aria-haspopup="menu"`,
		`id="gallery-tip"`,
		`id="gallery-tip-open"`,
		`id="gallery-tip-text"`,
		`role="tooltip"`,
		`aria-describedby="gallery-tip"`,
		`href="/assets/css/ui.css"`,
		`src="/assets/js/shadcn-templ-`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("home HTML missing %q", want)
		}
	}
	nonce := nonceFromCSP(t, rec.Header().Get("Content-Security-Policy"))
	if !strings.Contains(body, `data-nonce="`+nonce+`"`) || !strings.Contains(body, `nonce="`+nonce+`"`) {
		t.Fatal("behavior script nonce does not match the document CSP nonce")
	}
	if strings.Contains(body, `nonce=""`) {
		t.Error("empty nonce attribute would block the behavior script")
	}
	if strings.Contains(strings.ToLower(body), "style=") {
		t.Error("home HTML has an inline style attribute")
	}
	if strings.Count(body, "Theme tokens apply to every control on this page, including this note.") < 2 {
		t.Error("tooltip text is not also in the no-JS page")
	}
	csp := rec.Header().Get("Content-Security-Policy")
	if strings.Contains(csp, "unsafe-inline") || strings.Contains(csp, "unsafe-eval") || !strings.Contains(csp, "script-src 'self'") {
		t.Fatalf("CSP = %q", csp)
	}

	script := scriptSrc(t, body)
	scriptRec := get(t, h, script)
	if scriptRec.Code != http.StatusOK {
		t.Fatalf("script %s status = %d", script, scriptRec.Code)
	}
	js := scriptRec.Body.String()
	if regexp.MustCompile(`\beval\s*\(`).MatchString(js) || regexp.MustCompile(`\bFunction\s*\(`).MatchString(js) {
		t.Fatal("behavior script calls eval or Function")
	}

	ui := get(t, h, "/assets/css/ui.css")
	if ui.Code != http.StatusOK {
		t.Fatalf("ui.css status = %d", ui.Code)
	}
	css := ui.Body.String()
	if !strings.Contains(css, ".bg-popover{background-color:var(--popover)}") {
		t.Fatal("ui.css does not map popover to the shared token")
	}
	if strings.Contains(css, "http://") || strings.Contains(css, "https://") {
		t.Fatal("ui.css references a remote URL")
	}
	if strings.Contains(css, "h1,h2,h3,h4,h5,h6{font-size:inherit") || strings.Contains(css, "a{color:inherit") {
		t.Fatal("ui.css includes Tailwind Preflight, which resets existing headings and links")
	}

	app, err := os.ReadFile(filepath.Join(moduleRoot(t), "assets/css/app.css"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(app), "animation-duration: var(--motion-fast)") {
		t.Fatal("gallery motion does not use --motion-fast")
	}
	tokens, err := os.ReadFile(filepath.Join(moduleRoot(t), "assets/css/tokens.css"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(tokens), "prefers-reduced-motion: reduce") || !strings.Contains(string(tokens), "--motion-fast: 0ms") {
		t.Fatal("tokens.css no longer suppresses motion")
	}

	activities := get(t, h, "/activities")
	if !strings.Contains(activities.Body.String(), script) {
		t.Fatal("activity page does not load the same behavior script")
	}
	if strings.Contains(activities.Body.String(), `id="component-gallery"`) {
		t.Fatal("gallery was copied onto the activity page")
	}
}

func scriptSrc(t *testing.T, body string) string {
	t.Helper()
	const marker = `src="/assets/js/shadcn-templ-`
	i := strings.Index(body, marker)
	if i < 0 {
		t.Fatal("behavior script src not found")
	}
	rest := body[i+len(`src="`):]
	end := strings.Index(rest, `"`)
	if end < 0 {
		t.Fatal("behavior script src is unterminated")
	}
	return rest[:end]
}
