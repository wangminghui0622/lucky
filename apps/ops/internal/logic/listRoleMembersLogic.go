package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListRoleMembersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListRoleMembersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListRoleMembersLogic {
	return &ListRoleMembersLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListRoleMembersLogic) ListRoleMembers(in *ops.ListRoleMembersRequest) (*ops.ListRoleMembersReply, error) {
	tenant := authzTenant(l.ctx)
	if in.TenantId > 0 {
		tenant = in.TenantId
	}
	pageSize := in.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 50
	}
	var rows []struct {
		PrincipalID uint64 `gorm:"column:principal_id"`
		DisplayName string `gorm:"column:display_name"`
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("principal_roles AS pr").
		Select("pr.account_id AS principal_id, COALESCE(a.display_name, '') AS display_name").
		Joins("LEFT JOIN console_accounts a ON a.id = pr.account_id AND a.tenant_id = pr.tenant_id").
		Where("pr.tenant_id = ? AND pr.role_id = ? AND pr.account_id > ?", tenant, in.RoleId, in.AfterPrincipalId).
		Order("pr.account_id").
		Limit(int(pageSize)).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &ops.ListRoleMembersReply{Members: make([]*ops.RoleMember, 0, len(rows))}
	for _, row := range rows {
		out.Members = append(out.Members, &ops.RoleMember{PrincipalId: row.PrincipalID, DisplayName: row.DisplayName})
	}
	if len(rows) == int(pageSize) {
		out.NextPrincipalId = rows[len(rows)-1].PrincipalID
	}
	return out, nil
}
