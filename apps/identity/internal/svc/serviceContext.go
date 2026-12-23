package svc

import (
	"lucky/apps/identity/internal/config"
	"lucky/apps/identity/internal/phonecrypto"
	"lucky/apps/identity/internal/store"
	integrationclient "lucky/apps/integration/integrationClient"
	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/zrpc"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config         config.Config
	DB             *gorm.DB
	Store          *store.Store
	PhoneCodec     *phonecrypto.Codec
	IntegrationRpc integrationclient.Integration
}

func NewServiceContext(c config.Config) *ServiceContext {
	if c.JwtSecret == "" {
		panic("JWT_SECRET is required")
	}
	db, err := dbx.Open(c.MySQL)
	if err != nil {
		panic(err)
	}
	phoneCodec, err := phonecrypto.NewFromConfig(c.PhoneEncKey, c.PhoneIndexKey, c.PhoneKeyID, c.PhoneIndexVersion, c.JwtSecret)
	if err != nil {
		panic(err)
	}
	interceptor := zrpc.WithUnaryClientInterceptor(tenantctx.UnaryClientInterceptor())
	return &ServiceContext{
		Config:         c,
		DB:             db,
		Store:          store.New(db),
		PhoneCodec:     phoneCodec,
		IntegrationRpc: integrationclient.NewIntegration(zrpc.MustNewClient(c.IntegrationRpc, interceptor)),
	}
}
