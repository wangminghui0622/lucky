package eligibility

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/base/base"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreatePolicyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreatePolicyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePolicyLogic {
	return &CreatePolicyLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *CreatePolicyLogic) CreatePolicy(req *types.CreatePolicyReq) (*types.EligibilityPolicyRecord, error) {
	record, err := l.svcCtx.BaseRpc.CreatePolicyDraft(l.ctx, &base.CreatePolicyDraftRequest{
		TenantId:      eligibilityTenant(l.ctx, req.TenantId),
		Code:          req.Code,
		Name:          req.Name,
		Scene:         base.EligibilityScene(req.Scene),
		Combination:   base.RuleCombination(req.Combination),
		Rules:         toBaseRules(req.Rules),
		RequiredFacts: req.RequiredFacts,
	})
	if err != nil {
		return nil, err
	}
	out := toPolicyRecord(record)
	return &out, nil
}
