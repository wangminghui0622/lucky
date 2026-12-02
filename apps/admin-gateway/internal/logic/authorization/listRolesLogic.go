package authorization

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListRolesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListRolesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListRolesLogic {
	return &ListRolesLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListRolesLogic) ListRoles(req *types.ListRolesReq) (*types.ListRolesResp, error) {
	resp, err := l.svcCtx.OpsRpc.ListRoles(l.ctx, &ops.ListRolesRequest{TenantId: tenantOf(l.ctx, req.TenantId)})
	if err != nil {
		return nil, err
	}
	out := &types.ListRolesResp{Roles: make([]types.Role, 0, len(resp.Roles))}
	for _, role := range resp.Roles {
		out.Roles = append(out.Roles, toRole(role))
	}
	return out, nil
}
