package authorization

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateRoleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateRoleLogic {
	return &CreateRoleLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *CreateRoleLogic) CreateRole(req *types.CreateRoleReq) (*types.Role, error) {
	role, err := l.svcCtx.OpsRpc.CreateRole(l.ctx, &ops.CreateRoleRequest{
		TenantId: tenantOf(l.ctx, req.TenantId), Code: req.Code, Name: req.Name,
	})
	if err != nil {
		return nil, err
	}
	out := toRole(role)
	return &out, nil
}
