package http

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/dlukt/templ-datastar-starter/internal/datastar"
)

func TestDatastarRequestContracts(t *testing.T) {
	h := mustHandlerAt(t, "http://127.0.0.1:8080", boardNow)

	t.Run("full document", func(t *testing.T) {
		rec := get(t, h, "/activities?q=ship")
		body := rec.Body.String()
		if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html") {
			t.Fatalf("status=%d type=%q", rec.Code, rec.Header().Get("Content-Type"))
		}
		if !strings.Contains(strings.ToLower(body), "<!doctype html>") || !strings.Contains(body, "<html") {
			t.Fatal("ordinary GET was not a full document")
		}
		if rec.Header().Get("Datastar-Selector") != "" || strings.Contains(body, "event: datastar-patch") {
			t.Fatal("ordinary GET was framed as a patch")
		}
		if !strings.Contains(body, "Ship the board") || !strings.Contains(body, `href="http://127.0.0.1:8080/activities?q=ship"`) {
			t.Fatalf("full document lost the canonical filter:\n%s", body)
		}
		if strings.Contains(body, "datastar=") {
			t.Fatal("canonical document exposed a signal query")
		}
		leaky := get(t, h, "/activities?q=ship&datastar="+url.QueryEscape(`{"q":"secret-signal"}`))
		if strings.Contains(leaky.Body.String(), "secret-signal") || strings.Contains(leaky.Body.String(), "datastar=") {
			t.Fatal("full document copied untrusted signals into the page or canonical URL")
		}
		assertDocumentNonce(t, rec)
	})

	t.Run("header false stays a document", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/activities", nil)
		req.Header.Set("Datastar-Request", "false")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if !strings.Contains(strings.ToLower(rec.Body.String()), "<!doctype html>") {
			t.Fatal("Datastar-Request: false was treated as enhanced")
		}
	})

	t.Run("targeted patch", func(t *testing.T) {
		title := `"><button data-on:click="alert(1)">x`
		category := `"><img src=x onerror=alert(2)>`
		rec := postDatastar(t, h, "/activities?category=note&datastar="+url.QueryEscape(`{"title":"signal-title-marker"}`), url.Values{
			"title":    {title},
			"body":     {""},
			"category": {category},
		})
		body := rec.Body.String()
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200\n%s", rec.Code, body)
		}
		if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
			t.Fatalf("Content-Type = %q", got)
		}
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("Cache-Control = %q, want no-store", rec.Header().Get("Cache-Control"))
		}
		if rec.Header().Get("Datastar-Selector") != "#create-activity" || rec.Header().Get("Datastar-Mode") != "outer" {
			t.Fatalf("patch headers selector=%q mode=%q", rec.Header().Get("Datastar-Selector"), rec.Header().Get("Datastar-Mode"))
		}
		if strings.Contains(strings.ToLower(body), "<!doctype html>") || strings.Contains(body, "<html") || strings.Contains(body, "data-nonce") || strings.Contains(body, "<script") {
			t.Fatal("validation patch was a document or carried a nonce")
		}
		if strings.Contains(body, "Ship the board") || strings.Contains(body, `id="activity-results"`) {
			t.Fatal("validation patch included the result list")
		}
		if strings.Contains(body, "signal-title-marker") || strings.Contains(body, "datastar=") {
			t.Fatal("validation patch copied untrusted signals")
		}
		for _, want := range []string{"Could not create the activity.", "Details are required.", "Choose a category.", `id="create-activity"`, `action="/activities?category=note"`} {
			if !strings.Contains(body, want) {
				t.Errorf("422 patch missing %q", want)
			}
		}
		if strings.Contains(body, `data-on:click="alert(1)"`) || strings.Contains(body, `<button data-on`) || strings.Contains(body, "<img") || strings.Contains(body, "<script") {
			t.Fatalf("user data became markup:\n%s", body)
		}
		if !strings.Contains(body, "alert(1)") || !strings.Contains(body, "onerror") {
			t.Fatal("preserved input was dropped instead of escaped")
		}
		if follow := get(t, h, "/activities"); strings.Contains(follow.Body.String(), "alert(1)") {
			t.Fatal("invalid enhanced create stored the title")
		}
	})

	t.Run("json mutation is not a form", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/activities", strings.NewReader(`{"title":"<script>alert(9)</script>"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Datastar-Request", "true")
		req.Header.Set("Origin", "http://example.com")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnsupportedMediaType {
			t.Fatalf("status = %d, want 415\n%s", rec.Code, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), "alert(9)") || strings.Contains(rec.Body.String(), "data-on") {
			t.Fatal("JSON signal body was reflected")
		}
	})

	t.Run("sdk sse", func(t *testing.T) {
		marker := `{"q":"zzzz-no-match","title":"\" data-on:click=\"alert(3)"}`
		req := httptest.NewRequest(http.MethodGet, "/activities?q=ship&datastar="+url.QueryEscape(marker), nil)
		req.Header.Set("Datastar-Request", "true")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		body := rec.Body.String()
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d\n%s", rec.Code, body)
		}
		if got := rec.Header().Get("Content-Type"); got != "text/event-stream" {
			t.Fatalf("Content-Type = %q, want text/event-stream", got)
		}
		if rec.Header().Get("Cache-Control") != "no-cache" {
			t.Fatalf("Cache-Control = %q, want the SDK no-cache", rec.Header().Get("Cache-Control"))
		}
		if strings.Contains(strings.ToLower(body), "<!doctype html>") || strings.Contains(body, "data-nonce") || strings.Contains(body, "text/javascript") {
			t.Fatal("SSE response looked like a document or a script")
		}
		if strings.Count(body, "event: datastar-patch-elements") != 3 {
			t.Fatalf("element events = %d\n%s", strings.Count(body, "event: datastar-patch-elements"), body)
		}
		if !strings.Contains(body, "event: datastar-patch-signals") || !strings.Contains(body, `"activityPending":false`) || !strings.Contains(body, `"navigationURL":"/activities?q=ship"`) {
			t.Fatalf("signal event missing:\n%s", body)
		}
		if !strings.Contains(body, `id="activity-results"`) || !strings.Contains(body, `id="activity-count"`) || !strings.Contains(body, `id="filter-error"`) || !strings.Contains(body, "Ship the board") || !strings.Contains(body, "1 activity") {
			t.Fatalf("list and count were not one snapshot:\n%s", body)
		}
		if strings.Contains(body, "alert(3)") || strings.Contains(body, "zzzz-no-match") || strings.Contains(body, "data-on:click") {
			t.Fatal("untrusted signals changed the patch or became an expression")
		}
		if strings.Contains(body, "event: ") && strings.Contains(body, "execute") {
			t.Fatal("response contained an execute-script event")
		}
	})

	t.Run("canonical filtered path is server-authored", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/activities?q=%20toolchain%20&category=task&created=act-006", nil)
		req.Header.Set("Datastar-Request", "true")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		body := rec.Body.String()
		if rec.Code != http.StatusOK {
			t.Fatalf("enhanced GET status = %d", rec.Code)
		}
		// The SDK's JSON encoder may escape '&' as \\u0026. Decode the
		// SSE signal JSON instead of matching its wire representation.
		var signals struct {
			NavigationURL string `json:"navigationURL"`
		}
		const prefix = "data: signals "
		index := strings.Index(body, prefix)
		if index == -1 {
			t.Fatalf("SSE contains no signal payload: %s", body)
		}
		payload := strings.SplitN(body[index+len(prefix):], "\n", 2)[0]
		if err := json.Unmarshal([]byte(payload), &signals); err != nil {
			t.Fatalf("decode SSE signal JSON: %v\n%s", err, body)
		}
		if signals.NavigationURL != "/activities?category=task&q=toolchain" {
			t.Fatalf("SSE canonical = %q, want normalized URL without transient parameters", signals.NavigationURL)
		}
	})

	t.Run("unknown category notice is patched", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/activities?category=does-not-exist", nil)
		req.Header.Set("Datastar-Request", "true")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		body := rec.Body.String()
		if rec.Code != http.StatusOK || !strings.Contains(body, `id="filter-error"`) ||
			!strings.Contains(body, "Unknown category.") ||
			!strings.Contains(body, `"navigationURL":"/activities?category=does-not-exist"`) {
			t.Fatalf("unknown category SSE is incoherent: %s", body)
		}
	})

	t.Run("bad signals are not echoed", func(t *testing.T) {
		raw := `not-json-<script>alert(4)</script>`
		req := httptest.NewRequest(http.MethodGet, "/activities?datastar="+url.QueryEscape(raw), nil)
		req.Header.Set("Datastar-Request", "true")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", rec.Code)
		}
		if strings.Contains(rec.Body.String(), "alert(4)") || strings.Contains(rec.Body.String(), "<script") {
			t.Fatal("invalid signals were reflected")
		}
	})

	t.Run("oversized signals", func(t *testing.T) {
		raw := `{"q":"` + strings.Repeat("a", datastar.MaxSignalBytes) + `"}`
		req := httptest.NewRequest(http.MethodGet, "/activities?datastar="+url.QueryEscape(raw), nil)
		req.Header.Set("Datastar-Request", "true")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", rec.Code)
		}
	})

	t.Run("detail stays a document", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/activities/act-006", nil)
		req.Header.Set("Datastar-Request", "true")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || !strings.Contains(strings.ToLower(rec.Body.String()), "<!doctype html>") {
			t.Fatal("detail negotiation changed; enhanced detail is not this issue")
		}
	})

	t.Run("enhanced success stays a redirect", func(t *testing.T) {
		rec := postDatastar(t, h, "/activities?category=note", url.Values{
			"title":    {"Enhanced later"},
			"body":     {"still a redirect"},
			"category": {"note"},
		})
		if rec.Code != http.StatusSeeOther {
			t.Fatalf("status = %d, want 303; enhanced success belongs to M2-T3\n%s", rec.Code, rec.Body.String())
		}
	})
}

