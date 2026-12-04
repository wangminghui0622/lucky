package config

import (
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
