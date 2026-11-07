package http

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestDatastarServerNavigationBrowser(t *testing.T) {
	chrome := findChrome(t)
	if chrome == "" {
		t.Skip("no Chromium found; set CHROME to verify enhanced GET navigation")
	}

	entered := make(chan struct{}, 1)
	release := make(chan struct{})
	nativeEntered := make(chan struct{}, 1)
	var partialRequests atomic.Int32
	var transportDrops atomic.Int32
	inner := mustHandler(t, "http://127.0.0.1:8080")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/activities" && r.Header.Get("Datastar-Request") == "true" {
			switch r.URL.Query().Get("q") {
			case "toolchain":
				select {
				case entered <- struct{}{}:
				default:
				}
				select {
				case <-release:
				case <-r.Context().Done():
					return
				}
			case "offline":
				http.Error(w, "temporarily unavailable", http.StatusServiceUnavailable)
				return
			case "transport-drop":
				transportDrops.Add(1)
				// Start a valid SSE response, then break the transport
				// before emitting any Datastar patch. Chromium itself
				// transparently resends idempotent GETs if a connection
				// closes before response headers; counting those socket
				// attempts does NOT test Datastar's retryMaxCount.
				// After headers and one SSE comment, a truncated chunked
				// stream instead exercises Datastar's retry handling.
				w.Header().Set("Content-Type", "text/event-stream")
				w.Header().Set("Cache-Control", "no-cache")
				w.WriteHeader(http.StatusOK)
				_, _ = fmt.Fprint(w, ": transport interrupted before patch\n\n")
				w.(http.Flusher).Flush()
				// Give Chromium a chance to receive the response headers
				// before the socket is torn down; otherwise the test can
				// inadvertently exercise Chrome's pre-header GET replay.
				time.Sleep(25 * time.Millisecond)
				conn, _, err := w.(http.Hijacker).Hijack()
				if err == nil {
					_ = conn.Close()
				}
				return
			case "partial", "partial-hold":
				if r.URL.Query().Get("q") == "partial" {
					partialRequests.Add(1)
				}
				// Send a real Datastar DOM patch without the canonical
				// signal. A finite but incomplete stream must never commit.
				w.Header().Set("Content-Type", "text/event-stream")
				w.Header().Set("Cache-Control", "no-cache")
				w.WriteHeader(http.StatusOK)
				marker := "PARTIAL-NAV-STREAM"
				if r.URL.Query().Get("q") == "partial-hold" {
					marker = "DIRTY-FROM-ABORTED-GET"
				}
				_, _ = fmt.Fprintf(w, "event: datastar-patch-elements\ndata: selector #activity-results\ndata: mode outer\ndata: elements <div id=\"activity-results\"><p>%s</p></div>\n\n", marker)
				w.(http.Flusher).Flush()
				if r.URL.Query().Get("q") == "partial-hold" {
					<-r.Context().Done()
				}
				return
			case "hold-native":
				select {
				case nativeEntered <- struct{}{}:
				default:
				}
				<-r.Context().Done()
				return
			}
		}
		inner.ServeHTTP(w, r)
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	profile, err := os.MkdirTemp("", "dsx-navigation-chrome-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(profile)

	cmd := exec.CommandContext(ctx, chrome,
		"--headless=new", "--disable-gpu", "--no-sandbox",
		"--remote-debugging-port=0", "--remote-allow-origins=*",
		"--user-data-dir="+profile, "about:blank",
	)
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }()

	wsURL, err := waitDevtools(ctx, stderr)
	if err != nil {
		t.Fatal(err)
	}
	browser, err := dialCDP(ctx, wsURL)
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	var target struct {
		TargetID string `json:"targetId"`
	}
	if err := browser.call(ctx, "Target.createTarget", map[string]any{"url": "about:blank"}, &target); err != nil {
		t.Fatal(err)
	}
	var attached struct {
		SessionID string `json:"sessionId"`
	}
	if err := browser.call(ctx, "Target.attachToTarget", map[string]any{
		"targetId": target.TargetID, "flatten": true,
	}, &attached); err != nil {
		t.Fatal(err)
	}
	session := attached.SessionID
	if err := browser.callSession(ctx, session, "Page.enable", map[string]any{}, nil); err != nil {
		t.Fatal(err)
	}
	if err := browser.callSession(ctx, session, "Page.addScriptToEvaluateOnNewDocument", map[string]any{
		"source": `window.__navigationCSP = [];
document.addEventListener("securitypolicyviolation", (e) =>
  window.__navigationCSP.push(e.violatedDirective + " " + e.blockedURI));`,
	}, nil); err != nil {
		t.Fatal(err)
	}
	if err := browser.callSession(ctx, session, "Page.navigate", map[string]any{
		"url": srv.URL + "/activities",
	}, nil); err != nil {
		t.Fatal(err)
	}
	wait := func(expr string) {
		t.Helper()
		if err := browser.waitExpr(ctx, session, expr); err != nil {
			t.Fatal(err)
		}
	}
	run := func(expr string) {
		t.Helper()
		if err := browser.eval(ctx, session, expr); err != nil {
			t.Fatal(err)
		}
	}
	wait(`document.querySelector('[data-dsx-navigate]')?.dataset.dsxNavigateActive === "true"`)
	wait(`document.querySelector("#activity-count")?.textContent === "6 activities"`)

	run(`(() => {
		const form = document.querySelector('[data-dsx-navigate]');
		form.querySelector('[name=q]').value = ' ship ';
		form.requestSubmit();
	})()`)
	wait(`location.pathname + location.search === "/activities?q=ship" &&
		document.querySelector("#activity-count")?.textContent === "1 activity" &&
		document.querySelector("#activity-results")?.textContent.includes("Ship the board")`)
	wait(`document.querySelector("#create-activity")?.getAttribute("action") === "/activities?q=ship" &&
		document.querySelector('input[name=next]')?.value === "/activities?q=ship" &&
		document.querySelector('[data-dsx-navigation-sync="hide-without-query"]')?.hidden === false &&
		document.querySelector('link[rel=canonical]')?.href === "http://127.0.0.1:8080/activities?q=ship"`)

	// Back/Forward reloads SSR instead of restoring a stale DOM snapshot.
	run("history.back()")
	wait(`location.pathname + location.search === "/activities" &&
		document.querySelector("#activity-count")?.textContent === "6 activities" &&
		document.querySelector('[name=q]')?.value === ""`)
	wait(`document.querySelector('[data-dsx-navigate]')?.dataset.dsxNavigateActive === "true"`)
	run("history.forward()")
	wait(`location.pathname + location.search === "/activities?q=ship" &&
		document.querySelector("#activity-count")?.textContent === "1 activity"`)
	wait(`document.querySelector('[data-dsx-navigate]')?.dataset.dsxNavigateActive === "true"`)

	// A different-URL request cannot overwrite a more recent filter result.
	run(`(() => {
		const form = document.querySelector('[data-dsx-navigate]');
		form.querySelector('[name=q]').value = 'toolchain';
		form.requestSubmit();
	})()`)
	select {
	case <-entered:
	case <-ctx.Done():
		t.Fatal("first enhanced request never reached the server")
	}
	run(`(() => {
		const form = document.querySelector('[data-dsx-navigate]');
		form.querySelector('[name=q]').value = 'ship';
		form.requestSubmit();
	})()`)
	wait(`location.search === "?q=ship" &&
		document.querySelector("#activity-results")?.textContent.includes("Ship the board")`)
	close(release)
	time.Sleep(150 * time.Millisecond)
	var result string
	if err := browser.evalInto(ctx, session, `JSON.stringify({
		path: location.pathname + location.search,
		count: document.querySelector("#activity-count")?.textContent,
		results: document.querySelector("#activity-results")?.textContent,
		csp: window.__navigationCSP || []
	})`, &result); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result, "\"path\":\"/activities?q=ship\"") ||
		!strings.Contains(result, "\"count\":\"1 activity\"") ||
		!strings.Contains(result, "Ship the board") ||
		strings.Contains(result, "Pin the toolchain") ||
		!strings.Contains(result, "\"csp\":[]") {
		t.Fatalf("stale result, wrong URL or CSP violation: %s", result)
	}

	// A non-200 enhanced response cannot push history or patch the list.
	run(`(() => {
		const form = document.querySelector('[data-dsx-navigate]');
		form.querySelector('[name=q]').value = 'offline';
		form.requestSubmit();
	})()`)
	wait(`document.querySelector("[data-dsx-navigation-status]")?.textContent.includes("Could not update results")`)
	var after string
	if err := browser.evalInto(ctx, session, `location.pathname + location.search + "|" +
		document.querySelector("#activity-results")?.textContent`, &after); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(after, "/activities?q=ship|") || !strings.Contains(after, "Ship the board") {
		t.Fatal(fmt.Errorf("failed request changed committed state: %s", after))
	}

	// A transport failure after HTTP headers but before any DOM patch must
	// report an error without Datastar retries and keep committed results.
	// Count Datastar's 'retrying' events, not network-level connection
	// attempts: Chromium can replay a GET before response headers itself.
	run(`(() => {
		window.__dsxTransportRetryEvents = 0;
		document.addEventListener("datastar-fetch", e => {
			if (e.detail?.type === "retrying") window.__dsxTransportRetryEvents++;
		});
	})()`)
	run(`(() => {
		const form = document.querySelector('[data-dsx-navigate]');
		form.querySelector('[name=q]').value = 'transport-drop';
		form.requestSubmit();
	})()`)
	wait(`document.querySelector("[data-dsx-navigation-status]")?.textContent.includes("Could not update results")`)
	if got := transportDrops.Load(); got < 1 {
		t.Fatal("dropped transport test request never reached the server")
	}
	var retries int
	if err := browser.evalInto(ctx, session, `window.__dsxTransportRetryEvents`, &retries); err != nil {
		t.Fatal(err)
	}
	if retries != 0 {
		t.Fatalf("Datastar retried failed GET %d times (HTTP attempts: %d)", retries, transportDrops.Load())
	}
	var afterDrop string
	if err := browser.evalInto(ctx, session, `location.pathname + location.search + "|" +
		document.querySelector("#activity-results")?.textContent`, &afterDrop); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(afterDrop, "/activities?q=ship|") || !strings.Contains(afterDrop, "Ship the board") {
		t.Fatalf("failed transport mutated the committed result: %s", afterDrop)
	}

	// A failed connection after a Datastar element patch must restore the
	// previous committed document, not leave a mixed URL/list/form state.
	// The session flag confirms the damaged fragment reached Datastar first.
	run(`document.addEventListener("datastar-fetch", e => {
		if (e.detail?.type === "datastar-patch-elements" &&
		    e.detail.argsRaw?.elements?.includes("PARTIAL-NAV-STREAM")) {
			sessionStorage.setItem("dsxSawPartialPatch", "yes");
		}
	})`)
	var beforeReload float64
	if err := browser.evalInto(ctx, session, `performance.timeOrigin`, &beforeReload); err != nil {
		t.Fatal(err)
	}
	run(`(() => {
		const form = document.querySelector('[data-dsx-navigate]');
		form.querySelector('[name=q]').value = 'partial';
		form.requestSubmit();
	})()`)
	checkRestored := fmt.Sprintf(`performance.timeOrigin !== %s &&
		location.pathname + location.search === "/activities?q=ship" &&
		document.querySelector("#activity-count")?.textContent === "1 activity" &&
		document.querySelector("#activity-results")?.textContent.includes("Ship the board") &&
		document.querySelector("#create-activity")?.getAttribute("action") === "/activities?q=ship" &&
		sessionStorage.getItem("dsxSawPartialPatch") === "yes"`, strconv.FormatFloat(beforeReload, 'g', -1, 64))
	if err := browser.waitExpr(ctx, session, checkRestored); err != nil {
		var state string
		_ = browser.evalInto(ctx, session, `JSON.stringify({
			href: location.href, start: performance.timeOrigin,
			sawPatch: sessionStorage.getItem("dsxSawPartialPatch"),
			results: document.querySelector("#activity-results")?.textContent,
			status: document.querySelector("[data-dsx-navigation-status]")?.textContent,
			csp: window.__navigationCSP || []
		})`, &state)
		t.Fatalf("incomplete SSE did not restore the committed SSR view: %v; state=%s; requests=%d", err, state, partialRequests.Load())
	}
	if got := partialRequests.Load(); got != 1 {
		t.Fatalf("partial SSE request count = %d, want exactly one (no retries)", got)
	}

	// A partial patch from a *cancelled predecessor* must be recovered if
	// the replacement request fails without patching any DOM of its own.
	if err := browser.evalInto(ctx, session, `performance.timeOrigin`, &beforeReload); err != nil {
		t.Fatal(err)
	}
	run(`(() => {
		const form = document.querySelector('[data-dsx-navigate]');
		form.querySelector('[name=q]').value = 'partial-hold';
		form.requestSubmit();
	})()`)
	wait(`document.querySelector("#activity-results")?.textContent.includes("DIRTY-FROM-ABORTED-GET")`)
	run(`(() => {
		const form = document.querySelector('[data-dsx-navigate]');
		form.querySelector('[name=q]').value = 'offline';
		form.requestSubmit();
	})()`)
	wait(fmt.Sprintf(`performance.timeOrigin !== %s &&
		location.pathname + location.search === "/activities?q=ship" &&
		document.querySelector("#activity-results")?.textContent.includes("Ship the board") &&
		document.querySelector("#activity-count")?.textContent === "1 activity"`, strconv.FormatFloat(beforeReload, 'g', -1, 64)))

	// A named native submitter must still work while an enhanced request
	// is active. The prior Datastar transport listener must be gone before
	// requestSubmit is replayed.
	run(`(() => {
		const form = document.querySelector('[data-dsx-navigate]');
		form.querySelector('[name=q]').value = 'hold-native';
		form.requestSubmit();
	})()`)
	select {
	case <-nativeEntered:
	case <-ctx.Done():
		t.Fatal("native-fallback setup request never reached the server")
	}
	run(`(() => {
		const form = document.querySelector('[data-dsx-navigate]');
		const button = document.createElement("button");
		button.type = "submit";
		button.name = "native";
		button.value = "yes";
		button.setAttribute("formmethod", "get");
		form.append(button);
		form.querySelector('[name=q]').value = 'ship';
		form.requestSubmit(button);
	})()`)
	wait(`location.pathname === "/activities" &&
		new URL(location.href).searchParams.get("native") === "yes" &&
		new URL(location.href).searchParams.get("q") === "ship" &&
		document.querySelector("#activity-count")?.textContent === "1 activity" &&
		document.querySelector('[data-dsx-navigate]')?.dataset.dsxNavigateActive === "true"`)
}
