package session

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ResetConsoleTotpLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewResetConsoleTotpLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResetConsoleTotpLogic {
	return &ResetConsoleTotpLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ResetConsoleTotpLogic) ResetConsoleTotp(req *types.ResetConsoleTotpReq) (*types.ResetConsoleTotpResp, error) {
	reply, err := l.svcCtx.OpsRpc.ResetConsoleTotp(l.ctx, &ops.ResetConsoleTotpRequest{
		TenantId: req.TenantId, PrincipalId: req.PrincipalId,
	})
	if err != nil {
		return nil, err
	}
	return &types.ResetConsoleTotpResp{Reset: reply.Reset_, SessionsRevoked: reply.SessionsRevoked}, nil
}
