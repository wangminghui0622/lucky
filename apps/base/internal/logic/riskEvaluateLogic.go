package logic

import (
	"context"

	"lucky/apps/base/base"
	"lucky/apps/base/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type RiskEvaluateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRiskEvaluateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RiskEvaluateLogic {
	return &RiskEvaluateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *RiskEvaluateLogic) RiskEvaluate(in *base.RiskEvaluateReq) (*base.RiskEvaluateResp, error) {
	// todo: add your logic here and delete this line

	return &base.RiskEvaluateResp{}, nil
}
