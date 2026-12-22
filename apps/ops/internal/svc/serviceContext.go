package svc

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"time"

	"lucky/apps/assets/assetsClient"
	"lucky/apps/ops/internal/config"
	"lucky/apps/ops/internal/core"
	"lucky/apps/ops/internal/repo"
	opsmodel "lucky/pkg/model_nocache/gacha_ops"
	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/redisx"
	"lucky/pkg/utils/tenantctx"

	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/zrpc"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config    config.Config
	DB        *gorm.DB
	Redis     *redis.Client
	AssetsRpc assetsClient.Assets

	AccountsModel opsmodel.ConsoleAccountsModel
	SessionsModel opsmodel.ConsoleSessionsModel
	RolesModel    opsmodel.RolesModel
	RolePermModel opsmodel.RolePermissionsModel
	PrRolesModel  opsmodel.PrincipalRolesModel

	SessionMgr  *core.SessionManager
	AuthzStore  *repo.AuthzStore
	Tickets     *repo.LoginTicketStore
	Revocations *repo.RevocationPublisher
	TabStore    *repo.TabStore
	SkipTotp    bool
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := dbx.Open(c.MySQL)
	if err != nil {
		panic("failed to connect ops database: " + err.Error())
	}
	rdb, err := redisx.New(c.BizRedis)
	if err != nil {
		panic("failed to connect ops redis: " + err.Error())
	}

	priv, err := base64.StdEncoding.DecodeString(c.Console.PrivateKeyBase64)
	if err != nil || len(priv) != ed25519.PrivateKeySize {
		panic("Console.PrivateKeyBase64 无效：需要 64 字节 Ed25519 私钥（base64）")
	}
	accessTTL := time.Duration(c.Console.AccessTtlSeconds) * time.Second
	refreshTTL := time.Duration(c.Console.RefreshTtlSeconds) * time.Second

	accounts := repo.NewAccountStore(db)
	sessions := repo.NewSessionStore(db)
	revocations := repo.NewRevocationPublisher(rdb)
	sessionMgr, err := core.NewSessionManager(accounts, sessions, core.DefaultArgon2idHasher(),
		ed25519.PrivateKey(priv), c.Console.Issuer, c.Console.Audience, accessTTL, refreshTTL)
	if err != nil {
		panic("会话管理器初始化失败: " + err.Error())
	}
	sessionMgr.WithRevocationPublisher(revocations)

	svc := &ServiceContext{
		Config:    c,
		DB:        db,
		Redis:     rdb,
		AssetsRpc: assetsClient.NewAssets(zrpc.MustNewClient(c.AssetsRpc, zrpc.WithUnaryClientInterceptor(tenantctx.UnaryClientInterceptor()))),

		AccountsModel: opsmodel.NewConsoleAccountsModel(db),
		SessionsModel: opsmodel.NewConsoleSessionsModel(db),
		RolesModel:    opsmodel.NewRolesModel(db),
		RolePermModel: opsmodel.NewRolePermissionsModel(db),
		PrRolesModel:  opsmodel.NewPrincipalRolesModel(db),

		SessionMgr:  sessionMgr,
		AuthzStore:  repo.NewAuthzStore(db),
		Tickets:     repo.NewLoginTicketStore(rdb),
		Revocations: revocations,
		TabStore:    repo.NewTabStore(db),
		SkipTotp:    c.Console.SkipTotp,
	}
	if err = svc.provisionInitialAdmin(); err != nil {
		panic("初始管理员开通失败: " + err.Error())
	}
	return svc
}

func (s *ServiceContext) provisionInitialAdmin() error {
	conf := s.Config.Console
	if conf.InitialAdminUsername == "" || conf.InitialAdminRoleCode == "" {
		return nil
	}
	ctx := context.Background()
	tenantID := uint64(1)

	role, err := s.RolesModel.FindOneByTenantIdCode(ctx, tenantID, conf.InitialAdminRoleCode)
	if repo.IsNotFound(err) {
		if err = s.RolesModel.Insert(ctx, nil, &opsmodel.Roles{
			TenantId: tenantID, Code: conf.InitialAdminRoleCode, Name: conf.InitialAdminDisplayName,
			Enabled: repo.RoleStatusEnabled, Version: 1, CreatedBy: 0,
		}); err != nil {
			return err
		}
		role, err = s.RolesModel.FindOneByTenantIdCode(ctx, tenantID, conf.InitialAdminRoleCode)
		if err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	// role_permissions 生成模型未包含 tenant_id，这里用显式 SQL 写入。
	if err = s.DB.Exec(
		"INSERT INTO `role_permissions` (`role_id`,`resource`,`action`,`data_scope`,`approval_mode`,`condition_expr`,`allowed_fields`,`denied_fields`,`tenant_id`) "+
			"VALUES (?,?,?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE `role_id`=`role_id`",
		role.Id, "*", "*", 6, 1, "", "[]", "[]", tenantID,
	).Error; err != nil {
		return err
	}

	account, err := s.AccountsModel.FindOneByTenantIdUsername(ctx, tenantID, conf.InitialAdminUsername)
	if repo.IsNotFound(err) {
		hash, hashErr := core.DefaultArgon2idHasher().Hash(conf.InitialAdminPassword)
		if hashErr != nil {
			return hashErr
		}
		if err = s.AccountsModel.Insert(ctx, nil, &opsmodel.ConsoleAccounts{
			TenantId: tenantID, Username: conf.InitialAdminUsername, PasswordHash: hash,
			DisplayName: conf.InitialAdminDisplayName, Status: repo.ConsoleAccountStatusEnabled, RoleVersion: 1, TotpSecret: "",
		}); err != nil {
			return err
		}
		account, err = s.AccountsModel.FindOneByTenantIdUsername(ctx, tenantID, conf.InitialAdminUsername)
		if err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	// principal_roles 生成模型同样未包含 tenant_id，用显式 SQL。
	if err = s.DB.Exec(
		"INSERT INTO `principal_roles` (`account_id`,`role_id`,`tenant_id`) VALUES (?,?,?) "+
			"ON DUPLICATE KEY UPDATE `account_id`=`account_id`",
		account.Id, role.Id, tenantID,
	).Error; err != nil {
		return err
	}
	logx.Infof("控制台初始管理员就绪: %s@%d role=%s", conf.InitialAdminUsername, tenantID, conf.InitialAdminRoleCode)
	return nil
}
