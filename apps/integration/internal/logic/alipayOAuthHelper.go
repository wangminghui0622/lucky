package logic

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"lucky/apps/integration/integration"
	"lucky/apps/integration/internal/svc"
)

var (
	errAlipayOAuthNotConfigured = errors.New("alipay oauth is not configured")
	errAlipayOAuthInvalid       = errors.New("invalid alipay oauth request")
	errAlipayOAuthAPI           = errors.New("alipay oauth api error")
)

var alipayHTTPClient = &http.Client{Timeout: 15 * time.Second}

func alipayKeyBytes(raw string) []byte {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	if strings.Contains(raw, "-----BEGIN") {
		return []byte(raw)
	}
	compact := strings.Join(strings.Fields(raw), "")
	if decoded, err := base64.StdEncoding.DecodeString(compact); err == nil {
		return decoded
	}
	return []byte(raw)
}

func alipayRSAPrivateKey(raw string) (*rsa.PrivateKey, error) {
	data := alipayKeyBytes(raw)
	if len(data) == 0 {
		return nil, errAlipayOAuthNotConfigured
	}
	if block, _ := pem.Decode(data); block != nil {
		data = block.Bytes
	}
	if key, err := x509.ParsePKCS8PrivateKey(data); err == nil {
		if rsaKey, ok := key.(*rsa.PrivateKey); ok {
			return rsaKey, nil
		}
	}
	if key, err := x509.ParsePKCS1PrivateKey(data); err == nil {
		return key, nil
	}
	return nil, errors.New("parse alipay private key failed")
}

func alipaySignContent(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for key, value := range params {
		if key == "sign" || value == "" {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+params[key])
	}
	return strings.Join(parts, "&")
}

func alipaySign(params map[string]string, privateKey string) (string, error) {
	key, err := alipayRSAPrivateKey(privateKey)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256([]byte(alipaySignContent(params)))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(sig), nil
}

func alipayGatewayBase(cfg svc.AlipayOAuthConfig) string {
	if strings.TrimSpace(cfg.GatewayBase) != "" {
		return strings.TrimRight(strings.TrimSpace(cfg.GatewayBase), "/")
	}
	if cfg.Production {
		return "https://openapi.alipay.com/gateway.do"
	}
	return "https://openapi-sandbox.dl.alipaydev.com/gateway.do"
}

func alipayCall(ctx context.Context, cfg svc.AlipayOAuthConfig, method string, bizContent string, extra map[string]string) (map[string]any, error) {
	if !cfg.Configured() {
		return nil, errAlipayOAuthNotConfigured
	}
	params := map[string]string{
		"app_id":      cfg.AppID,
		"method":      method,
		"format":      "JSON",
		"charset":     "utf-8",
		"sign_type":   "RSA2",
		"timestamp":   time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05"),
		"version":     "1.0",
		"biz_content": bizContent,
	}
	for key, value := range extra {
		if strings.TrimSpace(value) != "" {
			params[key] = value
		}
	}
	sign, err := alipaySign(params, cfg.PrivateKey)
	if err != nil {
		return nil, err
	}
	params["sign"] = sign
	form := url.Values{}
	for key, value := range params {
		form.Set(key, value)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, alipayGatewayBase(cfg), strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded;charset=utf-8")
	resp, err := alipayHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, fmt.Errorf("%w: invalid response json", errAlipayOAuthAPI)
	}
	responseKey := strings.ReplaceAll(method, ".", "_") + "_response"
	if payload, ok := envelope[responseKey]; ok {
		var result map[string]any
		if err := json.Unmarshal(payload, &result); err != nil {
			return nil, errAlipayOAuthAPI
		}
		if code := stringField(result, "code"); code != "" && code != "10000" {
			return nil, fmt.Errorf("%w: code=%s msg=%s sub_code=%s", errAlipayOAuthAPI, code,
				stringField(result, "msg"), stringField(result, "sub_code"))
		}
		return result, nil
	}
	if payload, ok := envelope["error_response"]; ok {
		var result map[string]any
		_ = json.Unmarshal(payload, &result)
		return nil, fmt.Errorf("%w: code=%s msg=%s", errAlipayOAuthAPI,
			stringField(result, "code"), stringField(result, "msg"))
	}
	return nil, errAlipayOAuthAPI
}

func stringField(v map[string]any, key string) string {
	raw, ok := v[key]
	if !ok || raw == nil {
		return ""
	}
	if s, ok := raw.(string); ok {
		return s
	}
	return fmt.Sprint(raw)
}

func alipayExchangeToken(ctx context.Context, cfg svc.AlipayOAuthConfig, req *integration.GetAliPayOauthTokenReq) (*integration.GetAliPayOauthTokenResp, error) {
	if req == nil {
		return nil, errAlipayOAuthInvalid
	}
	biz := map[string]string{}
	switch req.GrantType {
	case integration.AliPayOAuthGrantType_ALIPAY_OAUTH_GRANT_TYPE_AUTHORIZATION_CODE:
		code := strings.TrimSpace(req.AuthCode)
		if code == "" {
			return nil, errAlipayOAuthInvalid
		}
		biz["grant_type"] = "authorization_code"
		biz["code"] = code
	case integration.AliPayOAuthGrantType_ALIPAY_OAUTH_GRANT_TYPE_REFRESH_TOKEN:
		token := strings.TrimSpace(req.RefreshToken)
		if token == "" {
			return nil, errAlipayOAuthInvalid
		}
		biz["grant_type"] = "refresh_token"
		biz["refresh_token"] = token
	default:
		return nil, errAlipayOAuthInvalid
	}
	raw, _ := json.Marshal(biz)
	result, err := alipayCall(ctx, cfg, "alipay.system.oauth.token", string(raw), nil)
	if err != nil {
		return nil, err
	}
	openID := stringField(result, "open_id")
	unionID := openID
	return &integration.GetAliPayOauthTokenResp{
		UserId: stringField(result, "user_id"), AccessToken: stringField(result, "access_token"),
		RefreshToken: stringField(result, "refresh_token"), OpenId: openID, UnionId: unionID,
	}, nil
}

func alipayUserInfo(ctx context.Context, cfg svc.AlipayOAuthConfig, accessToken string) (*integration.GetAliPayUserInfoResp, error) {
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" {
		return nil, errAlipayOAuthInvalid
	}
	result, err := alipayCall(ctx, cfg, "alipay.user.info.share", "{}", map[string]string{"auth_token": accessToken})
	if err != nil {
		return nil, err
	}
	return &integration.GetAliPayUserInfoResp{
		OpenId: stringField(result, "open_id"), Avatar: stringField(result, "avatar"), NickName: stringField(result, "nick_name"),
	}, nil
}
