package risk

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/base/base"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
)

type ResolveRiskCaseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewResolveRiskCaseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResolveRiskCaseLogic {
	return &ResolveRiskCaseLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ResolveRiskCaseLogic) ResolveRiskCase(req *types.ResolveRiskCaseReq) (*types.RiskCaseTransition, error) {
	operationID := req.OperationId
	if operationID == "" {
		operationID = uuid.NewString()
	}
	reply, err := l.svcCtx.BaseRpc.ResolveRiskCase(l.ctx, &base.ResolveRiskCaseRequest{
		CaseId: req.CaseId, ActorId: riskActor(l.ctx), OperationId: operationID,
		Status: parseRiskStatus(req.Status), ResolutionCode: req.ResolutionCode, TenantId: riskTenant(l.ctx),
	})
	if err != nil {
		return nil, err
	}
	out := toRiskTransition(reply)
	return &out, nil
}
