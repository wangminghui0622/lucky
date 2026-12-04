package repo

import (
	"context"
	"fmt"

	"lucky/apps/ops/internal/core"
	"lucky/apps/ops/ops"

	"gorm.io/gorm"
)

type AuthzStore struct {
	db *gorm.DB
}

func NewAuthzStore(db *gorm.DB) *AuthzStore {
	return &AuthzStore{db: db}
}

// LoadRulesForRoles 加载角色全部权限行并物化为授权规则。
// 初始管理员使用 resource/action = "*" 的通配权限，前端 allows() 支持通配节点。
func (s *AuthzStore) LoadRulesForRoles(ctx context.Context, tenantID uint64, roleCodes []string) ([]*core.AuthzRule, error) {
	if len(roleCodes) == 0 {
		return nil, nil
	}
	var rows []struct {
		Code      string
		Resource  string
		Action    string
		DataScope int64
	}
	err := s.db.WithContext(ctx).
		Table("`role_permissions` AS p").
		Select("r.code, p.resource, p.action, p.data_scope").
		Joins("JOIN `roles` AS r ON r.id = p.role_id AND r.enabled = ? AND r.tenant_id = ?", RoleStatusEnabled, tenantID).
		Where("r.code IN ?", roleCodes).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	rules := make([]*core.AuthzRule, 0, len(rows))
	for _, row := range rows {
		rules = append(rules, &core.AuthzRule{
			RuleID:    fmt.Sprintf("rbac.%s.%s.%s", row.Code, row.Resource, row.Action),
			RoleCodes: []string{row.Code},
			Resource:  row.Resource,
			Action:    row.Action,
			DataScope: ops.DataScope(row.DataScope),
		})
	}
	return rules, nil
}
