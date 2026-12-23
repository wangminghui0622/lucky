package svc

import (
	"os"
	"strings"

	"lucky/apps/integration/internal/config"
	"lucky/pkg/utils/cosx"
	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/redisx"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type WeChatConfig struct {
	MiniAppID       string
	MiniAppSecret   string
	MiniAPIBase     string
	MiniDefaultPage string
	AppAppID        string
	AppAppSecret    string
	AppOAuthBase    string
	Mock            bool
}

func (c WeChatConfig) MiniConfigured() bool {
	return c.Mock || (strings.TrimSpace(c.MiniAppID) != "" && strings.TrimSpace(c.MiniAppSecret) != "")
}

func (c WeChatConfig) AppConfigured() bool {
	return c.Mock || (strings.TrimSpace(c.AppAppID) != "" && strings.TrimSpace(c.AppAppSecret) != "")
}

type AlipayOAuthConfig struct {
	AppID        string
	PrivateKey   string
	PublicKey    string
	Production   bool
	GatewayBase  string
	ProxyBaseURL string
}

func (c AlipayOAuthConfig) Configured() bool {
	return strings.TrimSpace(c.AppID) != "" && strings.TrimSpace(c.PrivateKey) != ""
}

type ServiceContext struct {
	Config config.Config
	DB     *gorm.DB
	Redis  *redis.Client
	Store  cosx.Storage

	WeChat          WeChatConfig
	Alipay          AlipayOAuthConfig
	CaptchaDryRun   bool
	CaptchaDevCode  string
	TencentAdConfig string
}

func envBool(name string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(name))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := dbx.Open(c.MySQL)
	if err != nil {
		panic(err)
	}
	rdb, err := redisx.New(c.BizRedis)
	if err != nil {
		panic(err)
	}
	storage, err := cosx.New(cosx.ConfigFromEnv())
	if err != nil {
		panic(err)
	}
	return &ServiceContext{
		Config: c,
		DB:     db,
		Redis:  rdb,
		Store:  storage,
		WeChat: WeChatConfig{
			MiniAppID:       strings.TrimSpace(os.Getenv("WECHAT_MINI_APP_ID")),
			MiniAppSecret:   strings.TrimSpace(os.Getenv("WECHAT_MINI_APP_SECRET")),
			MiniAPIBase:     strings.TrimSpace(os.Getenv("WECHAT_MINI_API_BASE")),
			MiniDefaultPage: strings.TrimSpace(os.Getenv("WECHAT_MINI_DEFAULT_PAGE")),
			AppAppID:        strings.TrimSpace(os.Getenv("WECHAT_APP_ID")),
			AppAppSecret:    strings.TrimSpace(os.Getenv("WECHAT_APP_SECRET")),
			AppOAuthBase:    strings.TrimSpace(os.Getenv("WECHAT_APP_OAUTH_BASE")),
			Mock:            envBool("WECHAT_MOCK"),
		},
		Alipay: AlipayOAuthConfig{
			AppID:        strings.TrimSpace(os.Getenv("ALIPAY_OAUTH_APP_ID")),
			PrivateKey:   strings.TrimSpace(os.Getenv("ALIPAY_OAUTH_PRIVATE_KEY")),
			PublicKey:    strings.TrimSpace(os.Getenv("ALIPAY_OAUTH_ALIPAY_PUBLIC_KEY")),
			Production:   envBool("ALIPAY_OAUTH_PRODUCTION"),
			GatewayBase:  strings.TrimSpace(os.Getenv("ALIPAY_OAUTH_GATEWAY")),
			ProxyBaseURL: strings.TrimSpace(os.Getenv("ALIPAY_OAUTH_PROXY_BASE_URL")),
		},
		CaptchaDryRun:   envBool("SMS_DRY_RUN"),
		CaptchaDevCode:  strings.TrimSpace(os.Getenv("SMS_DEV_CODE")),
		TencentAdConfig: strings.TrimSpace(os.Getenv("TENCENT_AD_ACCOUNTS_JSON")),
	}
}
