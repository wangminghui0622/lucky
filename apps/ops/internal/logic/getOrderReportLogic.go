package logic

import (
	"context"
	"strconv"
	"strings"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GetOrderReportLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetOrderReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetOrderReportLogic {
	return &GetOrderReportLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

type orderReportRow struct {
	Date     string `gorm:"column:date"`
	UserID   int64  `gorm:"column:user_id"`
	Nickname string `gorm:"column:nickname"`
	CostFen  int64  `gorm:"column:cost_fen"`
}

func (l *GetOrderReportLogic) GetOrderReport(in *ops.OrderReportRequest) (*ops.OrderReportReply, error) {
	start, end, err := parseReportRange(in.StartDate, in.EndDate)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	where := []string{
		"o.tenant_id = ?",
		"o.payment_status = ?",
		"o.order_status IN (?, ?, ?)",
		"o.created_at >= ?",
		"o.created_at < ?",
	}
	args := []any{
		authzTenant(l.ctx), TradeOrderPaymentStatusPaid,
		TradeOrderStatusPaid, TradeOrderStatusDrawn, TradeOrderStatusGranted,
		start.UTC(), end.AddDate(0, 0, 1).UTC(),
	}

	if raw := strings.TrimSpace(in.UserId); raw != "" {
		if id, parseErr := strconv.ParseInt(raw, 10, 64); parseErr == nil {
			if id > 0 {
				where = append(where, "o.user_id = ?")
				args = append(args, id)
			} else {
				where = append(where, "1 = 0")
			}
		} else {
			where = append(where, "u.public_id = ?")
			args = append(args, raw)
		}
	}
	if raw := strings.TrimSpace(in.Nickname); raw != "" {
		where = append(where, "u.nickname LIKE ?")
		args = append(args, "%"+raw+"%")
	}
	if in.PhoneUserId > 0 {
		where = append(where, "o.user_id = ?")
		args = append(args, in.PhoneUserId)
	}

	query := `
SELECT DATE_FORMAT(DATE_ADD(o.created_at, INTERVAL 8 HOUR), '%Y-%m-%d') AS date,
       o.user_id AS user_id,
       COALESCE(MAX(u.nickname), '') AS nickname,
       COALESCE(SUM(o.amount_fen), 0) AS cost_fen
FROM gacha_trade.orders o
LEFT JOIN gacha_identity.user_users u ON u.id = o.user_id
WHERE ` + strings.Join(where, " AND ") + `
GROUP BY date, o.user_id
ORDER BY date DESC, o.user_id DESC`

	var rows []orderReportRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(query, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &ops.OrderReportReply{Rows: make([]*ops.OrderReportRow, 0, len(rows))}
	for _, row := range rows {
		out.Rows = append(out.Rows, &ops.OrderReportRow{
			Date: row.Date, UserId: row.UserID, Nickname: row.Nickname, CostFen: row.CostFen,
		})
	}
	return out, nil
}
