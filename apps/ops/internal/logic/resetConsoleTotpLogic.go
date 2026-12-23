package logic

import (
	"context"

	"lucky/apps/ops/internal/repo"
	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ResetConsoleTotpLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewResetConsoleTotpLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResetConsoleTotpLogic {
	return &ResetConsoleTotpLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ResetConsoleTotpLogic) ResetConsoleTotp(in *ops.ResetConsoleTotpRequest) (*ops.ResetConsoleTotpReply, error) {
	if in == nil || in.PrincipalId == 0 {
		return nil, status.Error(codes.InvalidArgument, "principal_id required")
	}
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	account, err := l.svcCtx.AccountsModel.FindOne(l.ctx, in.PrincipalId)
	if err != nil {
		if repo.IsNotFound(err) {
			return nil, status.Error(codes.NotFound, "console principal not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	if account.TenantId != tenant {
		return nil, status.Error(codes.NotFound, "console principal not found")
	}
	if err := repo.NewAccountStore(l.svcCtx.DB).ResetTotp(l.ctx, tenant, in.PrincipalId); err != nil {
		return nil, status.Error(codes.Internal, "reset console totp failed")
	}
	revoked, err := l.svcCtx.SessionMgr.RevokeAccountSessions(l.ctx, tenant, in.PrincipalId)
	if err != nil {
		return nil, status.Error(codes.Internal, "revoke console sessions failed")
	}
	return &ops.ResetConsoleTotpReply{Reset_: true, SessionsRevoked: revoked}, nil
}
