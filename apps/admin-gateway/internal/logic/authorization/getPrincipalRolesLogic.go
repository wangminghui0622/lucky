package authorization

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetPrincipalRolesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetPrincipalRolesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPrincipalRolesLogic {
	return &GetPrincipalRolesLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetPrincipalRolesLogic) GetPrincipalRoles(req *types.GetPrincipalRolesReq) (*types.PrincipalRoles, error) {
	resp, err := l.svcCtx.OpsRpc.GetPrincipalRoles(l.ctx, &ops.GetPrincipalRolesRequest{
		TenantId: tenantOf(l.ctx, req.TenantId), PrincipalId: req.PrincipalId,
	})
	if err != nil {
		return nil, err
	}
	return &types.PrincipalRoles{
		PrincipalId: resp.PrincipalId, TenantId: resp.TenantId, Version: resp.Version, RoleIds: resp.RoleIds,
	}, nil
}
