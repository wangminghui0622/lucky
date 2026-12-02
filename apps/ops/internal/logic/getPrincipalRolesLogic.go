package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetPrincipalRolesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetPrincipalRolesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPrincipalRolesLogic {
	return &GetPrincipalRolesLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetPrincipalRolesLogic) GetPrincipalRoles(in *ops.GetPrincipalRolesRequest) (*ops.PrincipalRoles, error) {
	tenant := authzTenant(l.ctx)
	if in.TenantId > 0 {
		tenant = in.TenantId
	}
	var roleIDs []uint64
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT role_id FROM principal_roles
		WHERE tenant_id=? AND account_id=? ORDER BY role_id`, tenant, in.PrincipalId).Scan(&roleIDs).Error; err != nil {
		return nil, err
	}
	return &ops.PrincipalRoles{
		PrincipalId: in.PrincipalId, TenantId: tenant, Version: 1, RoleIds: roleIDs,
	}, nil
}
