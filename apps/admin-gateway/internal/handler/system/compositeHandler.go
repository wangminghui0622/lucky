package system

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/zeromicro/go-zero/rest/httpx"
	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
)

type compositeUploadReq struct {
	Urls      []string `json:"urls"`
	ObjectKey string   `json:"objectKey"`
}

type compositeFetchResult struct {
	img image.Image
	err error
}

func fetchCompositeImage(ctx context.Context, client *http.Client, index int, rawURL string) (image.Image, error) {
	trimmed := strings.TrimSpace(rawURL)
	parsed, err := url.Parse(trimmed)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, fmt.Errorf("invalid image url %d", index+1)
	}
	var data []byte
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		req, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, trimmed, nil)
		if reqErr != nil {
			lastErr = reqErr
			break
		}
		resp, respErr := client.Do(req)
		if respErr != nil {
			lastErr = fmt.Errorf("failed to fetch image %d: %w", index+1, respErr)
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK || readErr != nil {
			lastErr = fmt.Errorf("failed to download image %d: status=%d err=%v", index+1, resp.StatusCode, readErr)
			continue
		}
		data = body
		lastErr = nil
		break
	}
	if lastErr != nil {
		return nil, lastErr
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("unsupported image format %d: %w", index+1, err)
	}
	return img, nil
}

func buildCompositePNG(ctx context.Context, rawURLs []string) ([]byte, error) {
	const size = 600
	const cell = size / 3
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			out.SetRGBA(x, y, color.RGBA{255, 255, 255, 255})
		}
	}
	client := &http.Client{Timeout: 20 * time.Second, Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, DisableKeepAlives: true}}
	results := make([]compositeFetchResult, len(rawURLs))
	var wg sync.WaitGroup
	for index, raw := range rawURLs {
		index, raw := index, raw
		wg.Add(1)
		go func() {
			defer wg.Done()
			img, err := fetchCompositeImage(ctx, client, index, raw)
			results[index] = compositeFetchResult{img: img, err: err}
		}()
	}
	wg.Wait()
	for index, result := range results {
		if result.err != nil {
			return nil, result.err
		}
		img := result.img
		bounds := img.Bounds()
		width, height := bounds.Dx(), bounds.Dy()
		if width <= 0 || height <= 0 {
			return nil, fmt.Errorf("invalid image size %d", index+1)
		}
		scale := float64(cell) / float64(width)
		if candidate := float64(cell) / float64(height); candidate > scale {
			scale = candidate
		}
		offsetX := (float64(width)*scale - float64(cell)) / 2
		offsetY := (float64(height)*scale - float64(cell)) / 2
		col, row := index%3, index/3
		for dy := 0; dy < cell; dy++ {
			for dx := 0; dx < cell; dx++ {
				sx := int((float64(dx) + offsetX) / scale)
				sy := int((float64(dy) + offsetY) / scale)
				if sx < 0 {
					sx = 0
				}
				if sy < 0 {
					sy = 0
				}
				if sx >= width {
					sx = width - 1
				}
				if sy >= height {
					sy = height - 1
				}
				out.Set(col*cell+dx, row*cell+dy, img.At(bounds.Min.X+sx, bounds.Min.Y+sy))
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, out); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func UploadCompositeHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req compositeUploadReq
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			httpx.ErrorCtx(r.Context(), w, fmt.Errorf("invalid composite request"))
			return
		}
		if len(req.Urls) != 9 {
			httpx.ErrorCtx(r.Context(), w, fmt.Errorf("9 image urls required"))
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
		defer cancel()
		data, err := buildCompositePNG(ctx, req.Urls)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		key := strings.TrimSpace(req.ObjectKey)
		if key != "" {
			if strings.Contains(key, "..") || strings.Contains(key, "\\") || !strings.HasPrefix(key, "gacha/") {
				httpx.ErrorCtx(r.Context(), w, fmt.Errorf("invalid object key"))
				return
			}
		}
		if svcCtx.ObjectStorage != nil && svcCtx.ObjectStorage.Enabled() {
			if key == "" {
				key = svcCtx.ObjectStorage.ObjectKey("composite.png", "gacha/match")
			}
			publicURL, err := svcCtx.ObjectStorage.Upload(ctx, key, data, "image/png")
			if err != nil {
				httpx.ErrorCtx(r.Context(), w, err)
				return
			}
			httpx.OkJsonCtx(r.Context(), w, types.UploadFileResp{ObjectKey: key, Url: publicURL, Size: int64(len(data))})
			return
		}
		name, err := randomUploadName()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		name += ".png"
		dir := svcCtx.Config.Upload.Dir
		if dir == "" {
			dir = "./uploads"
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, types.UploadFileResp{
			ObjectKey: name, Url: "/console/v2/api/uploads/" + name, Size: int64(len(data)),
		})
	}
}