func TestDatastarBundleIsServedByGo(t *testing.T) {
	h := mustHandler(t, "http://127.0.0.1:8080")
	rec := get(t, h, "/assets/js/datastar.js")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/javascript") {
		t.Fatalf("Content-Type = %q", got)
	}
	body := rec.Body.Bytes()
	sum := sha256.Sum256(body)
	if hex.EncodeToString(sum[:]) != datastar.ClientBundleSHA256 {
		t.Fatalf("served bundle hash = %x, want %s", sum, datastar.ClientBundleSHA256)
	}
	repo, err := os.ReadFile(filepath.Join(moduleRoot(t), "assets/js/datastar.js"))
	if err != nil {
		t.Fatal(err)
	}
	if string(repo) != string(body) {
		t.Fatal("served bundle differs from the vendored file")
	}
	text := string(body)
	if strings.Contains(text, "sourceMappingURL") || strings.Contains(text, "jsdelivr") || strings.Contains(text, "unpkg") {
		t.Fatal("vendored bundle still points at a remote map or CDN")
	}
	if !strings.Contains(text, "// Datastar v1.0.4") || !strings.Contains(text, "datastar-patch-elements") || !strings.Contains(text, "Datastar-Request") {
		t.Fatal("vendored bundle is not the pinned v1.0.4 core file")
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		t.Fatal("no build info")
	}
	var got string
	for _, mod := range info.Deps {
		if mod.Path == datastar.SDKModule {
			got = mod.Version
		}
	}
	if got != datastar.SDKVersion {
		t.Fatalf("SDK %s = %q, want %s", datastar.SDKModule, got, datastar.SDKVersion)
	}
	csp := rec.Header().Get("Content-Security-Policy")
	if strings.Contains(csp, "unsafe-eval") || strings.Contains(csp, "unsafe-inline") || !strings.Contains(csp, "script-src 'self' 'nonce-") {
		t.Fatalf("asset CSP = %q", csp)
	}
}

