package http

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestActivitiesDocument(t *testing.T) {
	const base = "http://127.0.0.1:8080"
	h := mustHandler(t, base)
	rec := get(t, h, "/activities")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200\n%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Fatalf("Content-Type = %q", got)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"<title>Activities</title>",
		`<meta name="description" content="Search and add activities.`,
		`<link rel="canonical" href="` + base + `/activities">`,
		"<h1>Activities</h1>",
		`method="get"`,
		`method="post"`,
		`action="/activities"`,
		`data-dsx-navigate="navigationURL"`,
		`data-dsx-navigation-status`,
		`data-dsx-navigation-sync="action"`,
		`data-dsx-navigation-sync="value"`,
		`id="activity-results"`,
		`id="activity-count"`,
		"6 activities",
		`href="/activities/act-006"`,
		"Ship the board",
		`datetime="2026-11-05T09:00:00Z"`,
		"5 Nov 2026, 09:00 UTC",
		`aria-current="page"`,
		`src="/assets/js/app.js"`,
		`src="/assets/js/extensions/clipboard.js"`,
		`src="/assets/js/extensions/shortcut.js"`,
		`src="/assets/js/extensions/network.js"`,
		`src="/assets/js/extensions/resize.js"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("list HTML missing %q", want)
		}
	}
	if strings.Count(body, "<script") != 14 || !strings.Contains(body, `src="/assets/js/shadcn-templ-`) || !strings.Contains(body, `src="/assets/js/datastar.js"`) || !strings.Contains(body, `src="/assets/js/extensions/scroll.js"`) || !strings.Contains(body, `src="/assets/js/extensions/debounce.js"`) || strings.Contains(body, "<script>") {
		t.Fatalf("script tags = %d, want Datastar, eleven extensions, app and UI behavior bundles", strings.Count(body, "<script"))
	}
	for _, banned := range []string{"data-query-string", "data-replace-url", "jsdelivr", "unpkg.com", "<script>alert", "unsafe-eval"} {
		if strings.Contains(strings.ToLower(body), banned) {
			t.Errorf("list HTML contains %q", banned)
		}
	}
	assertDocumentNonce(t, rec)
	if !strings.Contains(body, "&lt;script&gt;") || !strings.Contains(body, "&amp;") {
		t.Fatal("fixture markup was not escaped")
	}
	assertOrder(t, body, []string{
		"/activities/act-006",
		"/activities/act-005",
		"/activities/act-004",
		"/activities/act-003",
		"/activities/act-002",
		"/activities/act-001",
	})

	req := httptest.NewRequest(http.MethodGet, "/activities", nil)
	req.AddCookie(&http.Cookie{Name: "theme", Value: "dark"})
	themed := httptest.NewRecorder()
	h.ServeHTTP(themed, req)
	if !strings.Contains(themed.Body.String(), `class="dark"`) {
		t.Fatal("activities page ignored the theme cookie")
	}
}

func TestActivityFilterIsANormalGet(t *testing.T) {
	h := mustHandler(t, "http://127.0.0.1:8080")
	rec := get(t, h, "/activities?q=%20toolchain%20&category=task")
	body := rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d\n%s", rec.Code, body)
	}
	if !strings.Contains(body, "1 activity") || !strings.Contains(body, "Pin the toolchain") {
		t.Fatalf("filtered list = %s", body)
	}
	if strings.Contains(body, "Ship the board") || strings.Contains(body, "Kickoff notes") {
		t.Fatal("filter returned a non-matching activity")
	}
	if !strings.Contains(body, `value="toolchain"`) {
		t.Fatal("search input did not keep the trimmed query")
	}
	if !strings.Contains(body, `href="http://127.0.0.1:8080/activities?category=task&amp;q=toolchain"`) {
		t.Fatal("canonical query was not normalized")
	}
	if !strings.Contains(body, `action="/activities?category=task&amp;q=toolchain"`) {
		t.Fatal("create form did not keep the active filter")
	}

	unknown := get(t, h, "/activities?category=nope")
	unknownBody := unknown.Body.String()
	if !strings.Contains(unknownBody, "Unknown category.") || !strings.Contains(unknownBody, "0 activities") {
		t.Fatalf("unknown category body = %s", unknownBody)
	}
	if strings.Contains(unknownBody, "Ship the board") {
		t.Fatal("unknown category showed activities")
	}

	reflected := get(t, h, "/activities?q=%22%3E%3Cscript%3E&category=%3Cscript%3E")
	reflectedBody := reflected.Body.String()
	if strings.Contains(reflectedBody, "<script>") || !strings.Contains(reflectedBody, "&lt;script&gt;") {
		t.Fatal("filter query was not escaped")
	}
}

