package payment

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"lucky/apps/assets/internal/config"
)

func testRSAKey(t *testing.T) (*rsa.PrivateKey, string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	return key, string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
}

func testPrivatePEM(t *testing.T, key *rsa.PrivateKey) string {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

func TestAlipayCallbackVerify(t *testing.T) {
	key, publicPEM := testRSAKey(t)
	provider := &AlipayProvider{
		cfg: config.AlipayConfig{AppId: "app-test", PublicKey: publicPEM},
	}
	params := map[string]string{
		"app_id":       "app-test",
		"out_trade_no": "req-1",
		"trade_no":     "2026120322001",
		"trade_status": "TRADE_SUCCESS",
		"total_amount": "1.00",
		"notify_id":    "notify-1",
		"sign_type":    "RSA2",
		"charset":      "utf-8",
	}
	signature, err := rsaSignSHA256(alipaySignContent(params), testPrivatePEM(t, key))
	if err != nil {
		t.Fatal(err)
	}
	params["sign"] = signature

	event, err := provider.VerifyCallback(context.Background(), CallbackInput{
		Payload: url.Values{
			"app_id":       {params["app_id"]},
			"out_trade_no": {params["out_trade_no"]},
			"trade_no":     {params["trade_no"]},
			"trade_status": {params["trade_status"]},
			"total_amount": {params["total_amount"]},
			"notify_id":    {params["notify_id"]},
			"sign_type":    {params["sign_type"]},
			"charset":      {params["charset"]},
			"sign":         {params["sign"]},
		}.Encode(),
	})
	if err != nil {
		t.Fatalf("verify alipay callback: %v", err)
	}
	if !event.Paid || event.RequestID != "req-1" || event.PaymentID != "2026120322001" ||
		event.ProviderEventID != "notify-1" || event.AmountFen != 100 {
		t.Fatalf("unexpected event: %+v", event)
	}

	tampered := url.Values{
		"out_trade_no": {"req-1"},
		"trade_no":     {params["trade_no"]},
		"trade_status": {params["trade_status"]},
		"total_amount": {"9.99"},
		"sign_type":    {params["sign_type"]},
		"sign":         {params["sign"]},
	}
	if _, err := provider.VerifyCallback(context.Background(), CallbackInput{Payload: tampered.Encode()}); err == nil {
		t.Fatal("expected tampered alipay callback to fail")
	}
}

func TestWechatCallbackVerify(t *testing.T) {
	key, publicPEM := testRSAKey(t)
	const (
		apiV3Key = "0123456789abcdef0123456789abcdef"
		appID    = "wx-test"
		mchID    = "1900000001"
	)
	provider := &WechatProvider{cfg: config.WechatConfig{
		AppId: appID, MchId: mchID, ApiV3Key: apiV3Key, PlatformPublicKey: publicPEM,
	}}

	resource := map[string]any{
		"out_trade_no":   "req-2",
		"transaction_id": "420000123420261203",
		"trade_state":    "SUCCESS",
		"appid":          appID,
		"mchid":          mchID,
		"amount":         map[string]any{"total": 100},
	}
	resourceJSON, _ := json.Marshal(resource)
	nonce := "0123456789ab"
	associatedData := "transaction"
	block, err := aes.NewCipher([]byte(apiV3Key))
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	ciphertext := gcm.Seal(nil, []byte(nonce), resourceJSON, []byte(associatedData))

	envelope := map[string]any{
		"id":         "evt-2",
		"event_type": "TRANSACTION.SUCCESS",
		"resource": map[string]any{
			"algorithm":       "AEAD_AES_256_GCM",
			"ciphertext":      base64.StdEncoding.EncodeToString(ciphertext),
			"nonce":           nonce,
			"associated_data": associatedData,
		},
	}
	payload, _ := json.Marshal(envelope)
	timestamp := "1796267000"
	headerNonce := "callback-nonce"
	signature, err := rsaSignSHA256(timestamp+"\n"+headerNonce+"\n"+string(payload)+"\n", testPrivatePEM(t, key))
	if err != nil {
		t.Fatal(err)
	}

	event, err := provider.VerifyCallback(context.Background(), CallbackInput{
		Payload: string(payload),
		Headers: map[string]string{
			"Wechatpay-Timestamp": timestamp,
			"Wechatpay-Nonce":     headerNonce,
			"Wechatpay-Signature": signature,
			"Wechatpay-Serial":    "serial-1",
		},
	})
	if err != nil {
		t.Fatalf("verify wechat callback: %v", err)
	}
	if !event.Paid || event.RequestID != "req-2" || event.PaymentID != "420000123420261203" ||
		event.ProviderEventID != "evt-2" || event.AmountFen != 100 {
		t.Fatalf("unexpected event: %+v", event)
	}

	if _, err := provider.VerifyCallback(context.Background(), CallbackInput{
		Payload: string(payload) + " ",
		Headers: map[string]string{
			"Wechatpay-Timestamp": timestamp,
			"Wechatpay-Nonce":     headerNonce,
			"Wechatpay-Signature": signature,
		},
	}); err == nil {
		t.Fatal("expected tampered wechat callback to fail")
	}
}

func TestAmountConversion(t *testing.T) {
	cases := map[int64]string{0: "0.00", 1: "0.01", 100: "1.00", 12345: "123.45"}
	for fen, want := range cases {
		got := fenToYuan(fen)
		if got != want {
			t.Fatalf("fenToYuan(%d)=%s want %s", fen, got, want)
		}
		back, err := yuanToFen(got)
		if err != nil || back != fen {
			t.Fatalf("yuanToFen(%s)=%d,%v want %d", got, back, err, fen)
		}
	}
}

func TestAlipayRequestSignContent(t *testing.T) {
	params := map[string]string{
		"app_id": "app", "method": "alipay.trade.precreate", "sign_type": "RSA2",
		"biz_content": `{"out_trade_no":"r1"}`, "sign": "ignored",
	}
	got := alipayRequestSignContent(params)
	if !strings.Contains(got, "sign_type=RSA2") {
		t.Fatalf("request content should include sign_type: %s", got)
	}
	if strings.Contains(got, "sign=ignored") {
		t.Fatalf("request content should exclude sign: %s", got)
	}
	notify := alipaySignContent(params)
	if strings.Contains(notify, "sign_type=") {
		t.Fatalf("notify content should exclude sign_type: %s", notify)
	}
}

func TestAlipayWapPayURLCreate(t *testing.T) {
	key, publicPEM := testRSAKey(t)
	provider := &AlipayProvider{cfg: config.AlipayConfig{
		AppId:      "app-test",
		PrivateKey: testPrivatePEM(t, key),
		PublicKey:  publicPEM,
		Gateway:    "https://openapi.alipay.com/gateway.do",
		NotifyUrl:  "https://merchant.example.com/gacha/api/v1/payment/callback/alipay",
		ReturnUrl:  "https://merchant.example.com/#/pages/mine/index",
		QuitUrl:    "https://merchant.example.com/#/pages/recharge/index",
	}}
	result, err := provider.Create(context.Background(), CreateInput{
		RequestID: "RC202612220001",
		UserID:    7,
		AmountFen: 1234,
		Subject:   "账户充值",
		ExpireAt:  time.Now().Add(15 * time.Minute),
	})
	if err != nil {
		t.Fatalf("create alipay wap pay: %v", err)
	}
	if result.ProviderOrderID != "RC202612220001" {
		t.Fatalf("provider order id = %q", result.ProviderOrderID)
	}
	parsed, err := url.Parse(result.PayURL)
	if err != nil {
		t.Fatalf("parse pay url: %v", err)
	}
	if !strings.HasPrefix(result.PayURL, "https://openapi.alipay.com/gateway.do?") {
		t.Fatalf("unexpected gateway url: %s", result.PayURL)
	}
	q := parsed.Query()
	params := make(map[string]string, len(q))
	for k := range q {
		params[k] = q.Get(k)
	}
	if params["method"] != "alipay.trade.wap.pay" || params["app_id"] != "app-test" ||
		params["sign_type"] != "RSA2" || params["notify_url"] == "" || params["return_url"] == "" {
		t.Fatalf("unexpected wap params: %#v", params)
	}
	var biz map[string]any
	if err := json.Unmarshal([]byte(params["biz_content"]), &biz); err != nil {
		t.Fatalf("decode biz_content: %v", err)
	}
	if biz["out_trade_no"] != "RC202612220001" || biz["total_amount"] != "12.34" ||
		biz["product_code"] != "QUICK_WAP_WAY" || biz["quit_url"] == "" || biz["timeout_express"] == "" {
		t.Fatalf("unexpected biz_content: %#v", biz)
	}
	sign := params["sign"]
	if sign == "" {
		t.Fatal("missing sign")
	}
	delete(params, "sign")
	if err := rsaVerifySHA256(alipayRequestSignContent(params), sign, publicPEM); err != nil {
		t.Fatalf("verify wap url signature: %v", err)
	}

	missing := &AlipayProvider{cfg: config.AlipayConfig{AppId: "app-test"}}
	if _, err := missing.Create(context.Background(), CreateInput{RequestID: "r1", AmountFen: 100}); err == nil {
		t.Fatal("expected incomplete real alipay config to fail")
	}
}

func TestAlipayOutTradeNoNormalization(t *testing.T) {
	if got := alipayOutTradeNo("550e8400-e29b-41d4-a716-446655440000"); got != "550e8400_e29b_41d4_a716_446655440000" {
		t.Fatalf("unexpected out_trade_no: %q", got)
	}
	if got := ProviderOutTradeNo("alipay", "RC_123"); got != "RC_123" {
		t.Fatalf("valid id changed: %q", got)
	}
	if got := ProviderOutTradeNo("wechat", "req-1"); got != "req-1" {
		t.Fatalf("non-alipay provider id changed: %q", got)
	}
}

func TestAlipayRealQuery(t *testing.T) {
	key, publicPEM := testRSAKey(t)
	privatePEM := testPrivatePEM(t, key)
	var requestParams map[string]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
			return
		}
		requestParams = make(map[string]string, len(r.PostForm))
		for k := range r.PostForm {
			requestParams[k] = r.PostForm.Get(k)
		}
		rawResponse := `{"code":"10000","msg":"Success","trade_no":"2026122222001","out_trade_no":"req-query-1","trade_status":"TRADE_SUCCESS","total_amount":"9.99"}`
		signature, signErr := rsaSignSHA256(rawResponse, privatePEM)
		if signErr != nil {
			t.Errorf("sign response: %v", signErr)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"alipay_trade_query_response":%s,"sign":%q}`, rawResponse, signature)
	}))
	defer server.Close()

	provider := &AlipayProvider{cfg: config.AlipayConfig{
		AppId:      "app-test",
		PrivateKey: privatePEM,
		PublicKey:  publicPEM,
		Gateway:    server.URL,
	}}
	result, err := provider.Query(context.Background(), QueryInput{RequestID: "req-query-1"})
	if err != nil {
		t.Fatalf("query alipay: %v", err)
	}
	if !result.Paid || result.AmountFen != 999 || result.ProviderID != "2026122222001" {
		t.Fatalf("unexpected query result: %+v", result)
	}
	if requestParams["method"] != "alipay.trade.query" || requestParams["app_id"] != "app-test" {
		t.Fatalf("unexpected query request: %#v", requestParams)
	}
	sign := requestParams["sign"]
	delete(requestParams, "sign")
	if err := rsaVerifySHA256(alipayRequestSignContent(requestParams), sign, publicPEM); err != nil {
		t.Fatalf("verify query request signature: %v", err)
	}
}
