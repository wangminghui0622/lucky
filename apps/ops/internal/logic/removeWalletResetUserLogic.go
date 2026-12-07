package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type RemoveWalletResetUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRemoveWalletResetUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RemoveWalletResetUserLogic {
	return &RemoveWalletResetUserLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *RemoveWalletResetUserLogic) RemoveWalletResetUser(in *ops.RemoveWalletResetUserRequest) (*ops.WalletResetTask, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("wallet_reset_user").
		Where("tenant_id = ? AND user_id = ?", tenant, in.UserId).
		Delete(map[string]any{}).Error; err != nil {
		return nil, err
	}
	return loadWalletResetTask(l.ctx, l.svcCtx, tenant)
}
