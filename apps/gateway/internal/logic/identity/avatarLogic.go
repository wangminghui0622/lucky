package identity

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	avatarMaxBytes    = int64(5 << 20)
	avatarServingPath = "/gacha/api/v1/uploads/avatars/"
)

func AvatarUploadDir() string {
	dir := strings.TrimSpace(os.Getenv("INTERFACE_UPLOAD_DIR"))
	if dir == "" {
		dir = strings.TrimSpace(os.Getenv("CONSOLE_UPLOAD_DIR"))
	}
	if dir == "" {
		dir = "./uploads"
	}
	return filepath.Join(dir, "avatars")
}

func detectAvatarImage(data []byte) (ext, contentType string, ok bool) {
	if len(data) == 0 {
		return "", "", false
	}
	detected := http.DetectContentType(data)
	isWebP := len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WEBP"
	switch {
	case detected == "image/jpeg":
		ext, contentType = ".jpg", "image/jpeg"
	case detected == "image/png":
		ext, contentType = ".png", "image/png"
	case detected == "image/gif":
		ext, contentType = ".gif", "image/gif"
	case isWebP || detected == "image/webp":
		if !isWebP {
			return "", "", false
		}
		ext, contentType = ".webp", "image/webp"
	default:
		return "", "", false
	}
	if contentType != "image/webp" {
		config, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || config.Width <= 0 || config.Height <= 0 || config.Width > 8192 || config.Height > 8192 {
			return "", "", false
		}
	}
	return ext, contentType, true
}

func uploadAvatarBytes(ctx context.Context, svcCtx *svc.ServiceContext, userID int64, ext, contentType string, data []byte) (string, error) {
	if svcCtx.ObjectStorage != nil && svcCtx.ObjectStorage.Enabled() {
		key := svcCtx.ObjectStorage.ObjectKey("avatar"+ext, "gacha")
		return svcCtx.ObjectStorage.Upload(ctx, key, data, contentType)
	}
	var random [12]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}
	name := hex.EncodeToString(random[:]) + ext
	root := AvatarUploadDir()
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(root, name), data, 0o644); err != nil {
		return "", err
	}
	_ = userID
	localPath := avatarServingPath + name
	if base := strings.TrimRight(strings.TrimSpace(os.Getenv("INTERFACE_PUBLIC_BASE_URL")), "/"); base != "" {
		return base + localPath, nil
	}
	return localPath, nil
}

type AvatarLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAvatarLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AvatarLogic {
	return &AvatarLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *AvatarLogic) Upload(file io.Reader, size int64) (*types.UserProfile, error) {
	if size > avatarMaxBytes {
		return nil, status.Error(codes.InvalidArgument, "avatar too large")
	}
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(file, avatarMaxBytes+1))
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "read avatar failed")
	}
	if int64(len(data)) > avatarMaxBytes {
		return nil, status.Error(codes.InvalidArgument, "avatar too large")
	}
	ext, contentType, ok := detectAvatarImage(data)
	if !ok {
		return nil, status.Error(codes.InvalidArgument, "unsupported avatar image")
	}
	avatarURL, err := uploadAvatarBytes(l.ctx, l.svcCtx, userID, ext, contentType, data)
	if err != nil {
		return nil, status.Error(codes.Unavailable, "avatar upload failed")
	}
	return NewProfileLogic(l.ctx, l.svcCtx).UpdateAvatar(avatarURL)
}

func validateAvatarName(name string) bool {
	if name == "" || name == "." || name == ".." || name != filepath.Base(name) || strings.ContainsAny(name, `/\`) {
		return false
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg", ".png", ".webp", ".gif":
		return true
	default:
		return false
	}
}

func OpenAvatarFile(name string) (string, error) {
	if !validateAvatarName(name) {
		return "", errors.New("avatar not found")
	}
	target := filepath.Join(AvatarUploadDir(), name)
	info, err := os.Stat(target)
	if err != nil || info.IsDir() {
		return "", errors.New("avatar not found")
	}
	return target, nil
}
