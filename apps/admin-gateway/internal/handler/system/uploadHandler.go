package system

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/zeromicro/go-zero/rest/httpx"
	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
)

func UploadFileHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(svcCtx.Config.Upload.MaxBytes); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		defer file.Close()
		ext := strings.ToLower(filepath.Ext(header.Filename))
		if !allowedUploadExt(ext) {
			httpx.ErrorCtx(r.Context(), w, fmt.Errorf("不支持的文件类型"))
			return
		}
		name, err := randomUploadName()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		name += ext
		dir := svcCtx.Config.Upload.Dir
		if err := os.MkdirAll(dir, 0o755); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		target := filepath.Join(dir, name)
		dst, err := os.Create(target)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		size, copyErr := io.Copy(dst, file)
		closeErr := dst.Close()
		if copyErr != nil {
			_ = os.Remove(target)
			httpx.ErrorCtx(r.Context(), w, copyErr)
			return
		}
		if closeErr != nil {
			httpx.ErrorCtx(r.Context(), w, closeErr)
			return
		}
		prefix := strings.TrimSpace(r.FormValue("dir"))
		if prefix == "" {
			prefix = "gacha"
		}
		prefix = sanitizeUploadDir(prefix)
		httpx.OkJsonCtx(r.Context(), w, types.UploadFileResp{
			ObjectKey: prefix + "/" + name,
			Url:       "/console/v2/api/uploads/" + name,
			Size:      size,
		})
	}
}

func UploadedFileHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UploadedFileReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		name := filepath.Base(req.Name)
		if name == "" || name == "." || name == ".." {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(svcCtx.Config.Upload.Dir, name))
	}
}

func allowedUploadExt(ext string) bool {
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp", ".gif", ".svg", ".bmp":
		return true
	default:
		return false
	}
}

func randomUploadName() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw), nil
}

func sanitizeUploadDir(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "gacha"
	}
	var builder strings.Builder
	for _, char := range value {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') || char == '-' || char == '_' || char == '/' {
			builder.WriteRune(char)
		}
	}
	if builder.Len() == 0 {
		return "gacha"
	}
	return strings.Trim(builder.String(), "/")
}