func TestActivityDetailAndMissing(t *testing.T) {
	const base = "http://127.0.0.1:8080"
	h := mustHandler(t, base)
	rec := get(t, h, "/activities/act-005")
	body := rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d\n%s", rec.Code, body)
	}
	for _, want := range []string{
		"<title>Escape hatch — Activities</title>",
		`<link rel="canonical" href="` + base + `/activities/act-005">`,
		"<h1>Escape hatch</h1>",
		`datetime="2026-11-04T16:45:00Z"`,
		"4 Nov 2026, 16:45 UTC",
		`href="/activities"`,
		"&lt;script&gt;",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("detail HTML missing %q", want)
		}
	}
	if strings.Contains(body, "<script>alert") {
		t.Fatal("detail HTML did not escape the fixture")
	}
	if strings.Contains(body, "Ship the board") {
		t.Fatal("detail page listed another activity")
	}

	missing := get(t, h, "/activities/act-999")
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing status = %d", missing.Code)
	}
	if !strings.Contains(missing.Body.String(), "<h1>Activity not found</h1>") {
		t.Fatalf("missing body = %s", missing.Body.String())
	}
	if !strings.HasPrefix(missing.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("missing Content-Type = %q", missing.Header().Get("Content-Type"))
	}

	req := httptest.NewRequest(http.MethodPost, "/activities/act-001", nil)
	got := httptest.NewRecorder()
	h.ServeHTTP(got, req)
	if got.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST detail = %d, want 405", got.Code)
	}
}

func TestCreateValidationPreservesInput(t *testing.T) {
	h := mustHandlerAt(t, "http://127.0.0.1:8080", boardNow)
	title := `Kept "><script>alert(1)</script>`
	rec := postActivity(t, h, "/activities?category=note", "http://example.com", url.Values{
		"title":    {title},
		"body":     {""},
		"category": {"nope"},
	})
	body := rec.Body.String()
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422\n%s", rec.Code, body)
	}
	if rec.Header().Get("Location") != "" {
		t.Fatalf("validation redirected to %q", rec.Header().Get("Location"))
	}
	for _, want := range []string{
		"Could not create the activity.",
		"Details are required.",
		"Choose a category.",
		"Kickoff notes",
		"&lt;script&gt;",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("422 page missing %q", want)
		}
	}
	if strings.Contains(body, "<script>alert") {
		t.Fatal("preserved title broke out of the attribute")
	}
	if strings.Contains(body, "act-007") {
		t.Fatal("invalid create stored an activity")
	}
	if follow := get(t, h, "/activities"); strings.Contains(follow.Body.String(), "Kept") {
		t.Fatal("invalid title was stored")
	}
}

func TestCreateAcceptsBrowserLineEndings(t *testing.T) {
	h := mustHandlerAt(t, "http://127.0.0.1:8080", boardNow)
	rec := postActivity(t, h, "/activities", "http://example.com", url.Values{
		"title":    {"Browser lines"},
		"body":     {"one\r\ntwo"},
		"category": {"note"},
	})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303\n%s", rec.Code, rec.Body.String())
	}
	detail := get(t, h, "/activities/act-007").Body.String()
	if !strings.Contains(detail, "one\ntwo") || strings.Contains(detail, "\r") {
		t.Fatalf("detail = %q", detail)
	}
}

func TestCreateSuccessRedirectsAndSorts(t *testing.T) {
	h := mustHandlerAt(t, "http://127.0.0.1:8080", boardNow)
	rec := postActivity(t, h, "/activities?category=note", "http://example.com", url.Values{
		"title":    {"  On filter item  "},
		"body":     {"line1\nline2"},
		"category": {"note"},
	})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303\n%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Location"); got != "/activities?category=note&created=act-007" {
		t.Fatalf("Location = %q", got)
	}
	page := get(t, h, rec.Header().Get("Location"))
	body := page.Body.String()
	if page.Code != http.StatusOK {
		t.Fatalf("redirect target status = %d\n%s", page.Code, body)
	}
	if !strings.Contains(body, "Created") || !strings.Contains(body, `href="/activities/act-007"`) {
		t.Fatal("success page missing the acknowledgment")
	}
	if strings.Contains(body, "created=") {
		t.Fatal("canonical page echoed the created query")
	}
	results := section(body, `id="activity-results"`, `id="create-activity"`)
	if !strings.Contains(results, "On filter item") || !strings.Contains(results, "Kickoff notes") {
		t.Fatalf("matching create missing from results: %s", results)
	}
	if !strings.Contains(body, "3 activities") {
		t.Fatalf("count = %s", section(body, `id="activity-count"`, `id="activity-results"`))
	}
	assertOrder(t, results, []string{"/activities/act-007", "/activities/act-004", "/activities/act-001"})

	detail := get(t, h, "/activities/act-007")
	detailBody := detail.Body.String()
	if !strings.Contains(detailBody, `datetime="2030-01-02T03:04:00Z"`) || !strings.Contains(detailBody, "line1\nline2") {
		t.Fatalf("detail = %s", detailBody)
	}

	off := postActivity(t, h, "/activities?category=note", "http://example.com", url.Values{
		"title":    {"Off filter item"},
		"body":     {"not a note"},
		"category": {"event"},
	})
	if off.Header().Get("Location") != "/activities?category=note&created=act-008" {
		t.Fatalf("off-filter Location = %q", off.Header().Get("Location"))
	}
	offPage := get(t, h, off.Header().Get("Location")).Body.String()
	status := section(offPage, `id="activity-status"`, `id="activity-count"`)
	offResults := section(offPage, `id="activity-results"`, `id="create-activity"`)
	if !strings.Contains(status, "Off filter item") {
		t.Fatal("non-matching create had no acknowledgment")
	}
	if strings.Contains(offResults, "Off filter item") {
		t.Fatal("non-matching create was inserted into the filtered list")
	}
}

