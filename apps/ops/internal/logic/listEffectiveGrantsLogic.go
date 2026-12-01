package logic

import (
	"context"

	"lucky/apps/ops/internal/core"
	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ListEffectiveGrantsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListEffectiveGrantsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListEffectiveGrantsLogic {
	return &ListEffectiveGrantsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// ListEffectiveGrants 返回前端动态路由所需的权限节点。
func (l *ListEffectiveGrantsLogic) ListEffectiveGrants(in *ops.ListEffectiveGrantsRequest) (*ops.ListEffectiveGrantsReply, error) {
	if in.ActorId == 0 {
		return nil, status.Error(codes.InvalidArgument, "actor 必填")
	}
	tenantID := defaultTenant(in.TenantId)
	roleCodes := accountRoleCodes(l.ctx, l.svcCtx, tenantID, in.ActorId)
	rules, err := l.svcCtx.AuthzStore.LoadRulesForRoles(l.ctx, tenantID, roleCodes)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	grants, nodes := core.EffectiveGrants(rules, roleCodes)
	return &ops.ListEffectiveGrantsReply{Grants: grants, Nodes: nodes}, nil
}
