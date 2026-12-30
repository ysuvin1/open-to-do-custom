package httpapi

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Run the actual HTTP middleware and router without opening a socket; the build sandbox
// can disable even loopback. The client's cookie jar still handles sessions normally.
type localFontTransport struct{ handler http.Handler }

func (t localFontTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()
	t.handler.ServeHTTP(w, r)
	return w.Result(), nil
}
func useFontTransport(e *env, handler ...http.Handler) *env {
	if len(handler) > 0 {
		e.handler = handler[0]
	}
	e.client.Transport = localFontTransport{e.handler}
	return e
}

func TestPrivateFontOwnerSessionOnly(t *testing.T) {
	dir := t.TempDir()
	font := []byte("OTTO-test-font")
	if err := os.WriteFile(filepath.Join(dir, "AppleSDGothicNeo-Medium.otf"), font, 0600); err != nil {
		t.Fatal(err)
	}
	e := useFontTransport(newEnvWith(t, true, func(s *Server) { s.cfg.PrivateFontDir = dir }))
	p := "/api/v1/private-font/medium"
	if r, _ := e.raw("GET", p, nil); r.StatusCode != http.StatusUnauthorized {
		t.Fatalf("anonymous: %d", r.StatusCode)
	}
	e.register("owner@example.com")
	r, body := e.raw("GET", p, nil)
	if r.StatusCode != 200 || !bytes.Equal(body, font) || r.Header.Get("Content-Type") != "font/otf" || !strings.Contains(r.Header.Get("Cache-Control"), "no-store") || r.Header.Get("CDN-Cache-Control") != "no-store" || r.Header.Get("Cross-Origin-Resource-Policy") != "same-origin" {
		t.Fatalf("owner: %d %v %q", r.StatusCode, r.Header, body)
	}
	if r, body := e.raw("HEAD", p, nil); r.StatusCode != 200 || len(body) != 0 {
		t.Fatalf("head: %d", r.StatusCode)
	}
	if r, _ := e.raw("GET", "/api/v1/private-font/unknown", nil); r.StatusCode != 404 {
		t.Fatalf("unknown: %d", r.StatusCode)
	}
	// Neither a bearer token nor a member may obtain even the fixed resource.
	token := e.token("admin")
	if r, _ := useFontTransport(e.bearerClient(), e.handler).raw("GET", p, nil, bearer(token)...); r.StatusCode != 403 {
		t.Fatalf("token: %d", r.StatusCode)
	}
	member := useFontTransport(newClientAt(e, "203.0.113.66"), e.handler)
	member.register("member@example.com")
	if r, _ := member.raw("GET", p, nil); r.StatusCode != 403 {
		t.Fatalf("member: %d", r.StatusCode)
	}
	if _, status := member.do("GET", "/api/v1/auth/status", nil); status["privateFont"] != nil {
		t.Fatal("font flag disclosed to member")
	}
	if _, status := e.do("GET", "/api/v1/auth/status", nil); status["privateFont"] != true {
		t.Fatal("owner flag missing")
	}
	// A symlink outside the restricted resource directory must not become readable.
	outside := filepath.Join(t.TempDir(), "outside.otf")
	if err := os.WriteFile(outside, font, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "AppleSDGothicNeo-Bold.otf")); err != nil {
		t.Fatal(err)
	}
	if r, _ := e.raw("GET", "/api/v1/private-font/bold", nil); r.StatusCode != 404 {
		t.Fatalf("outside symlink: %d", r.StatusCode)
	}
}

func TestPrivateFontDisabled(t *testing.T) {
	e := useFontTransport(newEnv(t, false))
	e.register("owner@example.com")
	if r, _ := e.raw("GET", "/api/v1/private-font/medium", nil); r.StatusCode != 404 {
		t.Fatalf("disabled: %d", r.StatusCode)
	}
	if _, status := e.do("GET", "/api/v1/auth/status", nil); status["privateFont"] != nil {
		t.Fatal("disabled flag should be absent")
	}
}
