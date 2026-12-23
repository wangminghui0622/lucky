package logic

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"lucky/apps/integration/integration"
	"lucky/apps/integration/internal/svc"
)

var (
	errWeChatNotConfigured = errors.New("wechat integration is not configured")
	errWeChatInvalid       = errors.New("invalid wechat request")
	errWeChatAPI           = errors.New("wechat api error")
)

var wechatHTTPClient = &http.Client{Timeout: 10 * time.Second}

const wechatMiniTokenKey = "lucky:integration:wechat:mini:access_token"

func normalizeWeChatBase(raw, fallback string) string {
	raw = strings.TrimRight(strings.TrimSpace(raw), "/")
	if raw == "" {
		return fallback
	}
	return raw
}

func hashID(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "|")))
	return hex.EncodeToString(sum[:])
}

func wechatDecodeJSON(r io.Reader) (map[string]any, error) {
	raw, err := io.ReadAll(io.LimitReader(r, 1<<20))
	if err != nil {
		return nil, err
	}
	var reply map[string]any
	if err := json.Unmarshal(raw, &reply); err != nil {
		return nil, err
	}
	if code := wechatJSONInt(reply, "errcode"); code != 0 {
		return nil, fmt.Errorf("%w: errcode=%d errmsg=%s", errWeChatAPI, code, wechatJSONString(reply, "errmsg"))
	}
	return reply, nil
}

func wechatJSONString(v map[string]any, key string) string {
	raw, ok := v[key]
	if !ok || raw == nil {
		return ""
	}
	switch t := raw.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatInt(int64(t), 10)
	default:
		return fmt.Sprint(t)
	}
}

func wechatJSONInt(v map[string]any, key string) int64 {
	s := wechatJSONString(v, key)
	if s == "" {
		return 0
	}
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}

func wechatMockOpenID(scene integration.WeChatOAuthScene, code string) string {
	tag := "mini"
	if scene == integration.WeChatOAuthScene_WECHAT_OAUTH_SCENE_APP {
		tag = "app"
	}
	return "mock_wx_" + tag + "_" + hashID("wechat-openid", tag, code)[:20]
}

func wechatExchangeCode(ctx context.Context, svcCtx *svc.ServiceContext, scene integration.WeChatOAuthScene, code string) (openID, unionID, sessionKey string, err error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return "", "", "", errWeChatInvalid
	}
	if scene != integration.WeChatOAuthScene_WECHAT_OAUTH_SCENE_APP &&
		scene != integration.WeChatOAuthScene_WECHAT_OAUTH_SCENE_MINI_PROGRAM {
		return "", "", "", errWeChatInvalid
	}
	cfg := svcCtx.WeChat
	if cfg.Mock {
		openID = wechatMockOpenID(scene, code)
		return openID, openID, "mock-session-" + hashID("session", code)[:16], nil
	}
	if scene == integration.WeChatOAuthScene_WECHAT_OAUTH_SCENE_MINI_PROGRAM {
		if !cfg.MiniConfigured() {
			return "", "", "", errWeChatNotConfigured
		}
		base := normalizeWeChatBase(cfg.MiniAPIBase, "https://api.weixin.qq.com")
		values := url.Values{
			"appid": {cfg.MiniAppID}, "secret": {cfg.MiniAppSecret},
			"js_code": {code}, "grant_type": {"authorization_code"},
		}
		reply, err := wechatGetJSON(ctx, base+"/sns/jscode2session?"+values.Encode())
		if err != nil {
			return "", "", "", err
		}
		openID = wechatJSONString(reply, "openid")
		if openID == "" {
			return "", "", "", errWeChatAPI
		}
		unionID = wechatJSONString(reply, "unionid")
		if unionID == "" {
			unionID = openID
		}
		return openID, unionID, wechatJSONString(reply, "session_key"), nil
	}
	if !cfg.AppConfigured() {
		return "", "", "", errWeChatNotConfigured
	}
	base := normalizeWeChatBase(cfg.AppOAuthBase, "https://api.weixin.qq.com")
	values := url.Values{
		"appid": {cfg.AppAppID}, "secret": {cfg.AppAppSecret},
		"code": {code}, "grant_type": {"authorization_code"},
	}
	reply, err := wechatGetJSON(ctx, base+"/sns/oauth2/access_token?"+values.Encode())
	if err != nil {
		return "", "", "", err
	}
	openID = wechatJSONString(reply, "openid")
	if openID == "" {
		return "", "", "", errWeChatAPI
	}
	unionID = wechatJSONString(reply, "unionid")
	if unionID == "" {
		unionID = openID
	}
	return openID, unionID, "", nil
}

