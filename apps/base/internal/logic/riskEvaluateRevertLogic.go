package logic

import (
	"context"

	"lucky/apps/base/base"
	"lucky/apps/base/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type RiskEvaluateRevertLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRiskEvaluateRevertLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RiskEvaluateRevertLogic {
	return &RiskEvaluateRevertLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// RiskEvaluateRevert keeps the legacy compatibility RPC wired to the same
// persisted risk decision path as RiskEvaluate.
func (l *RiskEvaluateRevertLogic) RiskEvaluateRevert(in *base.RiskEvaluateReq) (*base.RiskEvaluateResp, error) {
	return NewRiskEvaluateLogic(l.ctx, l.svcCtx).RiskEvaluate(in)
}
