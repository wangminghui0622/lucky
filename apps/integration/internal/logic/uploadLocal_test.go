package logic

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUploadLocalObjectFallback(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("INTERFACE_UPLOAD_DIR", dir)
	t.Setenv("CONSOLE_UPLOAD_DIR", "")
	t.Setenv("INTERFACE_PUBLIC_BASE_URL", "")
	key, url, err := uploadLocalObject("catalog/product", "test.png", []byte("png-data"))
	if err != nil {
		t.Fatalf("upload local: %v", err)
	}
	if !strings.HasPrefix(key, "catalog/product/") || !strings.HasSuffix(key, ".png") {
		t.Fatalf("unexpected key %q", key)
	}
	if !strings.HasPrefix(url, "/console/v2/api/uploads/") {
		t.Fatalf("unexpected url %q", url)
	}
	name := filepath.Base(key)
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("read uploaded file: %v", err)
	}
	if string(data) != "png-data" {
		t.Fatalf("unexpected content %q", string(data))
	}
	if safeUploadExt("file.?exe") != "" {
		t.Fatal("unsafe extension should be rejected")
	}
	if safeUploadDir("../a/../../b") != "a/b" {
		t.Fatalf("unexpected sanitized dir %q", safeUploadDir("../a/../../b"))
	}
}
