package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryUserProfitCurveLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryUserProfitCurveLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryUserProfitCurveLogic {
	return &QueryUserProfitCurveLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *QueryUserProfitCurveLogic) QueryUserProfitCurve(in *ops.QueryUserProfitCurveRequest) (*ops.QueryUserProfitCurveReply, error) {
	// todo: add your logic here and delete this line

	return &ops.QueryUserProfitCurveReply{}, nil
}
