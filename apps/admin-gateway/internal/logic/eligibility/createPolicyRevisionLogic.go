package eligibility

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/base/base"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreatePolicyRevisionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreatePolicyRevisionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePolicyRevisionLogic {
	return &CreatePolicyRevisionLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *CreatePolicyRevisionLogic) CreatePolicyRevision(req *types.CreatePolicyRevisionReq) (*types.EligibilityPolicyRecord, error) {
	record, err := l.svcCtx.BaseRpc.CreatePolicyRevision(l.ctx, &base.CreatePolicyRevisionRequest{
		TenantId:              eligibilityTenant(l.ctx, req.TenantId),
		PolicyId:              uint64(req.PolicyId),
		Name:                  req.Name,
		Scene:                 base.EligibilityScene(req.Scene),
		Combination:           base.RuleCombination(req.Combination),
		Rules:                 toBaseRules(req.Rules),
		RequiredFacts:         req.RequiredFacts,
		ExpectedLatestVersion: req.ExpectedLatestVersion,
	})
	if err != nil {
		return nil, err
	}
	out := toPolicyRecord(record)
	return &out, nil
}
