package authorization

import (
	"context"

	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"
	"lucky/pkg/utils/tenantctx"
)

func authTenant(ctx context.Context) uint64 {
	if tenant, err := tenantctx.FromContext(ctx); err == nil && tenant > 0 {
		return uint64(tenant)
	}
	return 1
}

func tenantOf(ctx context.Context, requested uint64) uint64 {
	if requested > 0 {
		return requested
	}
	return authTenant(ctx)
}

func toRole(role *ops.Role) types.Role {
	if role == nil {
		return types.Role{}
	}
	out := types.Role{
		Id: role.Id, TenantId: role.TenantId, Code: role.Code, Name: role.Name,
		Enabled: role.Enabled, Version: role.Version,
		Permissions: make([]types.RolePermission, 0, len(role.Permissions)),
	}
	for _, perm := range role.Permissions {
		out.Permissions = append(out.Permissions, types.RolePermission{
			Resource: perm.Resource, Action: perm.Action, DataScope: int64(perm.DataScope),
			AllowedFields: perm.AllowedFields, DeniedFields: perm.DeniedFields,
			Condition: perm.Condition, ApprovalMode: int64(perm.ApprovalMode),
		})
	}
	return out
}

func toOpsPermissions(items []types.RolePermission) []*ops.RolePermission {
	out := make([]*ops.RolePermission, 0, len(items))
	for _, item := range items {
		out = append(out, &ops.RolePermission{
			Resource: item.Resource, Action: item.Action, DataScope: ops.DataScope(item.DataScope),
			AllowedFields: item.AllowedFields, DeniedFields: item.DeniedFields,
			Condition: item.Condition, ApprovalMode: ops.ApprovalMode(item.ApprovalMode),
		})
	}
	return out
}
