package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetWalletResetTaskLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetWalletResetTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetWalletResetTaskLogic {
	return &GetWalletResetTaskLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetWalletResetTaskLogic) GetWalletResetTask(in *ops.GetWalletResetTaskRequest) (*ops.WalletResetTask, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	return loadWalletResetTask(l.ctx, l.svcCtx, tenant)
}
