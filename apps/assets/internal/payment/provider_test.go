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
	"net/url"
	"strings"
	"testing"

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
