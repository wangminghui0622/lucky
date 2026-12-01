package core

import (
	"sort"

	"lucky/apps/ops/ops"
)

// AuthzRule 由 role_permissions 行物化而来。控制台的 allow 规则只做资源/动作匹配；
// 条件表达式与字段投影暂未纳入最小实现。
type AuthzRule struct {
	RuleID    string
	RoleCodes []string
	Resource  string
	Action    string
	DataScope ops.DataScope
}

// EffectiveGrants 返回有效授权与按资源分组的权限节点。
// resource/action 为 "*" 时保留通配，前端 allows() 原生支持通配节点。
func EffectiveGrants(rules []*AuthzRule, roleCodes []string) ([]*ops.PermissionGrant, []*ops.PermissionNode) {
	roles := stringSet(roleCodes)
	grants := make([]*ops.PermissionGrant, 0, len(rules))
	for _, rule := range rules {
		if rule == nil || !ruleMatchesRoles(rule, roles) {
			continue
		}
		grants = append(grants, &ops.PermissionGrant{
			Resource: rule.Resource, Action: rule.Action, DataScope: rule.DataScope, RuleId: rule.RuleID,
		})
	}
	sort.SliceStable(grants, func(i, j int) bool {
		if grants[i].Resource == grants[j].Resource {
			return grants[i].Action < grants[j].Action
		}
		return grants[i].Resource < grants[j].Resource
	})
	return grants, groupNodes(grants)
}

func ruleMatchesRoles(rule *AuthzRule, roles map[string]struct{}) bool {
	if len(rule.RoleCodes) == 0 {
		return true
	}
	for _, role := range rule.RoleCodes {
		if role == "*" {
			return true
		}
		if _, ok := roles[role]; ok {
			return true
		}
	}
	return false
}

func groupNodes(grants []*ops.PermissionGrant) []*ops.PermissionNode {
	order := make([]string, 0)
	byResource := map[string]*ops.PermissionNode{}
	for _, grant := range grants {
		node := byResource[grant.Resource]
		if node == nil {
			node = &ops.PermissionNode{Resource: grant.Resource, DataScope: grant.DataScope}
			byResource[grant.Resource] = node
			order = append(order, grant.Resource)
		}
		node.Actions = append(node.Actions, grant.Action)
		if grant.DataScope != 0 && (node.DataScope == 0 || grant.DataScope < node.DataScope) {
			node.DataScope = grant.DataScope
		}
	}
	nodes := make([]*ops.PermissionNode, 0, len(order))
	for _, resource := range order {
		nodes = append(nodes, byResource[resource])
	}
	return nodes
}

func stringSet(in []string) map[string]struct{} {
	out := map[string]struct{}{}
	for _, v := range in {
		out[v] = struct{}{}
	}
	return out
}
