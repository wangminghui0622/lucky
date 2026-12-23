package logic

import (
	"testing"

	"lucky/apps/ops/internal/core"
	"lucky/apps/ops/ops"
)

func TestAuthorizeFromRulesWildcardAndScope(t *testing.T) {
	rules := []*core.AuthzRule{
		{RuleID: "rbac.super_admin.*.*", RoleCodes: []string{"super_admin"}, Resource: "*", Action: "*", DataScope: ops.DataScope_DATA_SCOPE_ALL},
		{RuleID: "rbac.op.task.read", RoleCodes: []string{"operator"}, Resource: "task.plan", Action: "read", DataScope: ops.DataScope_DATA_SCOPE_TEAM},
		{RuleID: "rbac.op.task.write", RoleCodes: []string{"operator"}, Resource: "task.plan", Action: "write", DataScope: ops.DataScope_DATA_SCOPE_ALL},
	}
	allowed, matched, scope := authorizeFromRules(rules, []string{"super_admin"}, "payment.order", "refund")
	if !allowed || len(matched) != 1 || matched[0] != "rbac.super_admin.*.*" || scope != ops.DataScope_DATA_SCOPE_ALL {
		t.Fatalf("wildcard authz got allowed=%v matched=%v scope=%v", allowed, matched, scope)
	}
	allowed, matched, scope = authorizeFromRules(rules, []string{"operator"}, "task.plan", "read")
	if !allowed || len(matched) != 1 || scope != ops.DataScope_DATA_SCOPE_TEAM {
		t.Fatalf("operator authz got allowed=%v matched=%v scope=%v", allowed, matched, scope)
	}
	allowed, _, _ = authorizeFromRules(rules, []string{"operator"}, "task.plan", "publish")
	if allowed {
		t.Fatal("operator should not be allowed to publish task plan")
	}
	allowed, _, _ = authorizeFromRules(rules, nil, "task.plan", "read")
	if allowed {
		t.Fatal("empty roles should be denied")
	}
}

func TestDefaultConsoleRolePermissions(t *testing.T) {
	if len(defaultConsoleRolePermissions) < 20 {
		t.Fatalf("expected baseline role permissions, got %d", len(defaultConsoleRolePermissions))
	}
	foundDual := false
	for _, perm := range defaultConsoleRolePermissions {
		if perm.resource == "task.plan" && perm.action == "publish" &&
			perm.approvalMode == int64(ops.ApprovalMode_APPROVAL_MODE_DUAL_CONTROL) {
			foundDual = true
		}
	}
	if !foundDual {
		t.Fatal("task.plan publish should require dual control")
	}
}
