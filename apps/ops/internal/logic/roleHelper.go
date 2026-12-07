package logic

import (
	"context"
	"encoding/json"
	"time"

	"lucky/apps/ops/internal/repo"
	"lucky/apps/ops/ops"
	"lucky/pkg/utils/tenantctx"

	"gorm.io/gorm"
)

type roleRow struct {
	ID        uint64    `gorm:"column:id"`
	TenantID  uint64    `gorm:"column:tenant_id"`
	Code      string    `gorm:"column:code"`
	Name      string    `gorm:"column:name"`
	Enabled   int32     `gorm:"column:enabled"`
	Version   uint64    `gorm:"column:version"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

type rolePermRow struct {
	RoleID        uint64 `gorm:"column:role_id"`
	Resource      string `gorm:"column:resource"`
	Action        string `gorm:"column:action"`
	DataScope     int64  `gorm:"column:data_scope"`
	ApprovalMode  int64  `gorm:"column:approval_mode"`
	ConditionExpr string `gorm:"column:condition_expr"`
	AllowedFields string `gorm:"column:allowed_fields"`
	DeniedFields  string `gorm:"column:denied_fields"`
}

func authzTenant(ctx context.Context) uint64 {
	if tenant, err := tenantctx.FromContext(ctx); err == nil && tenant > 0 {
		return uint64(tenant)
	}
	return 1
}

func parseStringArray(raw string) []string {
	if raw == "" {
		return nil
	}
	var out []string
	if json.Unmarshal([]byte(raw), &out) != nil {
		return nil
	}
	return out
}

func toRole(row *roleRow, perms []rolePermRow) *ops.Role {
	role := &ops.Role{
		Id: row.ID, TenantId: row.TenantID, Code: row.Code, Name: row.Name,
		Enabled: row.Enabled == repo.RoleStatusEnabled, Version: row.Version,
		Permissions: make([]*ops.RolePermission, 0, len(perms)),
	}
	for _, perm := range perms {
		role.Permissions = append(role.Permissions, &ops.RolePermission{
			Resource: perm.Resource, Action: perm.Action,
			DataScope: ops.DataScope(perm.DataScope), ApprovalMode: ops.ApprovalMode(perm.ApprovalMode),
			Condition: perm.ConditionExpr, AllowedFields: parseStringArray(perm.AllowedFields),
			DeniedFields: parseStringArray(perm.DeniedFields),
		})
	}
	return role
}

func loadRolePermissions(ctx context.Context, db *gorm.DB, tenant uint64, roleID uint64) []rolePermRow {
	var rows []rolePermRow
	_ = db.WithContext(ctx).Table("role_permissions").
		Select("role_id, resource, action, data_scope, approval_mode, condition_expr, allowed_fields, denied_fields").
		Where("tenant_id = ? AND role_id = ?", tenant, roleID).
		Order("resource, action").
		Scan(&rows).Error
	return rows
}

func boolToInt(value bool) int32 {
	if value {
		return repo.RoleStatusEnabled
	}
	return repo.RoleStatusDisabled
}
