package payment

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"lucky/apps/assets/internal/config"
)

// alipayDefaultGateway 是支付宝开放平台默认网关。
const alipayDefaultGateway = "https://openapi.alipay.com/gateway.do"

type AlipayProvider struct {
	cfg  config.AlipayConfig
	mock bool
}

func (p *AlipayProvider) Name() string { return "alipay" }

func (p *AlipayProvider) Create(ctx context.Context, in CreateInput) (*CreateResult, error) {
	if p.mock {
		return &CreateResult{
			ProviderOrderID: "mock-alipay-" + in.RequestID,
			PayURL:          fmt.Sprintf("https://pay.lucky.local/alipay/%s", in.RequestID),
		}, nil
	}
	if err := p.validateRealConfig(); err != nil {
		return nil, err
	}
	outTradeNo := alipayOutTradeNo(in.RequestID)
	mode := strings.ToLower(strings.TrimSpace(p.cfg.Mode))
	if mode == "" || mode == "wap" || mode == "h5" || mode == "mweb" {
		// Mobile web / in-app browser payment: return a signed Alipay gateway
		// redirect URL. This matches the server_v2 H5 flow and works without an
		// extra pre-create round trip.
		bizMap := map[string]any{
			"out_trade_no":    outTradeNo,
			"total_amount":    fenToYuan(in.AmountFen),
			"subject":         truncateText(in.Subject, 256),
			"product_code":    "QUICK_WAP_WAY",
			"timeout_express": alipayTimeout(in.ExpireAt),
		}
		if quitURL := strings.TrimSpace(p.cfg.QuitUrl); quitURL != "" {
			bizMap["quit_url"] = quitURL
		}
		biz, err := json.Marshal(bizMap)
		if err != nil {
			return nil, err
		}
		params := p.newRequestParams("alipay.trade.wap.pay", string(biz), true)
		sign, err := rsaSignSHA256(alipayRequestSignContent(params), p.cfg.PrivateKey)
		if err != nil {
			return nil, fmt.Errorf("sign alipay wap pay url: %w", err)
		}
		params["sign"] = sign
		values := url.Values{}
		for k, v := range params {
			values.Set(k, v)
		}
		gateway := strings.TrimSpace(p.cfg.Gateway)
		if gateway == "" {
			gateway = alipayDefaultGateway
		}
		sep := "?"
		if strings.Contains(gateway, "?") {
			sep = "&"
		}
		return &CreateResult{
			ProviderOrderID: outTradeNo,
			PayURL:          gateway + sep + values.Encode(),
		}, nil
	}
	if mode != "precreate" && mode != "qr" && mode != "native" {
		return nil, fmt.Errorf("%w: unsupported alipay mode %q", ErrNotImplemented, p.cfg.Mode)
	}
	biz := map[string]any{
		"out_trade_no":    outTradeNo,
		"total_amount":    fenToYuan(in.AmountFen),
		"subject":         truncateText(in.Subject, 256),
		"timeout_express": alipayTimeout(in.ExpireAt),
	}
	raw, err := json.Marshal(biz)
	if err != nil {
		return nil, err
	}
	resp, err := p.call(ctx, "alipay.trade.precreate", string(raw))
	if err != nil {
		return nil, err
	}
	var result struct {
		QrCode string `json:"qr_code"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("decode alipay precreate: %w", err)
	}
	if result.QrCode == "" {
		return nil, fmt.Errorf("alipay precreate returned empty qr_code")
	}
	return &CreateResult{
		ProviderOrderID: outTradeNo,
		PayURL:          result.QrCode,
	}, nil
}

// ProviderOutTradeNo maps a business request id to the out_trade_no sent to
// the channel. Alipay only accepts letters, digits and underscores.
func ProviderOutTradeNo(providerName, requestID string) string {
	if strings.EqualFold(strings.TrimSpace(providerName), "alipay") {
		return alipayOutTradeNo(requestID)
	}
	return strings.TrimSpace(requestID)
}

// alipayOutTradeNo maps business request ids (for example UUIDs containing
// hyphens) to the charset accepted by Alipay out_trade_no.
func alipayOutTradeNo(requestID string) string {
	requestID = strings.TrimSpace(requestID)
	var b strings.Builder
	b.Grow(len(requestID))
	for _, r := range requestID {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	out := b.String()
	if len(out) > 64 {
		out = out[:64]
	}
	return out
}

func (p *AlipayProvider) validateRealConfig() error {
	if strings.TrimSpace(p.cfg.AppId) == "" || strings.TrimSpace(p.cfg.PrivateKey) == "" ||
		strings.TrimSpace(p.cfg.PublicKey) == "" || strings.TrimSpace(p.cfg.NotifyUrl) == "" {
		return fmt.Errorf("%w: alipay app_id/private_key/public_key/notify_url not configured", ErrNotImplemented)
	}
	return nil
}

func (p *AlipayProvider) Query(ctx context.Context, in QueryInput) (*QueryResult, error) {
	if p.mock {
		return &QueryResult{}, nil
	}
	if strings.TrimSpace(p.cfg.AppId) == "" || strings.TrimSpace(p.cfg.PrivateKey) == "" ||
		strings.TrimSpace(p.cfg.PublicKey) == "" {
		return nil, fmt.Errorf("%w: alipay app_id/private_key/public_key not configured", ErrNotImplemented)
	}
	biz, _ := json.Marshal(map[string]any{"out_trade_no": alipayOutTradeNo(in.RequestID)})
	resp, err := p.call(ctx, "alipay.trade.query", string(biz))
	if err != nil {
		return nil, err
	}
	var result struct {
		TradeStatus string `json:"trade_status"`
		TradeNo     string `json:"trade_no"`
		TotalAmount string `json:"total_amount"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("decode alipay query: %w", err)
	}
	amount, _ := yuanToFen(result.TotalAmount)
	return &QueryResult{
		Paid:       result.TradeStatus == "TRADE_SUCCESS" || result.TradeStatus == "TRADE_FINISHED",
		AmountFen:  amount,
		ProviderID: result.TradeNo,
	}, nil
}

