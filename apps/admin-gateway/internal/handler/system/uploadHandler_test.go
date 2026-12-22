package system

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"lucky/apps/admin-gateway/internal/config"
	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
)

type fakeStorage struct {
	url         string
	key         string
	data        []byte
	contentType string
}

func (f *fakeStorage) Enabled() bool { return true }

func (f *fakeStorage) ObjectKey(filename, dir string) string {
	if f.key != "" {
		return f.key
	}
	return strings.Trim(dir, "/") + "/" + filename
}

func (f *fakeStorage) Upload(_ context.Context, objectKey string, data []byte, contentType string) (string, error) {
	f.key = objectKey
	f.data = append([]byte(nil), data...)
	f.contentType = contentType
	return f.url, nil
}

func multipartUpload(t *testing.T, filename string, content []byte, dir string) *http.Request {
	t.Helper()
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := writer.WriteField("dir", dir); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/console/v2/api/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}

func TestUploadFileUsesObjectStorageWhenConfigured(t *testing.T) {
	dir := t.TempDir()
	storage := &fakeStorage{url: "https://cos.example.com/catalog/product/2026/12/22/a.png"}
	svcCtx := &svc.ServiceContext{
		Config:        config.Config{Upload: config.UploadConf{Dir: dir, MaxBytes: 1 << 20}},
		ObjectStorage: storage,
	}
	content := []byte("fake-png-content")
	rec := httptest.NewRecorder()
	UploadFileHandler(svcCtx)(rec, multipartUpload(t, "photo.png", content, "catalog/product"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var resp types.UploadFileResp
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.ObjectKey != "catalog/product/photo.png" || resp.Url != storage.url || resp.Size != int64(len(content)) {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if string(storage.data) != string(content) || storage.contentType != "image/png" {
		t.Fatalf("unexpected upload key=%s type=%s data=%q", storage.key, storage.contentType, storage.data)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 0 {
		t.Fatalf("local fallback should not write files when COS enabled, got %d", len(entries))
	}
}

func TestUploadFileFallsBackToLocalDisk(t *testing.T) {
	dir := t.TempDir()
	svcCtx := &svc.ServiceContext{
		Config: config.Config{Upload: config.UploadConf{Dir: dir, MaxBytes: 1 << 20}},
	}
	content := []byte("fake-png-content")
	rec := httptest.NewRecorder()
	UploadFileHandler(svcCtx)(rec, multipartUpload(t, "photo.png", content, "gacha"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var resp types.UploadFileResp
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !strings.HasPrefix(resp.Url, "/console/v2/api/uploads/") || resp.ObjectKey == "" || resp.Size != int64(len(content)) {
		t.Fatalf("unexpected local response: %+v", resp)
	}
	name := filepath.Base(resp.Url)
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("read uploaded file: %v", err)
	}
	if string(data) != string(content) {
		t.Fatalf("uploaded data=%q", data)
	}
}
