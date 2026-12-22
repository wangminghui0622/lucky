package httpcors

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMiddlewareAnswersPreflight(t *testing.T) {
	called := false
	handler := Middleware(func(w http.ResponseWriter, r *http.Request) {
		called = true
		_, _ = io.WriteString(w, "ok")
	})
	req := httptest.NewRequest(http.MethodOptions, "http://example.test/gacha/api/v1/pools", nil)
	req.Header.Set("Origin", "http://192.168.1.50:9375")
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	req.Header.Set("Access-Control-Request-Headers", "Authorization,Content-Type,X-Tenant-Id")
	rec := httptest.NewRecorder()
	handler(rec, req)
	if called {
		t.Fatal("preflight must not hit next handler")
	}
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://192.168.1.50:9375" {
		t.Fatalf("allow origin = %q", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Fatalf("allow credentials = %q", got)
	}
	if !strings.Contains(rec.Header().Get("Access-Control-Allow-Headers"), "X-Tenant-Id") {
		t.Fatalf("allow headers = %q", rec.Header().Get("Access-Control-Allow-Headers"))
	}
}

func TestMiddlewareAddsHeadersAndPassesThrough(t *testing.T) {
	handler := Middleware(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true}`)
	})
	req := httptest.NewRequest(http.MethodGet, "http://example.test/console/v2/api/pools", nil)
	req.Header.Set("Origin", "http://192.168.1.50:9374")
	rec := httptest.NewRecorder()
	handler(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != `{"ok":true}` {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://192.168.1.50:9374" {
		t.Fatalf("allow origin = %q", got)
	}
	if rec.Header().Get("Access-Control-Allow-Methods") == "" || rec.Header().Get("Access-Control-Expose-Headers") == "" {
		t.Fatal("missing CORS headers")
	}
}
