package logic

import (
	"context"
	"fmt"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type GetRealtimeReportLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetRealtimeReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRealtimeReportLogic {
	return &GetRealtimeReportLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// realtimeBuckets 是实时报表的时间桶数量：24 小时 / 10 分钟 = 144。
const realtimeBuckets = 144

type realtimeBucketRow struct {
	Bucket int   `gorm:"column:b"`
	Count  int64 `gorm:"column:n"`
}

func (l *GetRealtimeReportLogic) GetRealtimeReport(in *ops.RealtimeReportRequest) (*ops.RealtimeReportReply, error) {
	now := time.Now().In(reportCST)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, reportCST)
	tomorrow := today.AddDate(0, 0, 1)
	yesterday := today.AddDate(0, 0, -1)
	tenant := authzTenant(l.ctx)
	summary, err := loadRealtimeSummary(l.ctx, l.svcCtx.DB, tenant, today, tomorrow)
	if err != nil {
		return nil, err
	}

	activeToday, err := queryRealtimeActive(l.ctx, l.svcCtx.DB, tenant, today.UTC(), tomorrow.UTC())
	if err != nil {
		return nil, err
	}
	activeYesterday, err := queryRealtimeActive(l.ctx, l.svcCtx.DB, tenant, yesterday.UTC(), today.UTC())
	if err != nil {
		return nil, err
	}
	participateToday, err := queryRealtimeParticipate(l.ctx, l.svcCtx.DB, tenant, today.UTC(), tomorrow.UTC())
	if err != nil {
		return nil, err
	}
	participateYesterday, err := queryRealtimeParticipate(l.ctx, l.svcCtx.DB, tenant, yesterday.UTC(), today.UTC())
	if err != nil {
		return nil, err
	}
	payToday, err := queryRealtimeSum(l.ctx, l.svcCtx.DB, `
SELECT FLOOR(TIME_TO_SEC(DATE_ADD(created_at, INTERVAL 8 HOUR)) / 600) AS b,
       COALESCE(SUM(amount_fen), 0) AS n
FROM gacha_trade.orders
WHERE tenant_id = ? AND payment_status = ? AND created_at >= ? AND created_at < ?
GROUP BY b`, tenant, TradeOrderPaymentStatusPaid, today.UTC(), tomorrow.UTC())
	if err != nil {
		return nil, err
	}
	payYesterday, err := queryRealtimeSum(l.ctx, l.svcCtx.DB, `
SELECT FLOOR(TIME_TO_SEC(DATE_ADD(created_at, INTERVAL 8 HOUR)) / 600) AS b,
       COALESCE(SUM(amount_fen), 0) AS n
FROM gacha_trade.orders
WHERE tenant_id = ? AND payment_status = ? AND created_at >= ? AND created_at < ?
GROUP BY b`, tenant, TradeOrderPaymentStatusPaid, yesterday.UTC(), today.UTC())
	if err != nil {
		return nil, err
	}
	rechargeToday, err := queryRealtimeSum(l.ctx, l.svcCtx.DB, `
SELECT FLOOR(TIME_TO_SEC(DATE_ADD(COALESCE(paid_at, created_at), INTERVAL 8 HOUR)) / 600) AS b,
       COALESCE(SUM(amount_fen), 0) AS n
FROM gacha_assets.payment_orders
WHERE tenant_id = ? AND status = ? AND COALESCE(paid_at, created_at) >= ? AND COALESCE(paid_at, created_at) < ?
GROUP BY b`, tenant, AssetsPaymentOrderStatusPaid, today.UTC(), tomorrow.UTC())
	if err != nil {
		return nil, err
	}
	rechargeYesterday, err := queryRealtimeSum(l.ctx, l.svcCtx.DB, `
SELECT FLOOR(TIME_TO_SEC(DATE_ADD(COALESCE(paid_at, created_at), INTERVAL 8 HOUR)) / 600) AS b,
       COALESCE(SUM(amount_fen), 0) AS n
FROM gacha_assets.payment_orders
WHERE tenant_id = ? AND status = ? AND COALESCE(paid_at, created_at) >= ? AND COALESCE(paid_at, created_at) < ?
GROUP BY b`, tenant, AssetsPaymentOrderStatusPaid, yesterday.UTC(), today.UTC())
	if err != nil {
		return nil, err
	}
	regToday, err := queryRealtimeCount(l.ctx, l.svcCtx.DB, `
SELECT FLOOR(TIME_TO_SEC(DATE_ADD(created_at, INTERVAL 8 HOUR)) / 600) AS b, COUNT(*) AS n
FROM gacha_identity.user_users
WHERE tenant_id = ? AND created_at >= ? AND created_at < ?
GROUP BY b`, tenant, today.UTC(), tomorrow.UTC())
	if err != nil {
		return nil, err
	}
	regYesterday, err := queryRealtimeCount(l.ctx, l.svcCtx.DB, `
SELECT FLOOR(TIME_TO_SEC(DATE_ADD(created_at, INTERVAL 8 HOUR)) / 600) AS b, COUNT(*) AS n
FROM gacha_identity.user_users
WHERE tenant_id = ? AND created_at >= ? AND created_at < ?
GROUP BY b`, tenant, yesterday.UTC(), today.UTC())
	if err != nil {
		return nil, err
	}

	summary.TodayRegistrations = sumBuckets(regToday)
	summary.TodayPayFen = sumBuckets(payToday)
	summary.TodayRechargeFen = sumBuckets(rechargeToday)

	charts := []*ops.RealtimeChart{
		{Title: "今日活跃用户", Series: []*ops.RealtimeSeries{
			{Name: "今日活跃用户", Kind: "count", Values: activeToday},
			{Name: "昨日活跃用户", Kind: "count", Values: activeYesterday},
		}},
		{Title: "今日参与用户", Series: []*ops.RealtimeSeries{
			{Name: "今日参与用户", Kind: "count", Values: participateToday},
			{Name: "昨日参与用户", Kind: "count", Values: participateYesterday},
		}},
		{Title: "累计付款金额", Series: []*ops.RealtimeSeries{
			{Name: "今日累计付款金额", Kind: "money", Values: cumulativeBuckets(payToday)},
			{Name: "昨日累计付款金额", Kind: "money", Values: cumulativeBuckets(payYesterday)},
		}},
		{Title: "累计充值金额", Series: []*ops.RealtimeSeries{
			{Name: "今日累计充值金额", Kind: "money", Values: cumulativeBuckets(rechargeToday)},
			{Name: "昨日累计充值金额", Kind: "money", Values: cumulativeBuckets(rechargeYesterday)},
		}},
		{Title: "今日注册", Series: []*ops.RealtimeSeries{
			{Name: "今日注册", Kind: "count", Values: regToday},
			{Name: "昨日注册", Kind: "count", Values: regYesterday},
		}},
		{Title: "累计注册", Series: []*ops.RealtimeSeries{
			{Name: "今日累计注册", Kind: "count", Values: cumulativeBuckets(regToday)},
			{Name: "昨日累计注册", Kind: "count", Values: cumulativeBuckets(regYesterday)},
		}},
	}
	labels := make([]string, realtimeBuckets)
	for i := 0; i < realtimeBuckets; i++ {
		labels[i] = fmt.Sprintf("%02d:%02d", i/6, (i%6)*10)
	}
	return &ops.RealtimeReportReply{Summary: summary, Labels: labels, Charts: charts}, nil
}

func loadRealtimeSummary(ctx context.Context, db *gorm.DB, tenant uint64, today, tomorrow time.Time) (*ops.RealtimeSummary, error) {
	var registrations struct {
		Count int64 `gorm:"column:count"`
	}
	if err := db.WithContext(ctx).Raw(`SELECT COUNT(*) AS count FROM gacha_identity.user_users WHERE tenant_id = ?`, tenant).
		Scan(&registrations).Error; err != nil {
		return nil, err
	}
	var pay struct {
		Users int64 `gorm:"column:users"`
		Fen   int64 `gorm:"column:fen"`
	}
	if err := db.WithContext(ctx).Raw(`
SELECT COUNT(DISTINCT user_id) AS users, COALESCE(SUM(amount_fen), 0) AS fen
FROM gacha_trade.orders WHERE tenant_id = ? AND payment_status = ?`, tenant, TradeOrderPaymentStatusPaid).Scan(&pay).Error; err != nil {
		return nil, err
	}
	var recharge struct {
		Users int64 `gorm:"column:users"`
		Fen   int64 `gorm:"column:fen"`
	}
	if err := db.WithContext(ctx).Raw(`
SELECT COUNT(DISTINCT user_id) AS users, COALESCE(SUM(amount_fen), 0) AS fen
FROM gacha_assets.payment_orders WHERE tenant_id = ? AND status = ?`, tenant, AssetsPaymentOrderStatusPaid).Scan(&recharge).Error; err != nil {
		return nil, err
	}
	var refund struct {
		Fen int64 `gorm:"column:fen"`
	}
	if err := db.WithContext(ctx).Raw(`
SELECT COALESCE(SUM(amount_fen), 0) AS fen FROM (
  SELECT amount_fen FROM gacha_assets.refunds WHERE tenant_id = ? AND status = ?
  UNION ALL
  SELECT amount_fen FROM gacha_assets.payment_orders WHERE tenant_id = ? AND status = ?
) x`, tenant, AssetsRefundStatusSucceeded, tenant, AssetsPaymentOrderStatusRefunded).Scan(&refund).Error; err != nil {
		return nil, err
	}
	out := &ops.RealtimeSummary{
		TotalRegistrations: registrations.Count,
		TotalPayingUsers:   pay.Users,
		TotalPayFen:        pay.Fen,
		TotalRechargeUsers: recharge.Users,
		TotalRechargeFen:   recharge.Fen,
		TotalRefundFen:     refund.Fen,
	}
	if out.TotalPayingUsers > 0 {
		out.ArppuFen = out.TotalPayFen / out.TotalPayingUsers
	}
	var todayStat struct {
		Registrations int64 `gorm:"column:registrations"`
		PayFen        int64 `gorm:"column:pay_fen"`
		RechargeFen   int64 `gorm:"column:recharge_fen"`
	}
	if err := db.WithContext(ctx).Raw(`
SELECT
  (SELECT COUNT(*) FROM gacha_identity.user_users WHERE tenant_id = ? AND created_at >= ? AND created_at < ?) AS registrations,
  (SELECT COALESCE(SUM(amount_fen), 0) FROM gacha_trade.orders WHERE tenant_id = ? AND payment_status = ? AND created_at >= ? AND created_at < ?) AS pay_fen,
  (SELECT COALESCE(SUM(amount_fen), 0) FROM gacha_assets.payment_orders WHERE tenant_id = ? AND status = ? AND COALESCE(paid_at, created_at) >= ? AND COALESCE(paid_at, created_at) < ?) AS recharge_fen`,
		tenant, today.UTC(), tomorrow.UTC(),
		tenant, TradeOrderPaymentStatusPaid, today.UTC(), tomorrow.UTC(),
		tenant, AssetsPaymentOrderStatusPaid, today.UTC(), tomorrow.UTC()).Scan(&todayStat).Error; err != nil {
		return nil, err
	}
	out.TodayRegistrations = todayStat.Registrations
	out.TodayPayFen = todayStat.PayFen
	out.TodayRechargeFen = todayStat.RechargeFen
	return out, nil
}

func queryRealtimeActive(ctx context.Context, db *gorm.DB, tenant uint64, start, end time.Time) ([]int64, error) {
	return queryRealtimeCount(ctx, db, `
SELECT b, COUNT(DISTINCT user_id) AS n FROM (
  SELECT FLOOR(TIME_TO_SEC(DATE_ADD(created_at, INTERVAL 8 HOUR)) / 600) AS b, user_id
  FROM gacha_trade.orders WHERE tenant_id = ? AND payment_status = ? AND created_at >= ? AND created_at < ?
  UNION ALL
  SELECT FLOOR(TIME_TO_SEC(DATE_ADD(COALESCE(paid_at, created_at), INTERVAL 8 HOUR)) / 600), user_id
  FROM gacha_assets.payment_orders WHERE tenant_id = ? AND status = ? AND COALESCE(paid_at, created_at) >= ? AND COALESCE(paid_at, created_at) < ?
  UNION ALL
  SELECT FLOOR(TIME_TO_SEC(DATE_ADD(updated_at, INTERVAL 8 HOUR)) / 600), user_id
  FROM gacha_assets.payment_orders WHERE tenant_id = ? AND status = ? AND updated_at >= ? AND updated_at < ?
) x GROUP BY b`,
		tenant, TradeOrderPaymentStatusPaid, start, end,
		tenant, AssetsPaymentOrderStatusPaid, start, end,
		tenant, AssetsPaymentOrderStatusRefunded, start, end)
}

func queryRealtimeParticipate(ctx context.Context, db *gorm.DB, tenant uint64, start, end time.Time) ([]int64, error) {
	return queryRealtimeCount(ctx, db, `
SELECT b, COUNT(DISTINCT user_id) AS n FROM (
  SELECT FLOOR(TIME_TO_SEC(DATE_ADD(created_at, INTERVAL 8 HOUR)) / 600) AS b, user_id
  FROM gacha_play.gashapon_records WHERE tenant_id = ? AND status = ? AND created_at >= ? AND created_at < ?
  UNION ALL
  SELECT FLOOR(TIME_TO_SEC(DATE_ADD(created_at, INTERVAL 8 HOUR)) / 600), user_id
  FROM gacha_play.infinite_records WHERE tenant_id = ? AND status = ? AND created_at >= ? AND created_at < ?
  UNION ALL
  SELECT FLOOR(TIME_TO_SEC(DATE_ADD(created_at, INTERVAL 8 HOUR)) / 600), user_id
  FROM gacha_play.match_records WHERE tenant_id = ? AND created_at >= ? AND created_at < ?
) x GROUP BY b`,
		tenant, GashaponRecordStatusDrawn, start, end,
		tenant, InfiniteRecordStatusDrawn, start, end,
		tenant, start, end)
}

func queryRealtimeSum(ctx context.Context, db *gorm.DB, query string, args ...any) ([]int64, error) {
	rows, err := scanBuckets(ctx, db, query, args...)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func queryRealtimeCount(ctx context.Context, db *gorm.DB, query string, args ...any) ([]int64, error) {
	return scanBuckets(ctx, db, query, args...)
}

func scanBuckets(ctx context.Context, db *gorm.DB, query string, args ...any) ([]int64, error) {
	var rows []realtimeBucketRow
	if err := db.WithContext(ctx).Raw(query, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]int64, realtimeBuckets)
	for _, row := range rows {
		if row.Bucket >= 0 && row.Bucket < realtimeBuckets {
			out[row.Bucket] = row.Count
		}
	}
	return out, nil
}

func sumBuckets(values []int64) int64 {
	var total int64
	for _, value := range values {
		total += value
	}
	return total
}

func cumulativeBuckets(values []int64) []int64 {
	out := make([]int64, len(values))
	var total int64
	for i, value := range values {
		total += value
		out[i] = total
	}
	return out
}
