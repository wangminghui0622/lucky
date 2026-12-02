package risk

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/base/base"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
)

type ClaimRiskCaseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewClaimRiskCaseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ClaimRiskCaseLogic {
	return &ClaimRiskCaseLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ClaimRiskCaseLogic) ClaimRiskCase(req *types.ClaimRiskCaseReq) (*types.RiskCaseTransition, error) {
	operationID := req.OperationId
	if operationID == "" {
		operationID = uuid.NewString()
	}
	reply, err := l.svcCtx.BaseRpc.ClaimRiskCase(l.ctx, &base.ClaimRiskCaseRequest{
		CaseId: req.CaseId, ActorId: riskActor(l.ctx), OperationId: operationID, TenantId: riskTenant(l.ctx),
	})
	if err != nil {
		return nil, err
	}
	out := toRiskTransition(reply)
	return &out, nil
}
