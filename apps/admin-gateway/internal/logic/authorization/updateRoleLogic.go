package authorization

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateRoleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateRoleLogic {
	return &UpdateRoleLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *UpdateRoleLogic) UpdateRole(req *types.UpdateRoleReq) (*types.Role, error) {
	role, err := l.svcCtx.OpsRpc.UpdateRole(l.ctx, &ops.UpdateRoleRequest{
		TenantId: tenantOf(l.ctx, req.TenantId), RoleId: req.RoleId, Name: req.Name,
		Enabled: req.Enabled, ExpectedVersion: req.ExpectedVersion,
	})
	if err != nil {
		return nil, err
	}
	out := toRole(role)
	return &out, nil
}
