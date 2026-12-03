package payment

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"lucky/apps/assets/internal/config"
)

var paymentHTTPClient = &http.Client{Timeout: 15 * time.Second}

var ErrNotImplemented = errors.New("payment provider not implemented")

type CreateInput struct {
	RequestID string
	UserID    int64
	AmountFen int64
	Subject   string
	ExpireAt  time.Time
	// OpenID 仅微信 JSAPI 需要；为空时微信走 Native 扫码支付。
	OpenID string
}

type CreateResult struct {
	ProviderOrderID string
	PayURL          string
	PayParams       map[string]string
}

type QueryInput struct {
	RequestID       string
	ProviderOrderID string
}

type QueryResult struct {
	Paid       bool
	AmountFen  int64
	ProviderID string
}

type CallbackInput struct {
	PaymentID       string
	RequestID       string
	ProviderEventID string
	Payload         string
	// Headers 保留渠道回调的验签头（微信支付需要）。
	Headers map[string]string
}

type CallbackEvent struct {
	PaymentID       string
	RequestID       string
	ProviderEventID string
	AmountFen       int64
	Paid            bool
}

type RefundInput struct {
	RequestID string
	PaymentID string
	AmountFen int64
	Reason    string
}

type RefundResult struct {
	ProviderRefundID string
}

type Provider interface {
	Name() string
	Create(ctx context.Context, in CreateInput) (*CreateResult, error)
	Query(ctx context.Context, in QueryInput) (*QueryResult, error)
	VerifyCallback(ctx context.Context, in CallbackInput) (*CallbackEvent, error)
	Refund(ctx context.Context, in RefundInput) (*RefundResult, error)
}

func NewProviders(cfg config.PaymentConfig) map[int32]Provider {
	return map[int32]Provider{
		2: &AlipayProvider{cfg: cfg.Alipay, mock: cfg.Mock},
		3: &WechatProvider{cfg: cfg.Wechat, mock: cfg.Mock},
		4: &AlipayProvider{cfg: cfg.Alipay, mock: cfg.Mock}, // 银行卡暂复用支付宝渠道适配器
	}
}

// FindProvider 按渠道名（alipay/wechat/bank）查找已注册的 Provider。
func FindProvider(providers map[int32]Provider, name string) Provider {
	name = strings.ToLower(strings.TrimSpace(name))
	for _, p := range providers {
		if p != nil && p.Name() == name {
			return p
		}
	}
	return nil
}

func decodeKeyMaterial(raw string) []byte {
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

func parseRSAPrivateKey(raw string) (*rsa.PrivateKey, error) {
	data := decodeKeyMaterial(raw)
	if len(data) == 0 {
		return nil, errors.New("empty rsa private key")
	}
	if block, _ := pem.Decode(data); block != nil {
		data = block.Bytes
	}
	if key, err := x509.ParsePKCS8PrivateKey(data); err == nil {
		if rsaKey, ok := key.(*rsa.PrivateKey); ok {
			return rsaKey, nil
		}
		return nil, errors.New("private key is not rsa")
	}
	if key, err := x509.ParsePKCS1PrivateKey(data); err == nil {
		return key, nil
	}
	return nil, errors.New("parse rsa private key failed")
}

func parseRSAPublicKey(raw string) (*rsa.PublicKey, error) {
	data := decodeKeyMaterial(raw)
	if len(data) == 0 {
		return nil, errors.New("empty rsa public key")
	}
	if block, _ := pem.Decode(data); block != nil {
		data = block.Bytes
	}
	if key, err := x509.ParsePKIXPublicKey(data); err == nil {
		if rsaKey, ok := key.(*rsa.PublicKey); ok {
			return rsaKey, nil
		}
		return nil, errors.New("public key is not rsa")
	}
	if key, err := x509.ParsePKCS1PublicKey(data); err == nil {
		return key, nil
	}
	return nil, errors.New("parse rsa public key failed")
}

func rsaSignSHA256(content string, privateKey string) (string, error) {
	key, err := parseRSAPrivateKey(privateKey)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256([]byte(content))
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(signature), nil
}

func rsaVerifySHA256(content, signature, publicKey string) error {
	key, err := parseRSAPublicKey(publicKey)
	if err != nil {
		return err
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(signature))
	if err != nil {
		return fmt.Errorf("decode signature: %w", err)
	}
	digest := sha256.Sum256([]byte(content))
	if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], raw); err != nil {
		return fmt.Errorf("verify signature: %w", err)
	}
	return nil
}
