package payment

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"lucky/apps/assets/internal/config"
)

// wechatDefaultAPIBase 是微信支付商户平台默认 API 域名。
const wechatDefaultAPIBase = "https://api.mch.weixin.qq.com"

type WechatProvider struct {
	cfg  config.WechatConfig
	mock bool
}

func (p *WechatProvider) Name() string { return "wechat" }

func (p *WechatProvider) Create(ctx context.Context, in CreateInput) (*CreateResult, error) {
	if p.mock {
		prepayID := "mock-prepay-" + in.RequestID
		ts := strconv.FormatInt(time.Now().Unix(), 10)
		nonce := "mock-nonce"
		payParams := map[string]string{
			"timeStamp": ts,
			"nonceStr":  nonce,
			"package":   "prepay_id=" + prepayID,
			"signType":  "RSA",
			"paySign":   "mock-sign",
		}
		return &CreateResult{
			ProviderOrderID: "mock-wechat-" + in.RequestID,
			PayURL:          fmt.Sprintf("https://pay.lucky.local/wechat/%s", in.RequestID),
			PayParams:       payParams,
		}, nil
	}
	if p.cfg.AppId == "" || p.cfg.MchId == "" || p.cfg.PrivateKey == "" || p.cfg.SerialNo == "" {
		return nil, fmt.Errorf("%w: wechat app_id/mch_id/private_key/serial_no not configured", ErrNotImplemented)
	}

	body := map[string]any{
		"appid":        p.cfg.AppId,
		"mchid":        p.cfg.MchId,
		"description":  truncateText(in.Subject, 127),
		"out_trade_no": in.RequestID,
		"notify_url":   p.cfg.NotifyUrl,
		"amount": map[string]any{
			"total":    in.AmountFen,
			"currency": "CNY",
		},
	}
	if !in.ExpireAt.IsZero() {
		body["time_expire"] = in.ExpireAt.Format(time.RFC3339)
	}

	jsapi := strings.TrimSpace(in.OpenID) != ""
	var path string
	if jsapi {
		path = "/v3/pay/transactions/jsapi"
		body["payer"] = map[string]any{"openid": in.OpenID}
	} else {
		// 没有 openid 时走 Native 扫码，前端可把 code_url 渲染成二维码。
		path = "/v3/pay/transactions/native"
	}
	raw, err := p.do(ctx, http.MethodPost, path, body)
	if err != nil {
		return nil, err
	}

	if !jsapi {
		var native struct {
			CodeURL string `json:"code_url"`
		}
		if err := json.Unmarshal(raw, &native); err != nil {
			return nil, fmt.Errorf("decode wechat native: %w", err)
		}
		if native.CodeURL == "" {
			return nil, fmt.Errorf("wechat native returned empty code_url")
		}
		return &CreateResult{ProviderOrderID: in.RequestID, PayURL: native.CodeURL}, nil
	}

	var prepay struct {
		PrepayID string `json:"prepay_id"`
	}
	if err := json.Unmarshal(raw, &prepay); err != nil {
		return nil, fmt.Errorf("decode wechat jsapi: %w", err)
	}
	if prepay.PrepayID == "" {
		return nil, fmt.Errorf("wechat jsapi returned empty prepay_id")
	}
	payParams, err := p.jsapiPayParams(prepay.PrepayID)
	if err != nil {
		return nil, err
	}
	return &CreateResult{
		ProviderOrderID: in.RequestID,
		PayParams:       payParams,
	}, nil
}

