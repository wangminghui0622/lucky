package eligibility

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/base/base"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListPoliciesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListPoliciesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPoliciesLogic {
	return &ListPoliciesLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListPoliciesLogic) ListPolicies(req *types.ListPoliciesReq) (*types.ListPoliciesResp, error) {
	pageSize := uint32(req.PageSize)
	if pageSize == 0 {
		pageSize = 20
	}
	reply, err := l.svcCtx.BaseRpc.ListPolicies(l.ctx, &base.ListPoliciesRequest{
		TenantId:      eligibilityTenant(l.ctx, 0),
		AfterPolicyId: uint64(req.AfterPolicyId),
		PageSize:      pageSize,
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListPoliciesResp{
		Policies:          make([]types.EligibilityPolicyRecord, 0, len(reply.Policies)),
		NextAfterPolicyId: reply.NextAfterPolicyId,
	}
	for _, record := range reply.Policies {
		out.Policies = append(out.Policies, toPolicyRecord(record))
	}
	return out, nil
}
