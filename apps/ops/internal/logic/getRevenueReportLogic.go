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

type GetRevenueReportLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetRevenueReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRevenueReportLogic {
	return &GetRevenueReportLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

type revenueDailyRow struct {
	Date                   string `gorm:"column:date"`
	Registrations          int64  `gorm:"column:registrations"`
	ActiveUsers            int64  `gorm:"column:active_users"`
	NewActiveUsers         int64  `gorm:"column:new_active_users"`
	OldActiveUsers         int64  `gorm:"column:old_active_users"`
	ActiveUsers7d          int64  `gorm:"column:active_users_7d"`
	ActiveUsers15d         int64  `gorm:"column:active_users_15d"`
	Churn1dBps             int64  `gorm:"column:churn_1d_bps"`
	Churn3dBps             int64  `gorm:"column:churn_3d_bps"`
	PayAmountFen           int64  `gorm:"column:pay_amount_fen"`
	NewPayAmountFen        int64  `gorm:"column:new_pay_amount_fen"`
	OldPayAmountFen        int64  `gorm:"column:old_pay_amount_fen"`
	RefundAmountFen        int64  `gorm:"column:refund_amount_fen"`
	RefundUsers            int64  `gorm:"column:refund_users"`
	PayingUsers            int64  `gorm:"column:paying_users"`
	NewPayingUsers         int64  `gorm:"column:new_paying_users"`
	OldPayingUsers         int64  `gorm:"column:old_paying_users"`
	NetRevenueFen          int64  `gorm:"column:net_revenue_fen"`
	WechatPayFen           int64  `gorm:"column:wechat_pay_fen"`
	AlipayPayFen           int64  `gorm:"column:alipay_pay_fen"`
	HuifuPayFen            int64  `gorm:"column:huifu_pay_fen"`
	WechatGiftFen          int64  `gorm:"column:wechat_gift_fen"`
	AlipayGiftFen          int64  `gorm:"column:alipay_gift_fen"`
	HuifuGiftFen           int64  `gorm:"column:huifu_gift_fen"`
	WechatRefundFen        int64  `gorm:"column:wechat_refund_fen"`
	AlipayRefundFen        int64  `gorm:"column:alipay_refund_fen"`
	HuifuRefundFen         int64  `gorm:"column:huifu_refund_fen"`
	WechatGiftRefundFen    int64  `gorm:"column:wechat_gift_refund_fen"`
	AlipayGiftRefundFen    int64  `gorm:"column:alipay_gift_refund_fen"`
	HuifuGiftRefundFen     int64  `gorm:"column:huifu_gift_refund_fen"`
	TaxFen                 int64  `gorm:"column:tax_fen"`
	NewTaxFen              int64  `gorm:"column:new_tax_fen"`
	OldTaxFen              int64  `gorm:"column:old_tax_fen"`
	WalletBalanceFen       int64  `gorm:"column:wallet_balance_fen"`
	BonusBalanceFen        int64  `gorm:"column:bonus_balance_fen"`
	RedeemPointBalance     int64  `gorm:"column:redeem_point_balance"`
	LoyaltyPointBalance    int64  `gorm:"column:loyalty_point_balance"`
	PlatformCurrencyPayFen int64  `gorm:"column:platform_currency_pay_fen"`
}

func (l *GetRevenueReportLogic) GetRevenueReport(in *ops.RevenueReportRequest) (*ops.RevenueReportReply, error) {
	start, end, err := parseReportRange(in.StartDate, in.EndDate)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	rows, err := loadRevenueRows(l.ctx, l.svcCtx.DB, authzTenant(l.ctx), start, end)
	if err != nil {
		return nil, err
	}
	return &ops.RevenueReportReply{Rows: rows}, nil
}

func loadRevenueRows(ctx context.Context, db *gorm.DB, tenant uint64, start, end time.Time) ([]*ops.RevenueReportRow, error) {
	var dbRows []revenueDailyRow
	if err := db.WithContext(ctx).Raw(`
SELECT DATE_FORMAT(report_date, '%Y-%m-%d') AS date,
       registrations, active_users, new_active_users, old_active_users,
       active_users_7d, active_users_15d, churn_1d_bps, churn_3d_bps,
       pay_amount_fen, new_pay_amount_fen, old_pay_amount_fen,
       refund_amount_fen, refund_users, paying_users, new_paying_users, old_paying_users,
       net_revenue_fen, wechat_pay_fen, alipay_pay_fen, huifu_pay_fen,
       wechat_gift_fen, alipay_gift_fen, huifu_gift_fen,
       wechat_refund_fen, alipay_refund_fen, huifu_refund_fen,
       wechat_gift_refund_fen, alipay_gift_refund_fen, huifu_gift_refund_fen,
       tax_fen, new_tax_fen, old_tax_fen, wallet_balance_fen, bonus_balance_fen,
       redeem_point_balance, loyalty_point_balance, platform_currency_pay_fen
FROM gacha_report.revenue_daily
WHERE tenant_id = ? AND report_date >= ? AND report_date <= ?
ORDER BY report_date DESC`,
		tenant, reportDayKey(start), reportDayKey(end)).Scan(&dbRows).Error; err != nil {
		return nil, err
	}
	byDate := make(map[string]revenueDailyRow, len(dbRows))
	for _, row := range dbRows {
		byDate[row.Date] = row
	}
	out := make([]*ops.RevenueReportRow, 0, len(dbRows))
	for _, day := range reportDaysDesc(start, end) {
		key := reportDayKey(day)
		row := byDate[key]
		item := &ops.RevenueReportRow{
			Date:                   key,
			Registrations:          row.Registrations,
			ActiveUsers:            row.ActiveUsers,
			NewActiveUsers:         row.NewActiveUsers,
			OldActiveUsers:         row.OldActiveUsers,
			ActiveUsers_7D:         row.ActiveUsers7d,
			ActiveUsers_15D:        row.ActiveUsers15d,
			Churn_1DBps:            row.Churn1dBps,
			Churn_3DBps:            row.Churn3dBps,
			PayAmountFen:           row.PayAmountFen,
			NewPayAmountFen:        row.NewPayAmountFen,
			OldPayAmountFen:        row.OldPayAmountFen,
			RefundAmountFen:        row.RefundAmountFen,
			RefundUsers:            row.RefundUsers,
			PayingUsers:            row.PayingUsers,
			NewPayingUsers:         row.NewPayingUsers,
			OldPayingUsers:         row.OldPayingUsers,
			NetRevenueFen:          row.NetRevenueFen,
			WechatPayFen:           row.WechatPayFen,
			AlipayPayFen:           row.AlipayPayFen,
			HuifuPayFen:            row.HuifuPayFen,
			WechatGiftFen:          row.WechatGiftFen,
			AlipayGiftFen:          row.AlipayGiftFen,
			HuifuGiftFen:           row.HuifuGiftFen,
			WechatRefundFen:        row.WechatRefundFen,
			AlipayRefundFen:        row.AlipayRefundFen,
			HuifuRefundFen:         row.HuifuRefundFen,
			WechatGiftRefundFen:    row.WechatGiftRefundFen,
			AlipayGiftRefundFen:    row.AlipayGiftRefundFen,
			HuifuGiftRefundFen:     row.HuifuGiftRefundFen,
			TaxFen:                 row.TaxFen,
			NewTaxFen:              row.NewTaxFen,
			OldTaxFen:              row.OldTaxFen,
			WalletBalanceFen:       row.WalletBalanceFen,
			BonusBalanceFen:        row.BonusBalanceFen,
			RedeemPointBalance:     row.RedeemPointBalance,
			LoyaltyPointBalance:    row.LoyaltyPointBalance,
			PlatformCurrencyPayFen: row.PlatformCurrencyPayFen,
		}
		if item.ActiveUsers > 0 {
			item.ArpuFen = item.PayAmountFen / item.ActiveUsers
			item.PenetrationBps = item.PayingUsers * 10000 / item.ActiveUsers
			item.RevenueArpuFen = item.NetRevenueFen / item.ActiveUsers
		}
		if item.PayingUsers > 0 {
			item.ArppuFen = item.PayAmountFen / item.PayingUsers
		}
		if item.NewActiveUsers > 0 {
			item.ArpuNewFen = item.NewPayAmountFen / item.NewActiveUsers
			item.PenetrationNewBps = item.NewPayingUsers * 10000 / item.NewActiveUsers
		}
		if item.OldActiveUsers > 0 {
			item.ArpuOldFen = item.OldPayAmountFen / item.OldActiveUsers
			item.PenetrationOldBps = item.OldPayingUsers * 10000 / item.OldActiveUsers
		}
		if item.PayAmountFen > 0 {
			item.RefundRateBps = item.RefundAmountFen * 10000 / item.PayAmountFen
			item.RevenueRateBps = item.NetRevenueFen * 10000 / item.PayAmountFen
		}
		out = append(out, item)
	}
	return out, nil
}
