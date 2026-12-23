package logic

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"

	"lucky/apps/integration/integration"
	"lucky/apps/integration/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UploadObjectLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUploadObjectLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UploadObjectLogic {
	return &UploadObjectLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func localUploadDir() string {
	for _, key := range []string{"INTERFACE_UPLOAD_DIR", "CONSOLE_UPLOAD_DIR"} {
		if dir := strings.TrimSpace(os.Getenv(key)); dir != "" {
			return dir
		}
	}
	return "./uploads"
}

func safeUploadExt(filename string) string {
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(filename)))
	if len(ext) == 0 || len(ext) > 16 {
		return ""
	}
	for _, r := range ext[1:] {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return ""
		}
	}
	return ext
}

func safeUploadDir(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "gacha"
	}
	parts := strings.Split(strings.ReplaceAll(value, "\\", "/"), "/")
	cleaned := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" || part == "." || part == ".." {
			continue
		}
		var builder strings.Builder
		for _, r := range part {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
				(r >= '0' && r <= '9') || r == '-' || r == '_' {
				builder.WriteRune(r)
			}
		}
		if builder.Len() > 0 {
			cleaned = append(cleaned, builder.String())
		}
	}
	if len(cleaned) == 0 {
		return "gacha"
	}
	return strings.Join(cleaned, "/")
}

func uploadLocalObject(dir, filename string, data []byte) (objectKey, objectURL string, err error) {
	random := make([]byte, 16)
	if _, err = rand.Read(random); err != nil {
		return "", "", err
	}
	name := hex.EncodeToString(random) + safeUploadExt(filename)
	root := localUploadDir()
	if err = os.MkdirAll(root, 0o755); err != nil {
		return "", "", err
	}
	if err = os.WriteFile(filepath.Join(root, name), data, 0o644); err != nil {
		return "", "", err
	}
	objectKey = safeUploadDir(dir) + "/" + name
	objectURL = "/console/v2/api/uploads/" + name
	if base := strings.TrimRight(strings.TrimSpace(os.Getenv("INTERFACE_PUBLIC_BASE_URL")), "/"); base != "" {
		objectURL = base + objectURL
	}
	return objectKey, objectURL, nil
}

func (l *UploadObjectLogic) UploadObject(in *integration.UploadObjectReq) (*integration.UploadObjectResp, error) {
	if in == nil || len(in.Data) == 0 {
		return nil, status.Error(codes.InvalidArgument, "file data required")
	}
	if len(in.Data) > 20<<20 {
		return nil, status.Error(codes.InvalidArgument, "file too large")
	}
	filename := strings.TrimSpace(in.Filename)
	dir := strings.TrimSpace(in.Dir)
	if l.svcCtx.Store != nil && l.svcCtx.Store.Enabled() {
		key := l.svcCtx.Store.ObjectKey(filename, dir)
		objectURL, err := l.svcCtx.Store.Upload(l.ctx, key, in.Data, strings.TrimSpace(in.ContentType))
		if err != nil {
			return nil, status.Error(codes.Unavailable, "upload object failed: "+err.Error())
		}
		return &integration.UploadObjectResp{
			ObjectKey: key, Url: objectURL, Size: int64(len(in.Data)),
		}, nil
	}
	key, objectURL, err := uploadLocalObject(dir, filename, in.Data)
	if err != nil {
		return nil, status.Error(codes.Unavailable, "upload object failed: "+err.Error())
	}
	return &integration.UploadObjectResp{
		ObjectKey: key, Url: objectURL, Size: int64(len(in.Data)),
	}, nil
}
