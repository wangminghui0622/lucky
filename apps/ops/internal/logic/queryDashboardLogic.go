package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryDashboardLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryDashboardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryDashboardLogic {
	return &QueryDashboardLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *QueryDashboardLogic) QueryDashboard(in *ops.QueryDashboardRequest) (*ops.QueryDashboardReply, error) {
	// todo: add your logic here and delete this line

	return &ops.QueryDashboardReply{}, nil
}
