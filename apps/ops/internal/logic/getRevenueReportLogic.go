package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetRevenueReportLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetRevenueReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRevenueReportLogic {
	return &GetRevenueReportLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 营收报表（读 gacha_report.revenue_daily；ops-rpc 定时聚合）
func (l *GetRevenueReportLogic) GetRevenueReport(in *ops.RevenueReportRequest) (*ops.RevenueReportReply, error) {
	// todo: add your logic here and delete this line

	return &ops.RevenueReportReply{}, nil
}
