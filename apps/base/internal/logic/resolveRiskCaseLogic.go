package logic

import (
	"context"

	"lucky/apps/base/base"
	"lucky/apps/base/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ResolveRiskCaseLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewResolveRiskCaseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResolveRiskCaseLogic {
	return &ResolveRiskCaseLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ResolveRiskCaseLogic) ResolveRiskCase(in *base.ResolveRiskCaseRequest) (*base.RiskCaseTransition, error) {
	// todo: add your logic here and delete this line

	return &base.RiskCaseTransition{}, nil
}
