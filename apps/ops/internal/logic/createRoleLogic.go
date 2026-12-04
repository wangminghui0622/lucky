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
	if err := l.svcCtx.DB.WithContext(l.ctx).Exec(`INSERT INTO roles (tenant_id, code, name, enabled, version, created_by)
		VALUES (?, ?, ?, ?, 1, 0)`, tenant, code, name, repo.RoleStatusEnabled).Error; err != nil {
		return nil, err
	}
	var row roleRow
	_ = l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT id, tenant_id, code, name, enabled, version, created_at, updated_at
		FROM roles WHERE tenant_id=? AND code=?`, tenant, code).Scan(&row).Error
	return toRole(&row, nil), nil
}
