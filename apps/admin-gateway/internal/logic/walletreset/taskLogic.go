package walletreset

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
)

type TaskLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TaskLogic {
	return &TaskLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func tenant(ctx context.Context) uint64 {
	if value, err := tenantctx.FromContext(ctx); err == nil && value > 0 {
		return uint64(value)
	}
	return 1
}

func (l *TaskLogic) Get() (*types.WalletResetTaskResp, error) {
	task, err := l.svcCtx.OpsRpc.GetWalletResetTask(l.ctx, &ops.GetWalletResetTaskRequest{TenantId: tenant(l.ctx)})
	if err != nil {
		return nil, err
	}
	out := toTask(task)
	return &out, nil
}

func (l *TaskLogic) UpdateConfig(req *types.UpdateWalletResetConfigReq) (*types.WalletResetTaskResp, error) {
	task, err := l.svcCtx.OpsRpc.UpdateWalletResetConfig(l.ctx, &ops.UpdateWalletResetConfigRequest{
		TenantId: tenant(l.ctx), Enabled: req.Enabled, ResetAmountFen: req.ResetAmountFen,
	})
	if err != nil {
		return nil, err
	}
	out := toTask(task)
	return &out, nil
}

func (l *TaskLogic) AddUsers(req *types.AddWalletResetUsersReq) (*types.WalletResetTaskResp, error) {
	task, err := l.svcCtx.OpsRpc.AddWalletResetUsers(l.ctx, &ops.AddWalletResetUsersRequest{
		TenantId: tenant(l.ctx), UserIds: req.UserIds,
	})
	if err != nil {
		return nil, err
	}
	out := toTask(task)
	return &out, nil
}

func (l *TaskLogic) RemoveUser(userID int64) (*types.WalletResetTaskResp, error) {
	task, err := l.svcCtx.OpsRpc.RemoveWalletResetUser(l.ctx, &ops.RemoveWalletResetUserRequest{
		TenantId: tenant(l.ctx), UserId: uint64(userID),
	})
	if err != nil {
		return nil, err
	}
	out := toTask(task)
	return &out, nil
}
