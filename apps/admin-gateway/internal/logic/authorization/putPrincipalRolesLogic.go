package authorization

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type PutPrincipalRolesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPutPrincipalRolesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PutPrincipalRolesLogic {
	return &PutPrincipalRolesLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *PutPrincipalRolesLogic) PutPrincipalRoles(req *types.PutPrincipalRolesReq) (*types.PrincipalRoles, error) {
	resp, err := l.svcCtx.OpsRpc.PutPrincipalRoles(l.ctx, &ops.PutPrincipalRolesRequest{
		TenantId: tenantOf(l.ctx, req.TenantId), PrincipalId: req.PrincipalId,
		ExpectedVersion: req.ExpectedVersion, RoleIds: req.RoleIds,
	})
	if err != nil {
		return nil, err
	}
	return &types.PrincipalRoles{
		PrincipalId: resp.PrincipalId, TenantId: resp.TenantId, Version: resp.Version, RoleIds: resp.RoleIds,
	}, nil
}
