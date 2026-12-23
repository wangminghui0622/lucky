package logic

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"lucky/apps/integration/integration"
	"lucky/apps/integration/internal/svc"
)

func testAlipayPrivateKeyPEM(t *testing.T) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("marshal key: %v", err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

func TestAlipayOAuthExchangeTokenAndUserInfo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		if r.Form.Get("sign") == "" || r.Form.Get("sign_type") != "RSA2" || r.Form.Get("app_id") != "2021000000000000" {
			t.Errorf("unexpected signed params: %v", r.Form)
		}
		switch r.Form.Get("method") {
		case "alipay.system.oauth.token":
			var biz map[string]string
			_ = json.Unmarshal([]byte(r.Form.Get("biz_content")), &biz)
			switch biz["grant_type"] {
			case "authorization_code":
				if biz["code"] != "auth-code-1" {
					t.Errorf("unexpected oauth code biz: %v", biz)
				}
			case "refresh_token":
				if biz["refresh_token"] != "refresh-1" {
					t.Errorf("unexpected oauth refresh biz: %v", biz)
				}
			default:
				t.Errorf("unexpected oauth biz: %v", biz)
			}
			_, _ = w.Write([]byte(`{"alipay_system_oauth_token_response":{"code":"10000","user_id":"20880001","access_token":"access-1","refresh_token":"refresh-1","open_id":"open-1"}}`))
		case "alipay.user.info.share":
			if r.Form.Get("auth_token") != "access-1" {
				t.Errorf("unexpected auth_token: %q", r.Form.Get("auth_token"))
			}
			_, _ = w.Write([]byte(`{"alipay_user_info_share_response":{"code":"10000","open_id":"open-1","avatar":"https://avatar","nick_name":"Alice"}}`))
		default:
			t.Errorf("unexpected method %q", r.Form.Get("method"))
			http.Error(w, "bad method", http.StatusBadRequest)
		}
	}))
	defer srv.Close()

	cfg := svc.AlipayOAuthConfig{
		AppID:       "2021000000000000",
		PrivateKey:  testAlipayPrivateKeyPEM(t),
		GatewayBase: srv.URL,
	}
	ctx := context.Background()
	tokenResp, err := alipayExchangeToken(ctx, cfg, &integration.GetAliPayOauthTokenReq{
		GrantType: integration.AliPayOAuthGrantType_ALIPAY_OAUTH_GRANT_TYPE_AUTHORIZATION_CODE,
		AuthCode:  "auth-code-1",
	})
	if err != nil {
		t.Fatalf("exchange token: %v", err)
	}
	if tokenResp.UserId != "20880001" || tokenResp.AccessToken != "access-1" ||
		tokenResp.RefreshToken != "refresh-1" || tokenResp.OpenId != "open-1" || tokenResp.UnionId != "open-1" {
		t.Fatalf("unexpected token response: %+v", tokenResp)
	}
	refreshResp, err := alipayExchangeToken(ctx, cfg, &integration.GetAliPayOauthTokenReq{
		GrantType:    integration.AliPayOAuthGrantType_ALIPAY_OAUTH_GRANT_TYPE_REFRESH_TOKEN,
		RefreshToken: "refresh-1",
	})
	if err != nil {
		t.Fatalf("refresh token: %v", err)
	}
	if refreshResp.AccessToken != "access-1" {
		t.Fatalf("unexpected refresh response: %+v", refreshResp)
	}
	userResp, err := alipayUserInfo(ctx, cfg, "access-1")
	if err != nil {
		t.Fatalf("user info: %v", err)
	}
	if userResp.OpenId != "open-1" || userResp.Avatar != "https://avatar" || userResp.NickName != "Alice" {
		t.Fatalf("unexpected user info: %+v", userResp)
	}
	if _, err := alipayExchangeToken(ctx, cfg, &integration.GetAliPayOauthTokenReq{
		GrantType: integration.AliPayOAuthGrantType_ALIPAY_OAUTH_GRANT_TYPE_AUTHORIZATION_CODE, AuthCode: "",
	}); err == nil || !strings.Contains(err.Error(), "invalid") {
		t.Fatalf("expected invalid request error, got %v", err)
	}
}