func TestCreateRejectsCrossOriginAndOversize(t *testing.T) {
	h := mustHandlerAt(t, "http://127.0.0.1:8080", boardNow)
	cross := postActivity(t, h, "/activities", "https://evil.example", url.Values{
		"title": {"Cross site"}, "body": {"no"}, "category": {"note"},
	})
	if cross.Code != http.StatusForbidden {
		t.Fatalf("cross-origin = %d, want 403", cross.Code)
	}
	missing := postActivity(t, h, "/activities", "", url.Values{
		"title": {"No origin"}, "body": {"no"}, "category": {"note"},
	})
	if missing.Code != http.StatusForbidden {
		t.Fatalf("missing origin = %d, want 403", missing.Code)
	}
	if strings.Contains(get(t, h, "/activities").Body.String(), "Cross site") {
		t.Fatal("rejected create was stored")
	}

	req := httptest.NewRequest(http.MethodPost, "/activities", strings.NewReader(strings.Repeat("a", maxFormBytes+1)))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", "http://example.com")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("oversize = %d, want 400", rec.Code)
	}
}

func TestThemeNextStaysOnSite(t *testing.T) {
	h := mustHandler(t, "http://127.0.0.1:8080")
	ok := postThemeNext(t, h, "/activities?category=note&q=pin+the")
	if ok.Code != http.StatusSeeOther || ok.Header().Get("Location") != "/activities?category=note&q=pin+the" {
		t.Fatalf("theme next = %d %q", ok.Code, ok.Header().Get("Location"))
	}
	detail := postThemeNext(t, h, "/activities/act-001")
	if detail.Header().Get("Location") != "/activities/act-001" {
		t.Fatalf("detail next = %q", detail.Header().Get("Location"))
	}
	for _, raw := range []string{
		"https://evil.example",
		"//evil.example",
		"/\\evil",
		"/activities/../secret",
		"/healthz",
		"/\n/evil",
	} {
		rec := postThemeNext(t, h, raw)
		if rec.Header().Get("Location") != "/" {
			t.Errorf("next %q redirected to %q", raw, rec.Header().Get("Location"))
		}
	}
}

func TestCreatedQueryDoesNotReflectUnknown(t *testing.T) {
	h := mustHandler(t, "http://127.0.0.1:8080")
	body := get(t, h, "/activities?created=%3Cscript%3E").Body.String()
	if strings.Contains(body, "<script>") || strings.Contains(body, "Created") {
		t.Fatal("unknown created query was reflected")
	}
}

func mustHandlerAt(t *testing.T, baseURL string, now time.Time) http.Handler {
	t.Helper()
	h, err := NewHandler(Config{BaseURL: baseURL, Now: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func postActivity(t *testing.T, h http.Handler, path, origin string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func postThemeNext(t *testing.T, h http.Handler, next string) *httptest.ResponseRecorder {
	t.Helper()
	form := url.Values{"theme": {"dark"}, "next": {next}}
	req := httptest.NewRequest(http.MethodPost, "/theme", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", "http://example.com")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func assertOrder(t *testing.T, body string, want []string) {
	t.Helper()
	last := -1
	for _, part := range want {
		i := strings.Index(body, part)
		if i < 0 || i < last {
			t.Fatalf("%q not after previous link in %s", part, body)
		}
		last = i
	}
}

func section(body, start, end string) string {
	i := strings.Index(body, start)
	if i < 0 {
		return ""
	}
	body = body[i:]
	j := strings.Index(body, end)
	if j < 0 {
		return body
	}
	return body[:j]
}

var boardNow = time.Date(2030, 1, 2, 3, 4, 0, 0, time.UTC)
