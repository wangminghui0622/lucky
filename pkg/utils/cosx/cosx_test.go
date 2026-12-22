package cosx

import (
	"context"
	"hash/crc64"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestNewDisabledWhenConfigIncomplete(t *testing.T) {
	client, err := New(Config{Enabled: true, Endpoint: "https://example.cos.ap-guangzhou.myqcloud.com"})
	if err != nil {
		t.Fatal(err)
	}
	if client.Enabled() {
		t.Fatal("client should be disabled without credentials")
	}
	if _, err := client.Upload(context.Background(), "gacha/a.png", []byte("data"), "image/png"); err != ErrNotConfigured {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestObjectKeyUsesDirAndFallsBackToConfigDir(t *testing.T) {
	client, err := New(Config{Enabled: true, Dir: "gacha"})
	if err != nil {
		t.Fatal(err)
	}
	prefix := "catalog/product/" + time.Now().UTC().Format("2006/01/02") + "/"
	key := client.ObjectKey("photo.PNG", "catalog/product")
	if !strings.HasPrefix(key, prefix) {
		t.Fatalf("key %q does not start with %q", key, prefix)
	}
	if !strings.HasSuffix(key, ".png") {
		t.Fatalf("key %q should use lowercase extension", key)
	}
	if fallback := client.ObjectKey("photo.png", "../bad"); !strings.HasPrefix(fallback, "gacha/") {
		t.Fatalf("invalid dir should fall back to config dir, got %q", fallback)
	}
	if fallback := client.ObjectKey("photo.png", ""); !strings.HasPrefix(fallback, "gacha/") {
		t.Fatalf("empty dir should fall back to config dir, got %q", fallback)
	}
}

func TestUploadPutsObjectWithPublicReadAndCacheHeaders(t *testing.T) {
	var gotMethod, gotPath, gotACL, gotType, gotCache string
	var gotBody []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotACL = r.Header.Get("x-cos-acl")
		gotType = r.Header.Get("Content-Type")
		gotCache = r.Header.Get("Cache-Control")
		gotBody, _ = io.ReadAll(r.Body)
		checksum := crc64.Update(0, crc64.MakeTable(crc64.ECMA), gotBody)
		w.Header().Set("x-cos-hash-crc64ecma", strconv.FormatUint(checksum, 10))
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client, err := New(Config{
		Enabled:       true,
		Endpoint:      server.URL,
		SecretID:      "test-secret-id",
		SecretKey:     "test-secret-key",
		PublicBaseURL: "https://cdn.example.com",
		Dir:           "gacha",
	})
	if err != nil {
		t.Fatal(err)
	}
	publicURL, err := client.Upload(context.Background(), "catalog/product/2026/12/16/a.png", []byte("image-bytes"), "image/png")
	if err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodPut {
		t.Fatalf("method=%s", gotMethod)
	}
	if gotPath != "/catalog/product/2026/12/16/a.png" {
		t.Fatalf("path=%s", gotPath)
	}
	if gotACL != "public-read" || gotType != "image/png" || gotCache != "max-age=31536000" {
		t.Fatalf("headers acl=%q type=%q cache=%q", gotACL, gotType, gotCache)
	}
	if string(gotBody) != "image-bytes" {
		t.Fatalf("body=%q", gotBody)
	}
	if publicURL != "https://cdn.example.com/catalog/product/2026/12/16/a.png" {
		t.Fatalf("publicURL=%s", publicURL)
	}
}
