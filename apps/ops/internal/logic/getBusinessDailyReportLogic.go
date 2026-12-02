package logic

import (
	"context"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type GetBusinessDailyReportLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetBusinessDailyReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetBusinessDailyReportLogic {
	return &GetBusinessDailyReportLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

type businessDailyRow struct {
	Date                      string `gorm:"column:date"`
	Registrations             int64  `gorm:"column:registrations"`
	ActiveUsers               int64  `gorm:"column:active_users"`
	PayingUsers               int64  `gorm:"column:paying_users"`
	RefundableFen             int64  `gorm:"column:refundable_fen"`
	BalanceFen                int64  `gorm:"column:balance_fen"`
	InventoryValueFen         int64  `gorm:"column:inventory_value_fen"`
	DrawCount                 int64  `gorm:"column:draw_count"`
	DrawAmountFen             int64  `gorm:"column:draw_amount_fen"`
	PrizeAmountFen            int64  `gorm:"column:prize_amount_fen"`
	TotalReceivedFen          int64  `gorm:"column:total_received_fen"`
	TotalRechargeFen          int64  `gorm:"column:total_recharge_fen"`
	AlipayRechargeFen         int64  `gorm:"column:alipay_recharge_fen"`
	HuifuRechargeFen          int64  `gorm:"column:huifu_recharge_fen"`
	AlipayRefundFen           int64  `gorm:"column:alipay_refund_fen"`
	HuifuRefundFen            int64  `gorm:"column:huifu_refund_fen"`
	RechargeOriginalRefundFen int64  `gorm:"column:recharge_original_refund_fen"`
	UserRefundFen             int64  `gorm:"column:user_refund_fen"`
}

type businessSummaryRow struct {
	Registrations             int64 `gorm:"column:registrations"`
	DrawCount                 int64 `gorm:"column:draw_count"`
	DrawAmountFen             int64 `gorm:"column:draw_amount_fen"`
	PrizeAmountFen            int64 `gorm:"column:prize_amount_fen"`
	TotalReceivedFen          int64 `gorm:"column:total_received_fen"`
	TotalRechargeFen          int64 `gorm:"column:total_recharge_fen"`
	AlipayRechargeFen         int64 `gorm:"column:alipay_recharge_fen"`
	HuifuRechargeFen          int64 `gorm:"column:huifu_recharge_fen"`
	AlipayRefundFen           int64 `gorm:"column:alipay_refund_fen"`
	HuifuRefundFen            int64 `gorm:"column:huifu_refund_fen"`
	RechargeOriginalRefundFen int64 `gorm:"column:recharge_original_refund_fen"`
	UserRefundFen             int64 `gorm:"column:user_refund_fen"`
}

func (l *GetBusinessDailyReportLogic) GetBusinessDailyReport(in *ops.BusinessDailyReportRequest) (*ops.BusinessDailyReportReply, error) {
	start, end, err := parseReportRange(in.StartDate, in.EndDate)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	tenant := authzTenant(l.ctx)
	summary, err := loadBusinessSummary(l.ctx, l.svcCtx.DB, tenant, time.Date(2000, 1, 1, 0, 0, 0, 0, reportCST), end)
	if err != nil {
		return nil, err
	}
	monthStart := time.Date(end.Year(), end.Month(), 1, 0, 0, 0, 0, reportCST)
	month, err := loadBusinessSummary(l.ctx, l.svcCtx.DB, tenant, monthStart, end)
	if err != nil {
		return nil, err
	}
	rows, err := loadBusinessRows(l.ctx, l.svcCtx.DB, tenant, start, end)
	if err != nil {
		return nil, err
	}
	return &ops.BusinessDailyReportReply{Summary: summary, Month: month, Rows: rows}, nil
}

func loadBusinessSummary(ctx context.Context, db *gorm.DB, tenant uint64, start, end time.Time) (*ops.BusinessDailySummary, error) {
	var row businessSummaryRow
	if err := db.WithContext(ctx).Raw(`
SELECT COALESCE(SUM(registrations), 0) AS registrations,
       COALESCE(SUM(draw_count), 0) AS draw_count,
       COALESCE(SUM(draw_amount_fen), 0) AS draw_amount_fen,
       COALESCE(SUM(prize_amount_fen), 0) AS prize_amount_fen,
       COALESCE(SUM(total_received_fen), 0) AS total_received_fen,
       COALESCE(SUM(total_recharge_fen), 0) AS total_recharge_fen,
       COALESCE(SUM(alipay_recharge_fen), 0) AS alipay_recharge_fen,
       COALESCE(SUM(huifu_recharge_fen), 0) AS huifu_recharge_fen,
       COALESCE(SUM(alipay_refund_fen), 0) AS alipay_refund_fen,
       COALESCE(SUM(huifu_refund_fen), 0) AS huifu_refund_fen,
       COALESCE(SUM(recharge_original_refund_fen), 0) AS recharge_original_refund_fen,
       COALESCE(SUM(user_refund_fen), 0) AS user_refund_fen
FROM gacha_report.business_daily
WHERE tenant_id = ? AND report_date >= ? AND report_date <= ?`,
		tenant, reportDayKey(start), reportDayKey(end)).Scan(&row).Error; err != nil {
		return nil, err
	}
	var payers struct {
		Count int64 `gorm:"column:count"`
	}
	if err := db.WithContext(ctx).Raw(`
SELECT COUNT(DISTINCT user_id) AS count FROM gacha_report.business_daily_payer
WHERE tenant_id = ? AND report_date >= ? AND report_date <= ?`,
		tenant, reportDayKey(start), reportDayKey(end)).Scan(&payers).Error; err != nil {
		return nil, err
	}
	out := &ops.BusinessDailySummary{
		Registrations:             row.Registrations,
		PayingUsers:               payers.Count,
		DrawCount:                 row.DrawCount,
		DrawAmountFen:             row.DrawAmountFen,
		PrizeAmountFen:            row.PrizeAmountFen,
		TotalReceivedFen:          row.TotalReceivedFen,
		TotalRechargeFen:          row.TotalRechargeFen,
		AlipayRechargeFen:         row.AlipayRechargeFen,
		HuifuRechargeFen:          row.HuifuRechargeFen,
		AlipayRefundFen:           row.AlipayRefundFen,
		HuifuRefundFen:            row.HuifuRefundFen,
		RechargeOriginalRefundFen: row.RechargeOriginalRefundFen,
		UserRefundFen:             row.UserRefundFen,
	}
	out.GrossProfitFen = out.DrawAmountFen - out.PrizeAmountFen
	out.GrossMarginBps = reportRateBps(out.GrossProfitFen, out.DrawAmountFen)
	out.TotalRefundFen = out.RechargeOriginalRefundFen + out.UserRefundFen
	out.RechargeMinusRefundFen = out.TotalRechargeFen - out.TotalRefundFen
	out.RefundRateBps = reportRateBps(out.TotalRefundFen, out.TotalRechargeFen)
	return out, nil
}

func loadBusinessRows(ctx context.Context, db *gorm.DB, tenant uint64, start, end time.Time) ([]*ops.BusinessDailyRow, error) {
	var dbRows []businessDailyRow
	if err := db.WithContext(ctx).Raw(`
SELECT DATE_FORMAT(report_date, '%Y-%m-%d') AS date,
       registrations, active_users, paying_users, refundable_fen, balance_fen, inventory_value_fen,
       draw_count, draw_amount_fen, prize_amount_fen, total_received_fen, total_recharge_fen,
       alipay_recharge_fen, huifu_recharge_fen, alipay_refund_fen, huifu_refund_fen,
       recharge_original_refund_fen, user_refund_fen
FROM gacha_report.business_daily
WHERE tenant_id = ? AND report_date >= ? AND report_date <= ?
ORDER BY report_date DESC`,
		tenant, reportDayKey(start), reportDayKey(end)).Scan(&dbRows).Error; err != nil {
		return nil, err
	}
	byDate := make(map[string]businessDailyRow, len(dbRows))
	for _, row := range dbRows {
		byDate[row.Date] = row
	}
	out := make([]*ops.BusinessDailyRow, 0, len(dbRows))
	for _, day := range reportDaysDesc(start, end) {
		key := reportDayKey(day)
		row := byDate[key]
		item := &ops.BusinessDailyRow{
			Date:                      key,
			Registrations:             row.Registrations,
			ActiveUsers:               row.ActiveUsers,
			PayingUsers:               row.PayingUsers,
			RefundableFen:             row.RefundableFen,
			BalanceFen:                row.BalanceFen,
			InventoryValueFen:         row.InventoryValueFen,
			DrawCount:                 row.DrawCount,
			DrawAmountFen:             row.DrawAmountFen,
			PrizeAmountFen:            row.PrizeAmountFen,
			TotalReceivedFen:          row.TotalReceivedFen,
			TotalRechargeFen:          row.TotalRechargeFen,
			AlipayRechargeFen:         row.AlipayRechargeFen,
			HuifuRechargeFen:          row.HuifuRechargeFen,
			AlipayRefundFen:           row.AlipayRefundFen,
			HuifuRefundFen:            row.HuifuRefundFen,
			RechargeOriginalRefundFen: row.RechargeOriginalRefundFen,
			UserRefundFen:             row.UserRefundFen,
		}
		item.GrossProfitFen = item.DrawAmountFen - item.PrizeAmountFen
		item.GrossMarginBps = reportRateBps(item.GrossProfitFen, item.DrawAmountFen)
		item.TotalRefundFen = item.RechargeOriginalRefundFen + item.UserRefundFen
		item.RechargeMinusRefundFen = item.TotalRechargeFen - item.TotalRefundFen
		item.RefundRateBps = reportRateBps(item.TotalRefundFen, item.TotalRechargeFen)
		out = append(out, item)
	}
	return out, nil
}