func (p *WechatProvider) Query(ctx context.Context, in QueryInput) (*QueryResult, error) {
	if p.mock {
		return &QueryResult{}, nil
	}
	if p.cfg.MchId == "" {
		return nil, fmt.Errorf("%w: wechat mch_id not configured", ErrNotImplemented)
	}
	path := "/v3/pay/transactions/out-trade-no/" + url.PathEscape(in.RequestID) + "?mchid=" + url.QueryEscape(p.cfg.MchId)
	raw, err := p.do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	var result struct {
		TradeState    string `json:"trade_state"`
		TransactionID string `json:"transaction_id"`
		Amount        struct {
			Total int64 `json:"total"`
		} `json:"amount"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("decode wechat query: %w", err)
	}
	return &QueryResult{
		Paid:       result.TradeState == "SUCCESS",
		AmountFen:  result.Amount.Total,
		ProviderID: result.TransactionID,
	}, nil
}

func (p *WechatProvider) VerifyCallback(_ context.Context, in CallbackInput) (*CallbackEvent, error) {
	headers := in.Headers
	if p.mock {
		return &CallbackEvent{
			PaymentID: in.PaymentID, RequestID: in.RequestID,
			ProviderEventID: in.ProviderEventID, Paid: true,
		}, nil
	}
	if p.cfg.PlatformPublicKey == "" {
		return nil, fmt.Errorf("%w: wechat platform public key not configured", ErrNotImplemented)
	}
	timestamp := headerValue(headers, "Wechatpay-Timestamp")
	nonce := headerValue(headers, "Wechatpay-Nonce")
	signature := headerValue(headers, "Wechatpay-Signature")
	serial := headerValue(headers, "Wechatpay-Serial")
	if timestamp == "" || nonce == "" || signature == "" {
		return nil, fmt.Errorf("wechat callback missing signature headers")
	}
	if p.cfg.PlatformSerialNo != "" && serial != "" && serial != p.cfg.PlatformSerialNo {
		return nil, fmt.Errorf("wechat callback serial mismatch")
	}
	content := timestamp + "\n" + nonce + "\n" + in.Payload + "\n"
	if err := rsaVerifySHA256(content, signature, p.cfg.PlatformPublicKey); err != nil {
		return nil, fmt.Errorf("wechat callback signature invalid: %w", err)
	}

	var envelope struct {
		ID        string `json:"id"`
		EventType string `json:"event_type"`
		Resource  struct {
			Algorithm      string `json:"algorithm"`
			Ciphertext     string `json:"ciphertext"`
			Nonce          string `json:"nonce"`
			AssociatedData string `json:"associated_data"`
		} `json:"resource"`
	}
	if err := json.Unmarshal([]byte(in.Payload), &envelope); err != nil {
		return nil, fmt.Errorf("decode wechat callback: %w", err)
	}
	plain, err := p.decryptResource(envelope.Resource.Algorithm, envelope.Resource.Ciphertext,
		envelope.Resource.Nonce, envelope.Resource.AssociatedData)
	if err != nil {
		return nil, err
	}
	var resource struct {
		OutTradeNo    string `json:"out_trade_no"`
		TransactionID string `json:"transaction_id"`
		TradeState    string `json:"trade_state"`
		AppID         string `json:"appid"`
		MchID         string `json:"mchid"`
		Amount        struct {
			Total int64 `json:"total"`
		} `json:"amount"`
	}
	if err := json.Unmarshal(plain, &resource); err != nil {
		return nil, fmt.Errorf("decode wechat resource: %w", err)
	}
	if p.cfg.AppId != "" && resource.AppID != "" && resource.AppID != p.cfg.AppId {
		return nil, fmt.Errorf("wechat callback appid mismatch")
	}
	if p.cfg.MchId != "" && resource.MchID != "" && resource.MchID != p.cfg.MchId {
		return nil, fmt.Errorf("wechat callback mchid mismatch")
	}
	return &CallbackEvent{
		PaymentID:       firstNonEmpty(resource.TransactionID, in.PaymentID),
		RequestID:       firstNonEmpty(resource.OutTradeNo, in.RequestID),
		ProviderEventID: firstNonEmpty(envelope.ID, in.ProviderEventID),
		AmountFen:       resource.Amount.Total,
		Paid:            envelope.EventType == "TRANSACTION.SUCCESS" && resource.TradeState == "SUCCESS",
	}, nil
}

func (p *WechatProvider) Refund(ctx context.Context, in RefundInput) (*RefundResult, error) {
	if p.mock {
		return &RefundResult{ProviderRefundID: "mock-refund-" + in.RequestID}, nil
	}
	original, err := p.Query(ctx, QueryInput{RequestID: in.PaymentID})
	if err != nil {
		return nil, fmt.Errorf("query wechat payment before refund: %w", err)
	}
	total := original.AmountFen
	if total <= 0 {
		total = in.AmountFen
	}
	body := map[string]any{
		"out_trade_no":  in.PaymentID,
		"out_refund_no": in.RequestID,
		"reason":        truncateText(in.Reason, 80),
		"amount": map[string]any{
			"refund":   in.AmountFen,
			"total":    total,
			"currency": "CNY",
		},
	}
	raw, err := p.do(ctx, http.MethodPost, "/v3/refund/domestic/refunds", body)
	if err != nil {
		return nil, err
	}
	var result struct {
		RefundID string `json:"refund_id"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("decode wechat refund: %w", err)
	}
	return &RefundResult{ProviderRefundID: firstNonEmpty(result.RefundID, in.RequestID)}, nil
}

