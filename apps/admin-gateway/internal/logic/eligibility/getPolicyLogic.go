package eligibility

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/base/base"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetPolicyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetPolicyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPolicyLogic {
	return &GetPolicyLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetPolicyLogic) GetPolicy(req *types.GetPolicyReq) (*types.EligibilityPolicyRecord, error) {
	record, err := l.svcCtx.BaseRpc.GetPolicy(l.ctx, &base.GetPolicyRequest{
		TenantId: eligibilityTenant(l.ctx, 0),
		PolicyId: uint64(req.PolicyId),
		Version:  uint64(req.Version),
	})
	if err != nil {
		return nil, err
	}
	out := toPolicyRecord(record)
	return &out, nil
}
