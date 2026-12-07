package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PutPrincipalRolesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPutPrincipalRolesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PutPrincipalRolesLogic {
	return &PutPrincipalRolesLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *PutPrincipalRolesLogic) PutPrincipalRoles(in *ops.PutPrincipalRolesRequest) (*ops.PrincipalRoles, error) {
	tenant := authzTenant(l.ctx)
	if in.TenantId > 0 {
		tenant = in.TenantId
	}
	err := l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("principal_roles").
			Where("tenant_id = ? AND account_id = ?", tenant, in.PrincipalId).
			Delete(map[string]any{}).Error; err != nil {
			return err
		}
		for _, roleID := range in.RoleIds {
			if err := tx.Table("principal_roles").
				Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{
					"account_id": gorm.Expr("VALUES(account_id)"),
				})}).
				Create(map[string]any{
					"account_id": in.PrincipalId, "role_id": roleID, "tenant_id": tenant,
				}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &ops.PrincipalRoles{
		PrincipalId: in.PrincipalId, TenantId: tenant, Version: 1, RoleIds: in.RoleIds,
	}, nil
}
