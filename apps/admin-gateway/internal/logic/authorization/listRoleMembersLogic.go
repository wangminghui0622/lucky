package authorization

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListRoleMembersLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListRoleMembersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListRoleMembersLogic {
	return &ListRoleMembersLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListRoleMembersLogic) ListRoleMembers(req *types.ListRoleMembersReq) (*types.ListRoleMembersResp, error) {
	resp, err := l.svcCtx.OpsRpc.ListRoleMembers(l.ctx, &ops.ListRoleMembersRequest{
		TenantId: tenantOf(l.ctx, req.TenantId), RoleId: req.RoleId,
		PageSize: req.PageSize, AfterPrincipalId: req.AfterPrincipalId,
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListRoleMembersResp{Members: make([]types.RoleMember, 0, len(resp.Members)), NextPrincipalId: resp.NextPrincipalId}
	for _, member := range resp.Members {
		out.Members = append(out.Members, types.RoleMember{PrincipalId: member.PrincipalId, DisplayName: member.DisplayName})
	}
	return out, nil
}
