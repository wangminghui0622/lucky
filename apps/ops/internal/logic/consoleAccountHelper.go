package logic

import (
	"context"
	"sort"

	"lucky/apps/ops/internal/core"
	"lucky/apps/ops/internal/repo"
	"lucky/apps/ops/ops"

	"gorm.io/gorm"
)

const defaultConsoleRoleCode = "promotion-admin"

type consoleRolePermissionSeed struct {
	resource     string
	action       string
	approvalMode int64
}

var defaultConsoleRolePermissions = []consoleRolePermissionSeed{
	{"promotion.coupon_template", "read", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"promotion.coupon_template", "publish", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"promotion.tenant_loyalty", "read", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"promotion.tenant_loyalty", "write", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"promotion.user_coupon", "grant", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"identity.console_account", "create", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"identity.console_account", "reset_totp", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"gacha.pool", "read", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"gacha.pool", "create", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"gacha.pool", "request_publication", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"gacha.pool", "approve_publication", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"gacha.pool", "publish", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"gacha.pool", "assign_lucky", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"task.progress", "read", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"eligibility.policy", "read", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"eligibility.policy", "create", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"eligibility.policy", "write", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"eligibility.policy", "publish", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"task.plan", "read", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"task.plan", "write", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"task.plan", "request_publication", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"task.plan", "approve_publication", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"task.plan", "publish", int64(ops.ApprovalMode_APPROVAL_MODE_DUAL_CONTROL)},
	{"reporting.metric", "read", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"reporting.dashboard", "read", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"reporting.dashboard", "write", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"reporting.dashboard", "publish", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
	{"reporting.dashboard", "query", int64(ops.ApprovalMode_APPROVAL_MODE_NONE)},
}

func seedConsoleRolePermissions(tx *gorm.DB, ctx context.Context, tenant, roleID uint64) error {
	for _, perm := range defaultConsoleRolePermissions {
		if err := tx.WithContext(ctx).Exec(`INSERT INTO role_permissions
			(role_id, resource, action, data_scope, approval_mode, condition_expr, allowed_fields, denied_fields, tenant_id)
			VALUES (?, ?, ?, ?, ?, '', '[]', '[]', ?)`,
			roleID, perm.resource, perm.action, int64(ops.DataScope_DATA_SCOPE_ALL), perm.approvalMode, tenant).Error; err != nil {
			return err
		}
	}
	return nil
}

// ensureConsoleRoleTx returns the default console role for new operators,
// creating it with the same baseline permissions as server_v2 when absent.
func ensureConsoleRoleTx(ctx context.Context, tx *gorm.DB, tenant uint64) (uint64, error) {
	var row struct {
		ID uint64 `gorm:"column:id"`
	}
	if err := tx.WithContext(ctx).Raw(`SELECT id FROM roles
		WHERE tenant_id = ? AND code = ? LIMIT 1 FOR UPDATE`, tenant, defaultConsoleRoleCode).Scan(&row).Error; err != nil {
		return 0, err
	}
	if row.ID == 0 {
		if err := tx.WithContext(ctx).Exec(`INSERT INTO roles
			(tenant_id, code, name, enabled, version, created_by)
			VALUES (?, ?, ?, ?, 1, 0)`,
			tenant, defaultConsoleRoleCode, "推广管理员", repo.RoleStatusEnabled).Error; err != nil {
			return 0, err
		}
		if err := tx.WithContext(ctx).Raw(`SELECT id FROM roles
			WHERE tenant_id = ? AND code = ? LIMIT 1`, tenant, defaultConsoleRoleCode).Scan(&row).Error; err != nil {
			return 0, err
		}
		if err := seedConsoleRolePermissions(tx, ctx, tenant, row.ID); err != nil {
			return 0, err
		}
		return row.ID, nil
	}
	var count int64
	if err := tx.WithContext(ctx).Raw(`SELECT COUNT(*) FROM role_permissions
		WHERE tenant_id = ? AND role_id = ?`, tenant, row.ID).Scan(&count).Error; err != nil {
		return 0, err
	}
	if count == 0 {
		if err := seedConsoleRolePermissions(tx, ctx, tenant, row.ID); err != nil {
			return 0, err
		}
	}
	return row.ID, nil
}

// authorizeFromRules evaluates allow rules using wildcard matching. Lucky's
// role_permissions store currently models allow-only RBAC rules without CEL
// expressions, matching the frontend grants endpoint.
func authorizeFromRules(rules []*core.AuthzRule, roles []string, resource, action string) (bool, []string, ops.DataScope) {
	roleSet := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		if role != "" {
			roleSet[role] = struct{}{}
		}
	}
	matched := make([]string, 0)
	scope := ops.DataScope_DATA_SCOPE_UNSPECIFIED
	allowed := false
	for _, rule := range rules {
		if rule == nil || (rule.Resource != "*" && rule.Resource != resource) ||
			(rule.Action != "*" && rule.Action != action) {
			continue
		}
		roleMatched := len(rule.RoleCodes) == 0
		for _, role := range rule.RoleCodes {
			if role == "*" {
				roleMatched = true
				break
			}
			if _, ok := roleSet[role]; ok {
				roleMatched = true
				break
			}
		}
		if !roleMatched {
			continue
		}
		allowed = true
		if rule.RuleID != "" {
			matched = append(matched, rule.RuleID)
		}
		if rule.DataScope != ops.DataScope_DATA_SCOPE_UNSPECIFIED &&
			(scope == ops.DataScope_DATA_SCOPE_UNSPECIFIED || rule.DataScope < scope) {
			scope = rule.DataScope
		}
	}
	sort.Strings(matched)
	return allowed, matched, scope
}
