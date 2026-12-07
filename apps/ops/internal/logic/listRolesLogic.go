package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListRolesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListRolesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListRolesLogic {
	return &ListRolesLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListRolesLogic) ListRoles(in *ops.ListRolesRequest) (*ops.ListRolesReply, error) {
	tenant := authzTenant(l.ctx)
	if in.TenantId > 0 {
		tenant = in.TenantId
	}
	var rows []roleRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("roles").
		Select("id, tenant_id, code, name, enabled, version, created_at, updated_at").
		Where("tenant_id = ?", tenant).
		Order("id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &ops.ListRolesReply{Roles: make([]*ops.Role, 0, len(rows))}
	for i := range rows {
		out.Roles = append(out.Roles, toRole(&rows[i], loadRolePermissions(l.ctx, l.svcCtx.DB, tenant, rows[i].ID)))
	}
	return out, nil
}
