// Package cosx 封装腾讯云 COS 上传，供管理后台上传图片使用。
// 未配置或关闭时调用方应回退到本地磁盘存储。
package cosx

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"time"

	tencentcos "github.com/tencentyun/cos-go-sdk-v5"
)

var ErrNotConfigured = errors.New("cos: not configured")

// Storage 是上传处理器依赖的对象存储抽象，便于测试和本地降级。
type Storage interface {
	Enabled() bool
	ObjectKey(filename, dir string) string
	Upload(ctx context.Context, objectKey string, data []byte, contentType string) (string, error)
}

type Config struct {
	Enabled       bool
	Endpoint      string
	SecretID      string
	SecretKey     string
	PublicBaseURL string
	Dir           string
}

// ConfigFromEnv 从环境变量读取 COS 配置，与 server_v2 本地环境保持一致。
func ConfigFromEnv() Config {
	enabled := false
	raw := strings.ToLower(strings.TrimSpace(os.Getenv("COS_ENABLED")))
	switch raw {
	case "1", "true", "yes", "on":
		enabled = true
	case "":
		enabled = strings.TrimSpace(os.Getenv("COS_ENDPOINT")) != "" &&
			strings.TrimSpace(os.Getenv("COS_SECRET_ID")) != "" &&
			strings.TrimSpace(os.Getenv("COS_SECRET_KEY")) != ""
	default:
		enabled = false
	}
	return Config{
		Enabled:       enabled,
		Endpoint:      os.Getenv("COS_ENDPOINT"),
		SecretID:      os.Getenv("COS_SECRET_ID"),
		SecretKey:     os.Getenv("COS_SECRET_KEY"),
		PublicBaseURL: os.Getenv("COS_PUBLIC_BASE_URL"),
		Dir:           os.Getenv("COS_DIR"),
	}
}

type Client struct {
	cfg    Config
	client *tencentcos.Client
}

func New(cfg Config) (*Client, error) {
	enabled := cfg.Enabled &&
		strings.TrimSpace(cfg.Endpoint) != "" &&
		strings.TrimSpace(cfg.SecretID) != "" &&
		strings.TrimSpace(cfg.SecretKey) != ""
	if !enabled {
		return &Client{cfg: cfg}, nil
	}
	endpoint, err := url.Parse(strings.TrimSpace(cfg.Endpoint))
	if err != nil || endpoint.Scheme == "" || endpoint.Host == "" {
		return nil, fmt.Errorf("cos: invalid endpoint %q", cfg.Endpoint)
	}
	baseURL := &tencentcos.BaseURL{BucketURL: endpoint}
	client := tencentcos.NewClient(baseURL, &http.Client{
		Transport: &tencentcos.AuthorizationTransport{
			SecretID:  cfg.SecretID,
			SecretKey: cfg.SecretKey,
		},
	})
	return &Client{cfg: cfg, client: client}, nil
}

func (c *Client) Enabled() bool {
	return c != nil && c.client != nil
}

func (c *Client) ObjectKey(filename, dir string) string {
	dir = sanitizeDir(dir)
	if dir == "" {
		dir = sanitizeDir(c.cfg.Dir)
	}
	if dir == "" {
		dir = "gacha"
	}
	ext := strings.ToLower(path.Ext(strings.TrimSpace(filename)))
	if len(ext) > 16 {
		ext = ""
	}
	var random [8]byte
	if _, err := rand.Read(random[:]); err != nil {
		random = [8]byte{byte(time.Now().UnixNano())}
	}
	return dir + "/" + time.Now().UTC().Format("2006/01/02") + "/" + hex.EncodeToString(random[:]) + ext
}

func (c *Client) Upload(ctx context.Context, objectKey string, data []byte, contentType string) (string, error) {
	if !c.Enabled() {
		return "", ErrNotConfigured
	}
	if len(data) == 0 {
		return "", errors.New("cos: empty file")
	}
	objectKey = strings.TrimPrefix(strings.TrimSpace(objectKey), "/")
	if objectKey == "" {
		return "", errors.New("cos: empty object key")
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	opt := &tencentcos.ObjectPutOptions{
		ACLHeaderOptions: &tencentcos.ACLHeaderOptions{
			XCosACL: "public-read",
		},
		ObjectPutHeaderOptions: &tencentcos.ObjectPutHeaderOptions{
			ContentType:  contentType,
			CacheControl: "max-age=31536000",
		},
	}
	var putErr error
	for attempt := 0; attempt < 3; attempt++ {
		if _, err := c.client.Object.Put(ctx, objectKey, bytes.NewReader(data), opt); err == nil {
			putErr = nil
			break
		} else {
			putErr = err
			if !retryableUploadError(err) || attempt == 2 {
				break
			}
			delay := time.Duration(200*(1<<attempt)) * time.Millisecond
			select {
			case <-ctx.Done():
				return "", fmt.Errorf("cos: put object: %w", ctx.Err())
			case <-time.After(delay):
			}
		}
	}
	if putErr != nil {
		return "", fmt.Errorf("cos: put object: %w", putErr)
	}
	publicBase := strings.TrimRight(strings.TrimSpace(c.cfg.PublicBaseURL), "/")
	if publicBase != "" {
		return publicBase + "/" + escapePath(objectKey), nil
	}
	return strings.TrimRight(strings.TrimSpace(c.cfg.Endpoint), "/") + "/" + escapePath(objectKey), nil
}

func sanitizeDir(dir string) string {
	dir = strings.Trim(strings.TrimSpace(dir), "/")
	if dir == "" || strings.Contains(dir, "..") {
		return ""
	}
	parts := strings.Split(dir, "/")
	cleaned := make([]string, 0, len(parts))
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			cleaned = append(cleaned, part)
		}
	}
	return strings.Join(cleaned, "/")
}

func retryableUploadError(err error) bool {
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}
	var urlErr *url.Error
	return errors.As(err, &urlErr)
}

func escapePath(key string) string {
	parts := strings.Split(key, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}
