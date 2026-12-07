package risk

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/base/base"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListRiskPoliciesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListRiskPoliciesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListRiskPoliciesLogic {
	return &ListRiskPoliciesLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListRiskPoliciesLogic) ListRiskPolicies(_ *types.ListRiskPoliciesReq) (*types.ListRiskPoliciesResp, error) {
	reply, err := l.svcCtx.BaseRpc.ListRiskPolicies(l.ctx, &base.ListRiskPoliciesRequest{})
	if err != nil {
		return nil, err
	}
	out := &types.ListRiskPoliciesResp{Policies: make([]types.RiskPolicyVersionItem, 0, len(reply.Policies))}
	for _, policy := range reply.Policies {
		out.Policies = append(out.Policies, toRiskPolicyItem(policy))
	}
	return out, nil
}
