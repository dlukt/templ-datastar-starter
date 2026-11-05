package http

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestThemeFormBrowserSubmit(t *testing.T) {
	chrome := findChrome(t)
	if chrome == "" {
		t.Skip("no Chromium found; set CHROME to cover the real form submit")
	}

	var postedOrigin string
	inner := mustHandler(t, "http://127.0.0.1:8080")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/theme" && r.Method == http.MethodPost {
			postedOrigin = r.Header.Get("Origin")
		}
		inner.ServeHTTP(w, r)
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	className, err := submitThemeInChrome(ctx, chrome, srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if postedOrigin != srv.URL {
		t.Fatalf("browser Origin = %q, want %s (Referrer-Policy must not null it)", postedOrigin, srv.URL)
	}
	if className != "dark" {
		t.Fatalf("landed class = %q, want dark", className)
	}
}

func findChrome(t *testing.T) string {
	t.Helper()
	if p := os.Getenv("CHROME"); p != "" {
		return p
	}
	for _, name := range []string{"chromium", "chromium-browser", "google-chrome"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	matches, _ := filepath.Glob(filepath.Join(home, ".cache/ms-playwright/chromium-*/chrome-linux/chrome"))
	if len(matches) == 0 {
		return ""
	}
	return matches[len(matches)-1]
}

func submitThemeInChrome(ctx context.Context, chrome, pageURL string) (string, error) {
	profile, err := os.MkdirTemp("", "theme-chrome-")
	if err != nil {
		return "", err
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
		return "", err
	}
	if err := cmd.Start(); err != nil {
		return "", err
	}
	defer func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	}()

	wsURL, err := waitDevtools(ctx, stderr)
	if err != nil {
		return "", err
	}
	browser, err := dialCDP(ctx, wsURL)
	if err != nil {
		return "", err
	}
	defer browser.Close()

	var created struct {
		TargetID string `json:"targetId"`
	}
	if err := browser.call(ctx, "Target.createTarget", map[string]any{"url": "about:blank"}, &created); err != nil {
		return "", err
	}
	var attached struct {
		SessionID string `json:"sessionId"`
	}
	if err := browser.call(ctx, "Target.attachToTarget", map[string]any{
		"targetId": created.TargetID,
		"flatten":  true,
	}, &attached); err != nil {
		return "", err
	}
	if err := browser.callSession(ctx, attached.SessionID, "Page.enable", map[string]any{}, nil); err != nil {
		return "", err
	}
	if err := browser.callSession(ctx, attached.SessionID, "Page.navigate", map[string]any{"url": pageURL}, nil); err != nil {
		return "", err
	}
	if err := browser.waitExpr(ctx, attached.SessionID, "document.querySelector('button[value=\"dark\"]') !== null"); err != nil {
		return "", err
	}
	if err := browser.eval(ctx, attached.SessionID, `document.querySelector('button[value="dark"]').click()`); err != nil {
		return "", err
	}
	if err := browser.waitExpr(ctx, attached.SessionID, "document.documentElement.className === 'dark'"); err != nil {
		return "", err
	}
	var className string
	if err := browser.evalInto(ctx, attached.SessionID, "document.documentElement.className", &className); err != nil {
		return "", err
	}
	return className, nil
}

func waitDevtools(ctx context.Context, stderr io.Reader) (string, error) {
	sc := bufio.NewScanner(stderr)
	ch := make(chan string, 1)
	go func() {
		for sc.Scan() {
			line := sc.Text()
			if i := strings.Index(line, "ws://"); i >= 0 {
				ch <- strings.TrimSpace(line[i:])
				return
			}
		}
		ch <- ""
	}()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case url := <-ch:
		if url == "" {
			return "", fmt.Errorf("chrome did not print a DevTools URL")
		}
		return url, nil
	}
}

type cdpConn struct {
	conn net.Conn
	r    *bufio.Reader
	next int
}

func dialCDP(ctx context.Context, wsURL string) (*cdpConn, error) {
	rest := strings.TrimPrefix(wsURL, "ws://")
	host, path, ok := strings.Cut(rest, "/")
	if !ok {
		return nil, fmt.Errorf("bad devtools url %s", wsURL)
	}
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", host)
	if err != nil {
		return nil, err
	}
	key := base64.StdEncoding.EncodeToString([]byte("theme-form-submit"))
	req := fmt.Sprintf("GET /%s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n", path, host, key)
	if _, err := io.WriteString(conn, req); err != nil {
		conn.Close()
		return nil, err
	}
	br := bufio.NewReader(conn)
	status, err := br.ReadString('\n')
	if err != nil {
		conn.Close()
		return nil, err
	}
	if !strings.Contains(status, "101") {
		conn.Close()
		return nil, fmt.Errorf("devtools handshake: %s", strings.TrimSpace(status))
	}
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			conn.Close()
			return nil, err
		}
		if line == "\r\n" {
			break
		}
	}
	return &cdpConn{conn: conn, r: br, next: 1}, nil
}

