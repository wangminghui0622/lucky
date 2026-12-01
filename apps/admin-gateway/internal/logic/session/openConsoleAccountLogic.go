package session

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type OpenConsoleAccountLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOpenConsoleAccountLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OpenConsoleAccountLogic {
	return &OpenConsoleAccountLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *OpenConsoleAccountLogic) OpenConsoleAccount(req *types.OpenConsoleAccountReq) (*types.OpenConsoleAccountResp, error) {
	reply, err := l.svcCtx.OpsRpc.OpenConsoleAccount(l.ctx, &ops.OpenConsoleAccountRequest{
		TenantId: req.TenantId, Username: req.Username, Password: req.Password, DisplayName: req.DisplayName,
	})
	if err != nil {
		return nil, err
	}
	return &types.OpenConsoleAccountResp{
		PrincipalId: reply.PrincipalId, TenantId: reply.TenantId,
		Username: reply.Username, RoleCode: reply.RoleCode,
	}, nil
}
