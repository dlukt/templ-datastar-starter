//go:build e2e

package e2e

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dlukt/templ-datastar-starter/internal/datastar"
)

func TestProductionBinary(t *testing.T) {
	bin := filepath.Join(moduleRoot(t), "bin", "server")
	if _, err := os.Stat(bin); err != nil {
		t.Fatalf("missing %s (run make build): %v", bin, err)
	}

	cmd := exec.Command(bin)
	cmd.Env = append(os.Environ(),
		"ADDR=127.0.0.1:0",
		"BASE_URL=http://127.0.0.1:8080",
	)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
	})

	addr := waitForListen(t, stdout, stderr)
	client := &http.Client{Timeout: 5 * time.Second}
	base := "http://" + addr

	health, err := client.Get(base + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer health.Body.Close()
	if health.StatusCode != http.StatusOK {
		t.Fatalf("healthz status = %d", health.StatusCode)
	}
	healthBody, err := io.ReadAll(health.Body)
	if err != nil {
		t.Fatal(err)
	}
	if string(healthBody) != "ok\n" {
		t.Fatalf("healthz body = %q", healthBody)
	}

	home, err := client.Get(base + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer home.Body.Close()
	homeBody, err := io.ReadAll(home.Body)
	if err != nil {
		t.Fatal(err)
	}
	html := string(homeBody)
	if home.StatusCode != http.StatusOK || !strings.Contains(html, "<h1>templ + Datastar starter</h1>") || !strings.Contains(html, `id="component-gallery"`) {
		t.Fatalf("home status=%d body=%s", home.StatusCode, html)
	}
	if !strings.Contains(html, `href="http://127.0.0.1:8080/"`) {
		t.Fatal("binary did not emit the configured canonical URL")
	}
	if strings.Contains(strings.ToLower(html), "unpkg.com") || strings.Contains(html, "jsdelivr") {
		t.Fatalf("binary HTML references a CDN: %s", html)
	}
	csp := home.Header.Get("Content-Security-Policy")
	if !strings.Contains(csp, "script-src 'self' 'nonce-") ||
		strings.Contains(csp, "unsafe-eval") || strings.Contains(csp, "unsafe-inline") {
		t.Fatalf("binary must serve Core under strict nonce CSP: %q", csp)
	}

	activities, err := client.Get(base + "/activities")
	if err != nil {
		t.Fatal(err)
	}
	defer activities.Body.Close()
	activitiesBody, err := io.ReadAll(activities.Body)
	if err != nil {
		t.Fatal(err)
	}
	list := string(activitiesBody)
	if activities.StatusCode != http.StatusOK || !strings.Contains(list, "Ship the board") || !strings.Contains(list, `href="/activities/act-006"`) {
		t.Fatalf("activities status=%d body=%s", activities.StatusCode, list)
	}
	detail, err := client.Get(base + "/activities/act-006")
	if err != nil {
		t.Fatal(err)
	}
	defer detail.Body.Close()
	detailBody, err := io.ReadAll(detail.Body)
	if err != nil {
		t.Fatal(err)
	}
	if detail.StatusCode != http.StatusOK || !strings.Contains(string(detailBody), "<title>Ship the board — Activities</title>") {
		t.Fatalf("detail status=%d body=%s", detail.StatusCode, detailBody)
	}

	for _, path := range []string{"/assets/css/tokens.css", "/assets/css/app.css", "/assets/css/ui.css", "/assets/js/app.js", "/assets/js/datastar.js", "/assets/js/extensions/query.js", "/assets/js/extensions/navigate.js", "/assets/js/extensions/persist.js", "/assets/js/extensions/media.js", "/assets/js/extensions/intersect.js", "/assets/js/extensions/scroll.js", "/assets/js/extensions/debounce.js", "/assets/js/extensions/clipboard.js", "/assets/js/extensions/resize.js"} {
		res, err := client.Get(base + path)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != http.StatusOK || len(body) == 0 {
			t.Fatalf("%s status=%d len=%d", path, res.StatusCode, len(body))
		}
		if !strings.Contains(html, path) {
			t.Fatalf("home HTML does not reference %s", path)
		}
		if path == "/assets/js/datastar.js" {
			sum := sha256.Sum256(body)
			if got := hex.EncodeToString(sum[:]); got != datastar.ClientBundleSHA256 {
				t.Fatalf("binary Core checksum = %s, want pinned %s", got, datastar.ClientBundleSHA256)
			}
		}
	}
	const marker = `src="/assets/js/shadcn-templ-`
	start := strings.Index(html, marker)
	if start < 0 {
		t.Fatal("binary HTML does not reference the behavior script")
	}
	rest := html[start+len(`src="`):]
	end := strings.Index(rest, `"`)
	script, err := client.Get(base + rest[:end])
	if err != nil {
		t.Fatal(err)
	}
	scriptBody, err := io.ReadAll(script.Body)
	script.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if script.StatusCode != http.StatusOK || len(scriptBody) == 0 {
		t.Fatalf("behavior script status=%d len=%d", script.StatusCode, len(scriptBody))
	}
}

func waitForListen(t *testing.T, stdout io.Reader, stderr io.Reader) string {
	t.Helper()
	errCh := make(chan string, 1)
	go func() {
		b, _ := io.ReadAll(stderr)
		if len(b) > 0 {
			errCh <- string(b)
		}
	}()
	type result struct {
		addr string
		err  error
	}
	ch := make(chan result, 1)
	go func() {
		sc := bufio.NewScanner(stdout)
		for sc.Scan() {
			line := sc.Text()
			if strings.HasPrefix(line, "listening on ") {
				ch <- result{addr: strings.TrimPrefix(line, "listening on ")}
				return
			}
		}
		ch <- result{err: sc.Err()}
	}()
	select {
	case res := <-ch:
		if res.err != nil || res.addr == "" {
			t.Fatalf("server did not report a listen address: %v", res.err)
		}
		return res.addr
	case <-time.After(10 * time.Second):
		select {
		case msg := <-errCh:
			t.Fatalf("timed out waiting for listen; stderr: %s", msg)
		default:
			t.Fatal("timed out waiting for listen")
		}
	}
	return ""
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}
