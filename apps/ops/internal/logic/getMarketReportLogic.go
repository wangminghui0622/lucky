package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetMarketReportLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetMarketReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMarketReportLogic {
	return &GetMarketReportLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 市场报表（读 gacha_report.market_daily；无数据日期补 0）
func (l *GetMarketReportLogic) GetMarketReport(in *ops.MarketReportRequest) (*ops.MarketReportReply, error) {
	// todo: add your logic here and delete this line

	return &ops.MarketReportReply{}, nil
}
