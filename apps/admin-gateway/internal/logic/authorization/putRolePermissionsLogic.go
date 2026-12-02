package authorization

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type PutRolePermissionsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPutRolePermissionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PutRolePermissionsLogic {
	return &PutRolePermissionsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *PutRolePermissionsLogic) PutRolePermissions(req *types.PutRolePermissionsReq) (*types.Role, error) {
	role, err := l.svcCtx.OpsRpc.PutRolePermissions(l.ctx, &ops.PutRolePermissionsRequest{
		TenantId: tenantOf(l.ctx, req.TenantId), RoleId: req.RoleId,
		ExpectedVersion: req.ExpectedVersion, Permissions: toOpsPermissions(req.Permissions),
	})
	if err != nil {
		return nil, err
	}
	out := toRole(role)
	return &out, nil
}
