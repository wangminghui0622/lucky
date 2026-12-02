package logic

import (
	"context"
	"strings"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UpdateRoleLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateRoleLogic {
	return &UpdateRoleLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *UpdateRoleLogic) UpdateRole(in *ops.UpdateRoleRequest) (*ops.Role, error) {
	tenant := authzTenant(l.ctx)
	if in.TenantId > 0 {
		tenant = in.TenantId
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, status.Error(codes.InvalidArgument, "name required")
	}
	res := l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE roles SET name=?, enabled=?, version=version+1, updated_at=NOW()
		WHERE tenant_id=? AND id=? AND version=?`, name, boolToInt(in.Enabled), tenant, in.RoleId, in.ExpectedVersion)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, status.Error(codes.Aborted, "role version conflict")
	}
	var row roleRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT id, tenant_id, code, name, enabled, version, created_at, updated_at
		FROM roles WHERE tenant_id=? AND id=?`, tenant, in.RoleId).Scan(&row).Error; err != nil {
		return nil, err
	}
	return toRole(&row, loadRolePermissions(l.ctx, l.svcCtx.DB, tenant, in.RoleId)), nil
}
