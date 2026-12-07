package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GetRoleLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRoleLogic {
	return &GetRoleLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetRoleLogic) GetRole(in *ops.GetRoleRequest) (*ops.Role, error) {
	tenant := authzTenant(l.ctx)
	if in.TenantId > 0 {
		tenant = in.TenantId
	}
	var row roleRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("roles").
		Select("id, tenant_id, code, name, enabled, version, created_at, updated_at").
		Where("tenant_id = ? AND id = ?", tenant, in.RoleId).
		Limit(1).
		Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return nil, status.Error(codes.NotFound, "role not found")
	}
	return toRole(&row, loadRolePermissions(l.ctx, l.svcCtx.DB, tenant, row.ID)), nil
}