func (p *AlipayProvider) VerifyCallback(_ context.Context, in CallbackInput) (*CallbackEvent, error) {
	if p.mock {
		return &CallbackEvent{
			PaymentID: in.PaymentID, RequestID: in.RequestID,
			ProviderEventID: in.ProviderEventID, Paid: true,
		}, nil
	}
	params, err := parseAlipayCallback(in.Payload)
	if err != nil {
		return nil, err
	}
	sign := strings.TrimSpace(params["sign"])
	if sign == "" {
		return nil, fmt.Errorf("alipay callback missing sign")
	}
	signType := strings.ToUpper(strings.TrimSpace(params["sign_type"]))
	if signType != "" && signType != "RSA2" {
		return nil, fmt.Errorf("unsupported alipay sign_type %q", signType)
	}
	if strings.TrimSpace(p.cfg.PublicKey) == "" {
		return nil, fmt.Errorf("alipay callback public key not configured")
	}
	if err := rsaVerifySHA256(alipaySignContent(params), sign, p.cfg.PublicKey); err != nil {
		return nil, fmt.Errorf("alipay callback signature invalid: %w", err)
	}
	if strings.TrimSpace(p.cfg.AppId) != "" && params["app_id"] != p.cfg.AppId {
		return nil, fmt.Errorf("alipay callback app_id mismatch")
	}
	outTradeNo := strings.TrimSpace(params["out_trade_no"])
	if outTradeNo == "" {
		return nil, fmt.Errorf("alipay callback missing out_trade_no")
	}
	amount, err := yuanToFen(params["total_amount"])
	if err != nil {
		return nil, fmt.Errorf("alipay callback invalid total_amount: %w", err)
	}
	status := params["trade_status"]
	paid := status == "TRADE_SUCCESS" || status == "TRADE_FINISHED"
	if paid && amount <= 0 {
		return nil, fmt.Errorf("alipay callback invalid paid amount")
	}
	if paid && strings.TrimSpace(params["trade_no"]) == "" {
		return nil, fmt.Errorf("alipay callback missing trade_no")
	}
	eventID := params["notify_id"]
	if eventID == "" {
		eventID = params["trade_no"]
	}
	if eventID == "" {
		eventID = outTradeNo
	}
	return &CallbackEvent{
		PaymentID:       firstNonEmpty(params["trade_no"], in.PaymentID),
		RequestID:       outTradeNo,
		ProviderEventID: firstNonEmpty(eventID, in.ProviderEventID),
		AmountFen:       amount,
		Paid:            paid,
	}, nil
}

