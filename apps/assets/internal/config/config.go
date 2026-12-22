package config

import (
	"os"
	"strconv"
	"strings"

	"lucky/pkg/config"
	"lucky/pkg/utils/kafka"
)

type Config struct {
	config.RPCConfig
	Payment PaymentConfig `json:"Payment,optional"`
	Kafka   kafka.Config  `json:"Kafka,optional"`
}

// PaymentConfig 支付渠道配置。
// 当前 Mock=true 时走本地模拟渠道；替换成真实 appid/商户号/私钥后，
// Provider 层再切到真实支付宝/微信接口。
type PaymentConfig struct {
	Mock   bool         `json:"Mock,optional"`
	Alipay AlipayConfig `json:"Alipay,optional"`
	Wechat WechatConfig `json:"Wechat,optional"`
}

type AlipayConfig struct {
	AppId      string `json:"AppId,optional"`
	PrivateKey string `json:"PrivateKey,optional"`
	PublicKey  string `json:"PublicKey,optional"`
	Gateway    string `json:"Gateway,optional"`
	NotifyUrl  string `json:"NotifyUrl,optional"`
	// Mode wap (default, mobile web redirect) or precreate (QR code pre-order).
	Mode      string `json:"Mode,optional"`
	ReturnUrl string `json:"ReturnUrl,optional"`
	QuitUrl   string `json:"QuitUrl,optional"`
}

// ApplyPaymentEnv overrides payment settings from environment variables so the
// same binary/config can switch between mock and real Alipay without editing
// YAML on the deployment host.
func ApplyPaymentEnv(c PaymentConfig) PaymentConfig {
	if raw := strings.TrimSpace(os.Getenv("PAYMENT_MOCK")); raw != "" {
		if v, err := strconv.ParseBool(raw); err == nil {
			c.Mock = v
		}
	}
	overrideString(&c.Alipay.AppId, "ALIPAY_APP_ID")
	overrideString(&c.Alipay.PrivateKey, "ALIPAY_PRIVATE_KEY")
	overrideString(&c.Alipay.PublicKey, "ALIPAY_PUBLIC_KEY")
	overrideString(&c.Alipay.Gateway, "ALIPAY_GATEWAY")
	overrideString(&c.Alipay.NotifyUrl, "ALIPAY_NOTIFY_URL")
	overrideString(&c.Alipay.Mode, "ALIPAY_MODE")
	overrideString(&c.Alipay.ReturnUrl, "ALIPAY_RETURN_URL")
	overrideString(&c.Alipay.QuitUrl, "ALIPAY_QUIT_URL")
	return c
}

func overrideString(dst *string, env string) {
	if v := strings.TrimSpace(os.Getenv(env)); v != "" {
		*dst = v
	}
}

type WechatConfig struct {
	AppId      string `json:"AppId,optional"`
	MchId      string `json:"MchId,optional"`
	ApiV3Key   string `json:"ApiV3Key,optional"`
	SerialNo   string `json:"SerialNo,optional"`
	PrivateKey string `json:"PrivateKey,optional"`
	NotifyUrl  string `json:"NotifyUrl,optional"`
	// PlatformPublicKey 微信支付平台证书公钥（PEM 或裸 base64），用于回调/响应验签。
	PlatformPublicKey string `json:"PlatformPublicKey,optional"`
	// PlatformSerialNo 可选：限制回调证书序列号。
	PlatformSerialNo string `json:"PlatformSerialNo,optional"`
	// ApiBase 可选：默认 https://api.mch.weixin.qq.com。
	ApiBase string `json:"ApiBase,optional"`
}
