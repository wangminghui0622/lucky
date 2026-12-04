package logic

import (
	"context"

	"lucky/apps/ops/internal/core"
	"lucky/apps/ops/internal/repo"
	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"
	opsmodel "lucky/pkg/model_nocache/gacha_ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ConsoleLoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewConsoleLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConsoleLoginLogic {
	return &ConsoleLoginLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// ConsoleLogin 控制台登录。SkipTotp=true 时直接签发会话；否则走 TOTP 两步。
func (l *ConsoleLoginLogic) ConsoleLogin(in *ops.ConsoleLoginRequest) (*ops.ConsoleLoginReply, error) {
	tenantID := defaultTenant(in.TenantId)
	if trimNonEmpty(in.Username) == "" || in.Password == "" || in.ClientFingerprint == "" {
		return nil, status.Error(codes.InvalidArgument, "用户名、密码和客户端指纹必填")
	}

	account, err := l.svcCtx.AccountsModel.FindOneByTenantIdUsername(l.ctx, tenantID, trimNonEmpty(in.Username))
	if err != nil && !repo.IsNotFound(err) {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if repo.IsNotFound(err) || account.Status != repo.ConsoleAccountStatusEnabled ||
		!l.svcCtx.SessionMgr.VerifyPassword(account.PasswordHash, in.Password) {
		return nil, status.Error(codes.Unauthenticated, "用户名或密码错误")
	}

	if l.svcCtx.SkipTotp {
		return l.issueSession(account, in.ClientFingerprint)
	}
	if in.LoginTicket != "" {
		return l.completeTotp(account, in)
	}
	return l.beginTotp(account, in)
}

func (l *ConsoleLoginLogic) beginTotp(account *opsmodel.ConsoleAccounts, in *ops.ConsoleLoginRequest) (*ops.ConsoleLoginReply, error) {
	ticket, err := core.RandomToken(24)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	challenge := &ops.ConsoleTotpChallenge{LoginTicket: ticket}
	if account.TotpSecret == "" {
		secret, err := core.GenerateTotpSecret()
		if err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
		if err = l.svcCtx.Tickets.Save(l.ctx, ticket, repo.LoginTicketPayload{
			TenantID: account.TenantId, AccountID: account.Id, Username: account.Username,
			PendingTotpSecret: secret,
		}); err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
		challenge.SetupRequired = true
		challenge.TotpSecret = secret
		challenge.TotpUri = core.BuildTotpURI("Lucky Console", account.Username, secret)
	} else {
		if err = l.svcCtx.Tickets.Save(l.ctx, ticket, repo.LoginTicketPayload{
			TenantID: account.TenantId, AccountID: account.Id, Username: account.Username,
		}); err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
	}
	return &ops.ConsoleLoginReply{TotpChallenge: challenge}, nil
}

func (l *ConsoleLoginLogic) completeTotp(account *opsmodel.ConsoleAccounts, in *ops.ConsoleLoginRequest) (*ops.ConsoleLoginReply, error) {
	payload, err := l.svcCtx.Tickets.Get(l.ctx, in.LoginTicket)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if payload == nil || payload.TenantID != account.TenantId || payload.AccountID != account.Id ||
		(trimNonEmpty(in.Username) != "" && payload.Username != trimNonEmpty(in.Username)) {
		return nil, status.Error(codes.Unauthenticated, "登录票据无效或已过期")
	}
	if in.OtpCode == "" {
		return nil, status.Error(codes.InvalidArgument, "验证码必填")
	}

	if payload.PendingTotpSecret != "" {
		if !core.ValidateTotpCode(payload.PendingTotpSecret, in.OtpCode, nowTime()) {
			return nil, status.Error(codes.Unauthenticated, "验证码无效")
		}
		if err = repo.NewAccountStore(l.svcCtx.DB).EnableTotp(l.ctx, account.TenantId, account.Id, payload.PendingTotpSecret); err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
	} else if !core.ValidateTotpCode(account.TotpSecret, in.OtpCode, nowTime()) {
		return nil, status.Error(codes.Unauthenticated, "验证码无效")
	}
	if err = l.svcCtx.Tickets.Delete(l.ctx, in.LoginTicket); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return l.issueSession(account, in.ClientFingerprint)
}

func (l *ConsoleLoginLogic) issueSession(account *opsmodel.ConsoleAccounts, fingerprint string) (*ops.ConsoleLoginReply, error) {
	full, err := repo.NewAccountStore(l.svcCtx.DB).FindByID(l.ctx, account.TenantId, account.Id)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	pair, err := l.svcCtx.SessionMgr.CreateSessionForAccount(l.ctx, full, fingerprint)
	if err == core.ErrInvalidCredentials {
		return nil, status.Error(codes.PermissionDenied, "账号已停用")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &ops.ConsoleLoginReply{Session: toTokens(pair)}, nil
}