func wechatGetJSON(ctx context.Context, endpoint string) (map[string]any, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := wechatHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%w: http %d", errWeChatAPI, resp.StatusCode)
	}
	return wechatDecodeJSON(resp.Body)
}

func wechatPostJSON(ctx context.Context, endpoint string, payload any) (map[string]any, error) {
	raw, err := wechatPostRaw(ctx, endpoint, payload)
	if err != nil {
		return nil, err
	}
	var reply map[string]any
	if err := json.Unmarshal(raw, &reply); err != nil {
		return nil, err
	}
	if code := wechatJSONInt(reply, "errcode"); code != 0 {
		return nil, fmt.Errorf("%w: errcode=%d errmsg=%s", errWeChatAPI, code, wechatJSONString(reply, "errmsg"))
	}
	return reply, nil
}

func wechatPostRaw(ctx context.Context, endpoint string, payload any) ([]byte, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := wechatHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%w: http %d", errWeChatAPI, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 4<<20))
}

func wechatMiniAccessToken(ctx context.Context, svcCtx *svc.ServiceContext) (string, error) {
	cfg := svcCtx.WeChat
	if cfg.Mock {
		return "mock-mini-access-token", nil
	}
	if !cfg.MiniConfigured() {
		return "", errWeChatNotConfigured
	}
	if svcCtx.Redis != nil {
		if token, err := svcCtx.Redis.Get(ctx, wechatMiniTokenKey).Result(); err == nil && token != "" {
			return token, nil
		}
	}
	base := normalizeWeChatBase(cfg.MiniAPIBase, "https://api.weixin.qq.com")
	values := url.Values{
		"grant_type": {"client_credential"}, "appid": {cfg.MiniAppID}, "secret": {cfg.MiniAppSecret},
	}
	reply, err := wechatGetJSON(ctx, base+"/cgi-bin/token?"+values.Encode())
	if err != nil {
		return "", err
	}
	token := wechatJSONString(reply, "access_token")
	if token == "" {
		return "", errWeChatAPI
	}
	ttl := int64(7200)
	if expires := wechatJSONInt(reply, "expires_in"); expires > 60 {
		ttl = expires - 60
	}
	if svcCtx.Redis != nil {
		_ = svcCtx.Redis.Set(ctx, wechatMiniTokenKey, token, time.Duration(ttl)*time.Second).Err()
	}
	return token, nil
}

func clearWechatMiniAccessToken(ctx context.Context, svcCtx *svc.ServiceContext) {
	if svcCtx.Redis != nil {
		_ = svcCtx.Redis.Del(ctx, wechatMiniTokenKey).Err()
	}
}

