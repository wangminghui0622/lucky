package logic

import (
	"context"
	"strings"

	"lucky/apps/ops/internal/repo"
	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CreateRoleLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateRoleLogic {
	return &CreateRoleLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *CreateRoleLogic) CreateRole(in *ops.CreateRoleRequest) (*ops.Role, error) {
	tenant := authzTenant(l.ctx)
	if in.TenantId > 0 {
		tenant = in.TenantId
	}
	code := strings.TrimSpace(in.Code)
	name := strings.TrimSpace(in.Name)
	if code == "" || name == "" {
		return nil, status.Error(codes.InvalidArgument, "code and name required")
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("roles").Create(map[string]any{
		"tenant_id": tenant, "code": code, "name": name,
		"enabled": repo.RoleStatusEnabled, "version": 1, "created_by": 0,
	}).Error; err != nil {
		return nil, err
	}
	var row roleRow
	_ = l.svcCtx.DB.WithContext(l.ctx).Table("roles").
		Select("id, tenant_id, code, name, enabled, version, created_at, updated_at").
		Where("tenant_id = ? AND code = ?", tenant, code).
		Limit(1).
		Scan(&row).Error
	return toRole(&row, nil), nil
}