func (c *cdpConn) Close() error { return c.conn.Close() }

func (c *cdpConn) call(ctx context.Context, method string, params any, out any) error {
	return c.callSession(ctx, "", method, params, out)
}

func (c *cdpConn) callSession(ctx context.Context, sessionID, method string, params any, out any) error {
	id := c.next
	c.next++
	msg := map[string]any{"id": id, "method": method, "params": params}
	if sessionID != "" {
		msg["sessionId"] = sessionID
	}
	if err := c.writeJSON(msg); err != nil {
		return err
	}
	for {
		var env struct {
			ID     int             `json:"id"`
			Method string          `json:"method"`
			Result json.RawMessage `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := c.readJSON(ctx, &env); err != nil {
			return err
		}
		if env.ID != id {
			continue
		}
		if env.Error != nil {
			return fmt.Errorf("%s: %s", method, env.Error.Message)
		}
		if out != nil && len(env.Result) > 0 {
			return json.Unmarshal(env.Result, out)
		}
		return nil
	}
}

func (c *cdpConn) waitExpr(ctx context.Context, sessionID, expression string) error {
	deadline := time.Now().Add(8 * time.Second)
	if dl, ok := ctx.Deadline(); ok && dl.Before(deadline) {
		deadline = dl
	}
	var ready bool
	for {
		if err := c.evalInto(ctx, sessionID, expression, &ready); err != nil {
			return err
		}
		if ready {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("timed out waiting for %s", expression)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (c *cdpConn) eval(ctx context.Context, sessionID, expression string) error {
	var ignored json.RawMessage
	return c.evalRaw(ctx, sessionID, expression, &ignored)
}

func (c *cdpConn) evalInto(ctx context.Context, sessionID, expression string, out any) error {
	var result struct {
		Result struct {
			Value json.RawMessage `json:"value"`
		} `json:"result"`
	}
	if err := c.evalRaw(ctx, sessionID, expression, &result); err != nil {
		return err
	}
	return json.Unmarshal(result.Result.Value, out)
}

func (c *cdpConn) evalRaw(ctx context.Context, sessionID, expression string, out any) error {
	return c.callSession(ctx, sessionID, "Runtime.evaluate", map[string]any{
		"expression":    expression,
		"returnByValue": true,
	}, out)
}

func (c *cdpConn) writeJSON(v any) error {
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	mask := []byte{1, 2, 3, 4}
	frame := []byte{0x81}
	n := len(body)
	switch {
	case n < 126:
		frame = append(frame, byte(0x80|n))
	case n < 65536:
		frame = append(frame, 0x80|126, byte(n>>8), byte(n))
	default:
		return fmt.Errorf("cdp message too long")
	}
	frame = append(frame, mask...)
	for i, b := range body {
		frame = append(frame, b^mask[i%4])
	}
	_, err = c.conn.Write(frame)
	return err
}

func (c *cdpConn) readJSON(ctx context.Context, out any) error {
	_ = c.conn.SetReadDeadline(time.Now().Add(8 * time.Second))
	if dl, ok := ctx.Deadline(); ok {
		_ = c.conn.SetReadDeadline(dl)
	}
	for {
		hdr := make([]byte, 2)
		if _, err := io.ReadFull(c.r, hdr); err != nil {
			return err
		}
		opcode := hdr[0] & 0x0f
		length := int(hdr[1] & 0x7f)
		switch length {
		case 126:
			ext := make([]byte, 2)
			if _, err := io.ReadFull(c.r, ext); err != nil {
				return err
			}
			length = int(binary.BigEndian.Uint16(ext))
		case 127:
			return fmt.Errorf("cdp frame too long")
		}
		payload := make([]byte, length)
		if _, err := io.ReadFull(c.r, payload); err != nil {
			return err
		}
		if opcode == 0x8 {
			return io.EOF
		}
		if opcode == 0x9 {
			pong := []byte{0x8a, 0}
			_, _ = c.conn.Write(pong)
			continue
		}
		if opcode != 0x1 {
			continue
		}
		return json.Unmarshal(payload, out)
	}
}
