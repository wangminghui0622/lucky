package logic

import (
	"context"

	"lucky/apps/base/base"
	"lucky/apps/base/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type EvaluatePolicyRevertLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewEvaluatePolicyRevertLogic(ctx context.Context, svcCtx *svc.ServiceContext) *EvaluatePolicyRevertLogic {
	return &EvaluatePolicyRevertLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// EvaluatePolicyRevert keeps the legacy compatibility RPC wired to the same
// persisted eligibility evaluation path as EvaluatePolicy.
func (l *EvaluatePolicyRevertLogic) EvaluatePolicyRevert(in *base.EvaluatePolicyReq) (*base.EvaluatePolicyResp, error) {
	return NewEvaluatePolicyLogic(l.ctx, l.svcCtx).EvaluatePolicy(in)
}
