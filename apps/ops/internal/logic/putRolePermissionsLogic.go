package logic

import (
	"context"
	"encoding/json"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type PutRolePermissionsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPutRolePermissionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PutRolePermissionsLogic {
	return &PutRolePermissionsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *PutRolePermissionsLogic) PutRolePermissions(in *ops.PutRolePermissionsRequest) (*ops.Role, error) {
	tenant := authzTenant(l.ctx)
	if in.TenantId > 0 {
		tenant = in.TenantId
	}
	err := l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(`UPDATE roles SET version=version+1, updated_at=NOW()
			WHERE tenant_id=? AND id=? AND version=?`, tenant, in.RoleId, in.ExpectedVersion)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return status.Error(codes.Aborted, "role version conflict")
		}
		if err := tx.Exec(`DELETE FROM role_permissions WHERE tenant_id=? AND role_id=?`, tenant, in.RoleId).Error; err != nil {
			return err
		}
		for _, perm := range in.Permissions {
			dataScope := perm.DataScope
			if dataScope == 0 {
				dataScope = ops.DataScope_DATA_SCOPE_ALL
			}
			approval := perm.ApprovalMode
			if approval == 0 {
				approval = ops.ApprovalMode_APPROVAL_MODE_NONE
			}
			allowed, _ := json.Marshal(perm.AllowedFields)
			denied, _ := json.Marshal(perm.DeniedFields)
			if err := tx.Exec(`INSERT INTO role_permissions
				(role_id, resource, action, data_scope, approval_mode, condition_expr, allowed_fields, denied_fields, tenant_id)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				in.RoleId, perm.Resource, perm.Action, int64(dataScope), int64(approval),
				perm.Condition, string(allowed), string(denied), tenant).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	var row roleRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT id, tenant_id, code, name, enabled, version, created_at, updated_at
		FROM roles WHERE tenant_id=? AND id=?`, tenant, in.RoleId).Scan(&row).Error; err != nil {
		return nil, err
	}
	return toRole(&row, loadRolePermissions(l.ctx, l.svcCtx.DB, tenant, in.RoleId)), nil
}
