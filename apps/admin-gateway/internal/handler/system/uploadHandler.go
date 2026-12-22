package system

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"mime"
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
		maxBytes := svcCtx.Config.Upload.MaxBytes
		if maxBytes <= 0 {
			maxBytes = 10 << 20
		}
		if err := r.ParseMultipartForm(maxBytes); err != nil {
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
		prefix := sanitizeUploadDir(r.FormValue("dir"))

		// 配置了 COS 时优先上传对象存储，未配置时回退本地磁盘。
		if svcCtx.ObjectStorage != nil && svcCtx.ObjectStorage.Enabled() {
			data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
			if err != nil {
				httpx.ErrorCtx(r.Context(), w, err)
				return
			}
			if int64(len(data)) > maxBytes {
				httpx.ErrorCtx(r.Context(), w, fmt.Errorf("文件大小超过限制"))
				return
			}
			contentType := strings.TrimSpace(header.Header.Get("Content-Type"))
			if contentType == "" || contentType == "application/octet-stream" {
				if byExt := mime.TypeByExtension(ext); byExt != "" {
					contentType = byExt
				} else {
					contentType = http.DetectContentType(data)
				}
			}
			key := svcCtx.ObjectStorage.ObjectKey(header.Filename, r.FormValue("dir"))
			publicURL, err := svcCtx.ObjectStorage.Upload(r.Context(), key, data, contentType)
			if err != nil {
				httpx.ErrorCtx(r.Context(), w, err)
				return
			}
			httpx.OkJsonCtx(r.Context(), w, types.UploadFileResp{
				ObjectKey: key,
				Url:       publicURL,
				Size:      int64(len(data)),
			})
			return
		}

		name, err := randomUploadName()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		name += ext
		dir := svcCtx.Config.Upload.Dir
		if dir == "" {
			dir = "./uploads"
		}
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
		size, copyErr := io.Copy(dst, io.LimitReader(file, maxBytes+1))
		closeErr := dst.Close()
		if copyErr != nil || size > maxBytes {
			_ = os.Remove(target)
			if copyErr != nil {
				httpx.ErrorCtx(r.Context(), w, copyErr)
				return
			}
			httpx.ErrorCtx(r.Context(), w, fmt.Errorf("文件大小超过限制"))
			return
		}
		if closeErr != nil {
			httpx.ErrorCtx(r.Context(), w, closeErr)
			return
		}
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
		dir := svcCtx.Config.Upload.Dir
		if dir == "" {
			dir = "./uploads"
		}
		http.ServeFile(w, r, filepath.Join(dir, name))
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
