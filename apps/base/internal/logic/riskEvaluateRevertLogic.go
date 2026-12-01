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

func (l *RiskEvaluateRevertLogic) RiskEvaluateRevert(in *base.RiskEvaluateReq) (*base.RiskEvaluateResp, error) {
	// todo: add your logic here and delete this line

	return &base.RiskEvaluateResp{}, nil
}