func (p *AlipayProvider) Refund(ctx context.Context, in RefundInput) (*RefundResult, error) {
	if p.mock {
		return &RefundResult{ProviderRefundID: "mock-refund-" + in.RequestID}, nil
	}
	if strings.TrimSpace(p.cfg.AppId) == "" || strings.TrimSpace(p.cfg.PrivateKey) == "" ||
		strings.TrimSpace(p.cfg.PublicKey) == "" {
		return nil, fmt.Errorf("%w: alipay app_id/private_key/public_key not configured", ErrNotImplemented)
	}
	biz, _ := json.Marshal(map[string]any{
		"out_trade_no":   alipayOutTradeNo(in.PaymentID),
		"refund_amount":  fenToYuan(in.AmountFen),
		"out_request_no": in.RequestID,
		"refund_reason":  truncateText(in.Reason, 256),
	})
	resp, err := p.call(ctx, "alipay.trade.refund", string(biz))
	if err != nil {
		return nil, err
	}
	var result struct {
		TradeNo   string `json:"trade_no"`
		RefundFee string `json:"refund_fee"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("decode alipay refund: %w", err)
	}
	return &RefundResult{ProviderRefundID: firstNonEmpty(result.TradeNo, in.RequestID)}, nil
}

func (p *AlipayProvider) newRequestParams(method, bizContent string, withReturnURL bool) map[string]string {
	params := map[string]string{
		"app_id":      p.cfg.AppId,
		"method":      method,
		"format":      "JSON",
		"charset":     "utf-8",
		"sign_type":   "RSA2",
		"timestamp":   time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05"),
		"version":     "1.0",
		"biz_content": bizContent,
	}
	if p.cfg.NotifyUrl != "" {
		params["notify_url"] = p.cfg.NotifyUrl
	}
	if withReturnURL {
		if returnURL := strings.TrimSpace(p.cfg.ReturnUrl); returnURL != "" {
			params["return_url"] = returnURL
		}
	}
	return params
}

// call 组装并签名支付宝网关请求，验签响应后返回业务响应原文。
func (p *AlipayProvider) call(ctx context.Context, method, bizContent string) (json.RawMessage, error) {
	gateway := strings.TrimSpace(p.cfg.Gateway)
	if gateway == "" {
		gateway = alipayDefaultGateway
	}
	params := p.newRequestParams(method, bizContent, false)
	sign, err := rsaSignSHA256(alipayRequestSignContent(params), p.cfg.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("sign alipay request: %w", err)
	}
	params["sign"] = sign

	form := url.Values{}
	for k, v := range params {
		form.Set(k, v)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, gateway, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded;charset=utf-8")
	resp, err := paymentHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call alipay %s: %w", method, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("alipay %s http %d: %s", method, resp.StatusCode, string(body))
	}

	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("decode alipay response: %w", err)
	}
	key := strings.ReplaceAll(method, ".", "_") + "_response"
	raw, ok := envelope[key]
	if !ok {
		return nil, fmt.Errorf("alipay response missing %s: %s", key, string(body))
	}
	if p.cfg.PublicKey != "" {
		var signature string
		if err := json.Unmarshal(envelope["sign"], &signature); err != nil || signature == "" {
			return nil, fmt.Errorf("alipay response missing sign")
		}
		if err := rsaVerifySHA256(string(raw), signature, p.cfg.PublicKey); err != nil {
			return nil, fmt.Errorf("alipay response signature invalid: %w", err)
		}
	}
	var status struct {
		Code    string `json:"code"`
		Msg     string `json:"msg"`
		SubCode string `json:"sub_code"`
		SubMsg  string `json:"sub_msg"`
	}
	if err := json.Unmarshal(raw, &status); err != nil {
		return nil, fmt.Errorf("decode alipay status: %w", err)
	}
	if status.Code != "10000" {
		return nil, fmt.Errorf("alipay %s failed: %s %s %s", method, status.Code, status.SubCode, status.SubMsg)
	}
	return raw, nil
}

// alipaySignContent 用于异步通知验签：排除 sign、sign_type。
func alipaySignContent(params map[string]string) string {
	return alipaySortedContent(params, true)
}

// alipayRequestSignContent 用于 OpenAPI 请求签名：只排除 sign，包含 sign_type。
func alipayRequestSignContent(params map[string]string) string {
	return alipaySortedContent(params, false)
}

func alipaySortedContent(params map[string]string, excludeSignType bool) string {
	keys := make([]string, 0, len(params))
	for k, v := range params {
		if k == "sign" || v == "" {
			continue
		}
		if excludeSignType && k == "sign_type" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+params[k])
	}
	return strings.Join(parts, "&")
}

func parseAlipayCallback(payload string) (map[string]string, error) {
	payload = strings.TrimSpace(payload)
	if payload == "" {
		return nil, fmt.Errorf("empty alipay callback payload")
	}
	if strings.HasPrefix(payload, "{") {
		var raw map[string]any
		if err := json.Unmarshal([]byte(payload), &raw); err != nil {
			return nil, fmt.Errorf("decode alipay json callback: %w", err)
		}
		out := make(map[string]string, len(raw))
		for k, v := range raw {
			switch value := v.(type) {
			case string:
				out[k] = value
			case float64:
				out[k] = strconv.FormatFloat(value, 'f', -1, 64)
			case bool:
				out[k] = strconv.FormatBool(value)
			}
		}
		return out, nil
	}
	values, err := url.ParseQuery(payload)
	if err != nil {
		return nil, fmt.Errorf("decode alipay form callback: %w", err)
	}
	out := make(map[string]string, len(values))
	for k := range values {
		out[k] = values.Get(k)
	}
	return out, nil
}

func fenToYuan(fen int64) string {
	sign := ""
	if fen < 0 {
		sign = "-"
		fen = -fen
	}
	return fmt.Sprintf("%s%d.%02d", sign, fen/100, fen%100)
}

func yuanToFen(yuan string) (int64, error) {
	yuan = strings.TrimSpace(yuan)
	if yuan == "" {
		return 0, nil
	}
	parts := strings.SplitN(yuan, ".", 2)
	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid yuan amount %q", yuan)
	}
	var fraction int64
	if len(parts) == 2 {
		frac := parts[1]
		if len(frac) > 2 {
			frac = frac[:2]
		}
		for len(frac) < 2 {
			frac += "0"
		}
		fraction, err = strconv.ParseInt(frac, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid yuan amount %q", yuan)
		}
	}
	return whole*100 + fraction, nil
}

func alipayTimeout(expireAt time.Time) string {
	if expireAt.IsZero() {
		return "15m"
	}
	minutes := int(time.Until(expireAt).Minutes())
	if minutes < 1 {
		minutes = 1
	}
	if minutes > 1440 {
		minutes = 1440
	}
	return strconv.Itoa(minutes) + "m"
}

func truncateText(s string, max int) string {
	if len(s) <= max {
		return s
	}
	cut := s[:max]
	for len(cut) > 0 && !utf8.ValidString(cut) {
		cut = cut[:len(cut)-1]
	}
	return cut
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