func (p *WechatProvider) jsapiPayParams(prepayID string) (map[string]string, error) {
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	nonce := randomNonce()
	pkg := "prepay_id=" + prepayID
	content := p.cfg.AppId + "\n" + timestamp + "\n" + nonce + "\n" + pkg + "\n"
	signature, err := rsaSignSHA256(content, p.cfg.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("sign wechat jsapi params: %w", err)
	}
	return map[string]string{
		"timeStamp": timestamp,
		"nonceStr":  nonce,
		"package":   pkg,
		"signType":  "RSA",
		"paySign":   signature,
	}, nil
}

func (p *WechatProvider) decryptResource(algorithm, ciphertext, nonce, associatedData string) ([]byte, error) {
	if algorithm != "" && algorithm != "AEAD_AES_256_GCM" {
		return nil, fmt.Errorf("unsupported wechat resource algorithm %q", algorithm)
	}
	key := []byte(p.cfg.ApiV3Key)
	if len(key) != 32 {
		return nil, fmt.Errorf("wechat api_v3_key must be 32 bytes")
	}
	raw, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return nil, fmt.Errorf("decode wechat ciphertext: %w", err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(nonce) != gcm.NonceSize() {
		return nil, fmt.Errorf("invalid wechat nonce length %d", len(nonce))
	}
	plain, err := gcm.Open(nil, []byte(nonce), raw, []byte(associatedData))
	if err != nil {
		return nil, fmt.Errorf("decrypt wechat resource: %w", err)
	}
	return plain, nil
}

func (p *WechatProvider) do(ctx context.Context, method, path string, body any) ([]byte, error) {
	var payload []byte
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		payload = raw
	}
	apiBase := strings.TrimSpace(p.cfg.ApiBase)
	if apiBase == "" {
		apiBase = wechatDefaultAPIBase
	}
	requestURL := strings.TrimRight(apiBase, "/") + path
	req, err := http.NewRequestWithContext(ctx, method, requestURL, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	if err := p.authorize(req, method, requestURL, payload); err != nil {
		return nil, err
	}
	resp, err := paymentHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call wechat %s: %w", path, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if p.cfg.PlatformPublicKey != "" {
		timestamp := resp.Header.Get("Wechatpay-Timestamp")
		nonce := resp.Header.Get("Wechatpay-Nonce")
		signature := resp.Header.Get("Wechatpay-Signature")
		if timestamp != "" && nonce != "" && signature != "" {
			content := timestamp + "\n" + nonce + "\n" + string(raw) + "\n"
			if err := rsaVerifySHA256(content, signature, p.cfg.PlatformPublicKey); err != nil {
				return nil, fmt.Errorf("wechat response signature invalid: %w", err)
			}
		}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("wechat %s http %d: %s", path, resp.StatusCode, string(raw))
	}
	return raw, nil
}

func (p *WechatProvider) authorize(req *http.Request, method, requestURL string, body []byte) error {
	parsed, err := url.Parse(requestURL)
	if err != nil {
		return err
	}
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	nonce := randomNonce()
	message := method + "\n" + parsed.RequestURI() + "\n" + timestamp + "\n" + nonce + "\n" + string(body) + "\n"
	signature, err := rsaSignSHA256(message, p.cfg.PrivateKey)
	if err != nil {
		return fmt.Errorf("sign wechat request: %w", err)
	}
	req.Header.Set("Authorization", fmt.Sprintf(
		`WECHATPAY2-SHA256-RSA2048 mchid="%s",nonce_str="%s",signature="%s",timestamp="%s",serial_no="%s"`,
		p.cfg.MchId, nonce, signature, timestamp, p.cfg.SerialNo))
	return nil
}

func headerValue(headers map[string]string, key string) string {
	for k, v := range headers {
		if strings.EqualFold(k, key) {
			return v
		}
	}
	return ""
}

func randomNonce() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 10)
	}
	return hex.EncodeToString(buf)
}