func wechatMiniPhoneNumber(ctx context.Context, svcCtx *svc.ServiceContext, phoneCode string) (string, string, error) {
	phoneCode = strings.TrimSpace(phoneCode)
	if phoneCode == "" {
		return "", "", errWeChatInvalid
	}
	cfg := svcCtx.WeChat
	if cfg.Mock {
		phone := strings.TrimPrefix(phoneCode, "mock_phone:")
		phone = strings.TrimPrefix(phone, "+86")
		if len(phone) == 11 && phone[0] == '1' {
			return phone, "86", nil
		}
		sum := sha256.Sum256([]byte("wechat-phone:" + phoneCode))
		digits := strconv.FormatUint(uint64(sum[0])<<24|uint64(sum[1])<<16|uint64(sum[2])<<8|uint64(sum[3]), 10)
		for len(digits) < 8 {
			digits = "0" + digits
		}
		digits = digits[len(digits)-8:]
		return "138" + digits, "86", nil
	}
	if !cfg.MiniConfigured() {
		return "", "", errWeChatNotConfigured
	}
	base := normalizeWeChatBase(cfg.MiniAPIBase, "https://api.weixin.qq.com")
	for attempt := 0; attempt < 2; attempt++ {
		token, err := wechatMiniAccessToken(ctx, svcCtx)
		if err != nil {
			return "", "", err
		}
		raw, err := wechatPostRaw(ctx, base+"/wxa/business/getuserphonenumber?access_token="+url.QueryEscape(token), map[string]string{"code": phoneCode})
		if err != nil {
			return "", "", err
		}
		var reply map[string]any
		if err := json.Unmarshal(raw, &reply); err != nil {
			return "", "", err
		}
		if code := wechatJSONInt(reply, "errcode"); code != 0 {
			if attempt == 0 && (code == 40001 || code == 42001) {
				clearWechatMiniAccessToken(ctx, svcCtx)
				continue
			}
			return "", "", fmt.Errorf("%w: errcode=%d errmsg=%s", errWeChatAPI, code, wechatJSONString(reply, "errmsg"))
		}
		info, _ := reply["phone_info"].(map[string]any)
		if info == nil {
			return "", "", errWeChatAPI
		}
		phone := wechatJSONString(info, "purePhoneNumber")
		if phone == "" {
			phone = wechatJSONString(info, "phoneNumber")
		}
		if phone == "" {
			return "", "", errWeChatAPI
		}
		return phone, wechatJSONString(info, "countryCode"), nil
	}
	return "", "", errWeChatAPI
}

func wechatMiniQrCode(ctx context.Context, svcCtx *svc.ServiceContext, scene, page string, width uint32, checkPath bool) ([]byte, error) {
	scene = strings.TrimSpace(scene)
	if scene == "" || len(scene) > 32 {
		return nil, errWeChatInvalid
	}
	cfg := svcCtx.WeChat
	if width == 0 {
		width = 430
	}
	page = strings.TrimSpace(page)
	if page == "" {
		page = strings.TrimSpace(cfg.MiniDefaultPage)
	}
	if page == "" {
		page = "pages/index/index"
	}
	if cfg.Mock {
		return mockPNG(), nil
	}
	if !cfg.MiniConfigured() {
		return nil, errWeChatNotConfigured
	}
	token, err := wechatMiniAccessToken(ctx, svcCtx)
	if err != nil {
		return nil, err
	}
	base := normalizeWeChatBase(cfg.MiniAPIBase, "https://api.weixin.qq.com")
	raw, err := wechatPostRaw(ctx, base+"/wxa/getwxacodeunlimit?access_token="+url.QueryEscape(token), map[string]any{
		"scene": scene, "page": page, "width": width, "check_path": checkPath,
	})
	if err != nil {
		return nil, err
	}
	if len(raw) > 0 && raw[0] == '{' {
		var reply map[string]any
		if json.Unmarshal(raw, &reply) == nil {
			if msg := wechatJSONString(reply, "errmsg"); msg != "" {
				return nil, fmt.Errorf("%w: %s", errWeChatAPI, msg)
			}
		}
		return nil, errWeChatAPI
	}
	return raw, nil
}

func wechatMiniUrlLink(ctx context.Context, svcCtx *svc.ServiceContext, path, query string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", errWeChatInvalid
	}
	cfg := svcCtx.WeChat
	if cfg.Mock {
		return "https://wxaurl.cn/mock/" + hashID("wxaurl", path, query)[:20], nil
	}
	if !cfg.MiniConfigured() {
		return "", errWeChatNotConfigured
	}
	token, err := wechatMiniAccessToken(ctx, svcCtx)
	if err != nil {
		return "", err
	}
	base := normalizeWeChatBase(cfg.MiniAPIBase, "https://api.weixin.qq.com")
	reply, err := wechatPostJSON(ctx, base+"/wxa/generate_urllink?access_token="+url.QueryEscape(token), map[string]string{
		"path": path, "query": query,
	})
	if err != nil {
		return "", err
	}
	link := wechatJSONString(reply, "url_link")
	if link == "" {
		return "", errWeChatAPI
	}
	return link, nil
}

func mockPNG() []byte {
	// 1x1 transparent PNG.
	return []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, 0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
		0x89, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
		0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
		0x42, 0x60, 0x82,
	}
}