func TestPinnedClientDropsNon200Patches(t *testing.T) {
	body, err := os.ReadFile(filepath.Join(moduleRoot(t), "assets/js/datastar.js"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	gate := strings.Index(text, `if(E!==200){if(g!=="never"`)
	if gate < 0 {
		t.Fatal("pinned bundle no longer has the non-200 gate; re-check enhanced status codes")
	}
	kind := strings.Index(text[gate:], "text/html")
	if kind < 0 {
		t.Fatal("content-type handling is not after the status gate")
	}
	window := text[gate : gate+kind]
	if !strings.Contains(window, "return") {
		t.Fatal("non-200 responses reach content-type handling")
	}
}

func postDatastar(t *testing.T, h http.Handler, path string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", "http://example.com")
	req.Header.Set("Datastar-Request", "true")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func assertDocumentNonce(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	nonce := nonceFromCSP(t, rec.Header().Get("Content-Security-Policy"))
	body := rec.Body.String()
	if strings.Contains(rec.Header().Get("Content-Security-Policy"), "unsafe-eval") || strings.Contains(body, "unsafe-eval") {
		t.Fatal("document enabled unsafe-eval")
	}
	if !strings.Contains(body, `data-nonce="`+nonce+`"`) {
		t.Fatal("html data-nonce does not match the CSP nonce")
	}
	if strings.Count(body, `nonce="`+nonce+`"`) < 3 {
		t.Fatal("a document script is missing the CSP nonce")
	}
	if strings.Contains(body, `nonce=""`) {
		t.Fatal("empty nonce attribute")
	}
}

func nonceFromCSP(t *testing.T, csp string) string {
	t.Helper()
	const marker = "'nonce-"
	i := strings.Index(csp, marker)
	if i < 0 {
		t.Fatalf("CSP has no nonce: %s", csp)
	}
	rest := csp[i+len(marker):]
	end := strings.Index(rest, "'")
	if end < 0 || end == 0 {
		t.Fatalf("CSP nonce is malformed: %s", csp)
	}
	return rest[:end]
}
