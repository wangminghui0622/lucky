package authorization

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetRoleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRoleLogic {
	return &GetRoleLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetRoleLogic) GetRole(req *types.GetRoleReq) (*types.Role, error) {
	role, err := l.svcCtx.OpsRpc.GetRole(l.ctx, &ops.GetRoleRequest{
		TenantId: tenantOf(l.ctx, req.TenantId), RoleId: req.RoleId,
	})
	if err != nil {
		return nil, err
	}
	out := toRole(role)
	return &out, nil
}
