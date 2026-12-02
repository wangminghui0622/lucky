package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GetMarketReportLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetMarketReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMarketReportLogic {
	return &GetMarketReportLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

type marketDailyRow struct {
	Date            string `gorm:"column:date"`
	Participants    int64  `gorm:"column:participants"`
	NewOrders       int64  `gorm:"column:new_orders"`
	AmountTotalFen  int64  `gorm:"column:amount_total_fen"`
	AmountNormalFen int64  `gorm:"column:amount_normal_fen"`
	AmountSampleFen int64  `gorm:"column:amount_sample_fen"`
}

func (l *GetMarketReportLogic) GetMarketReport(in *ops.MarketReportRequest) (*ops.MarketReportReply, error) {
	start, end, err := parseReportRange(in.StartDate, in.EndDate)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	var dbRows []marketDailyRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`
SELECT DATE_FORMAT(report_date, '%Y-%m-%d') AS date,
       participants, new_orders, amount_total_fen, amount_normal_fen, amount_sample_fen
FROM gacha_report.market_daily
WHERE tenant_id = ? AND report_date >= ? AND report_date <= ?
ORDER BY report_date`,
		authzTenant(l.ctx), reportDayKey(start), reportDayKey(end)).Scan(&dbRows).Error; err != nil {
		return nil, err
	}
	byDate := make(map[string]marketDailyRow, len(dbRows))
	for _, row := range dbRows {
		byDate[row.Date] = row
	}
	out := make([]*ops.MarketReportRow, 0)
	for _, day := range reportDaysAsc(start, end) {
		key := reportDayKey(day)
		row := byDate[key]
		out = append(out, &ops.MarketReportRow{
			Date:            key,
			Participants:    row.Participants,
			NewOrders:       row.NewOrders,
			AmountTotalFen:  row.AmountTotalFen,
			AmountNormalFen: row.AmountNormalFen,
			AmountSampleFen: row.AmountSampleFen,
		})
	}
	return &ops.MarketReportReply{Rows: out}, nil
}
