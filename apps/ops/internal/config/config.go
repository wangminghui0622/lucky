package config

import "lucky/pkg/config"

type Config struct {
	config.RPCConfig
	Console ConsoleConf `json:"Console"`
}

// ConsoleConf 控制台会话与初始管理员配置。
// 私钥只在 ops-rpc 持有并签发 JWT；admin-gateway 只配置公钥做本地验签。
type ConsoleConf struct {
	PrivateKeyBase64        string `json:",optional"`
	PublicKeyBase64         string `json:",optional"`
	Issuer                  string `json:",default=luckybox-console"`
	Audience                string `json:",default=console-api"`
	AccessTtlSeconds        int64  `json:",default=86400"`
	RefreshTtlSeconds       int64  `json:",default=604800"`
	InitialAdminUsername    string `json:",optional"`
	InitialAdminPassword    string `json:",optional"`
	InitialAdminDisplayName string `json:",default=超级管理员"`
	InitialAdminRoleCode    string `json:",default=super_admin"`
	SkipTotp                bool   `json:",default=true"`
}
