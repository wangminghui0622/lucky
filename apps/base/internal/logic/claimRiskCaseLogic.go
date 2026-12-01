package logic

import (
	"context"

	"lucky/apps/base/base"
	"lucky/apps/base/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ClaimRiskCaseLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewClaimRiskCaseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ClaimRiskCaseLogic {
	return &ClaimRiskCaseLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ── 控制台：风控案件状态机（消息形状 risk）──
func (l *ClaimRiskCaseLogic) ClaimRiskCase(in *base.ClaimRiskCaseRequest) (*base.RiskCaseTransition, error) {
	// todo: add your logic here and delete this line

	return &base.RiskCaseTransition{}, nil
}
