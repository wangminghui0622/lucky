package logic

import (
	"context"
	"strconv"
	"strings"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListRechargeOrdersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListRechargeOrdersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListRechargeOrdersLogic {
	return &ListRechargeOrdersLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListRechargeOrdersLogic) ListRechargeOrders(in *ops.ListRechargeOrdersRequest) (*ops.ListRechargeOrdersReply, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	where := []string{"r.tenant_id=?"}
	args := []any{tenant}
	if keyword := strings.TrimSpace(in.Keyword); keyword != "" {
		if userID, err := strconv.ParseInt(keyword, 10, 64); err == nil {
			where = append(where, "r.user_id=?")
			args = append(args, userID)
		} else {
			where = append(where, "r.order_no LIKE ?")
			args = append(args, "%"+keyword+"%")
		}
	}
	if in.Status != StatusUnspecified {
		where = append(where, "r.status=?")
		args = append(args, in.Status)
	}
	if in.RechargeType != "" {
		where = append(where, "r.recharge_type=?")
		args = append(args, in.RechargeType)
	}
	if in.Platform != "" {
		where = append(where, "r.platform=?")
		args = append(args, in.Platform)
	}
	if payKeyword := strings.TrimSpace(in.PayKeyword); payKeyword != "" {
		where = append(where, "(r.pay_platform_order_id LIKE ? OR r.pay_platform_openid LIKE ?)")
		args = append(args, "%"+payKeyword+"%", "%"+payKeyword+"%")
	}
	if in.MinAmountFen > 0 {
		where = append(where, "r.amount_fen>=?")
		args = append(args, in.MinAmountFen)
	}
	if in.MaxAmountFen > 0 {
		where = append(where, "r.amount_fen<=?")
		args = append(args, in.MaxAmountFen)
	}
	timeColumn := "r.created_at"
	switch in.TimeField {
	case "completed":
		timeColumn = "r.completed_at"
	case "refunded":
		timeColumn = "r.refunded_at"
	}
	if in.StartAtUnixMillis > 0 {
		where = append(where, timeColumn+" IS NOT NULL AND "+timeColumn+">=?")
		args = append(args, time.UnixMilli(in.StartAtUnixMillis))
	}
	if in.EndAtUnixMillis > 0 {
		where = append(where, timeColumn+" IS NOT NULL AND "+timeColumn+"<=?")
		args = append(args, time.UnixMilli(in.EndAtUnixMillis))
	}
	page := int(in.Page)
	if page <= 0 {
		page = 1
	}
	pageSize := int(in.PageSize)
	if pageSize <= 0 {
		pageSize = 15
	}
	if pageSize > 100 {
		pageSize = 100
	}
	whereSQL := strings.Join(where, " AND ")
	base := ` FROM gacha_ops.admin_recharge_orders r
		LEFT JOIN gacha_identity.user_users u ON u.tenant_id=r.tenant_id AND u.id=r.user_id
		WHERE ` + whereSQL
	var total struct {
		Count int64 `gorm:"column:count"`
	}
	countArgs := append([]any{}, args...)
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT COUNT(*) AS count`+base, countArgs...).Scan(&total).Error; err != nil {
		return nil, err
	}
	var rows []rechargeOrderRow
	query := `SELECT r.id, r.order_no, r.user_id, COALESCE(u.nickname, '') AS nickname, r.amount_fen,
		r.credited_fen, r.discount_fen, r.platform, r.status, r.recharge_type, r.created_at,
		r.completed_at, r.refunded_at, r.refund_amount_fen, r.refund_order_no,
		r.pay_platform_order_id, r.pay_platform_openid, r.error_message` + base +
		` ORDER BY r.created_at DESC, r.id DESC LIMIT ? OFFSET ?`
	queryArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(query, queryArgs...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &ops.ListRechargeOrdersReply{Items: make([]*ops.RechargeOrder, 0, len(rows)), Total: uint64(total.Count)}
	for i := range rows {
		out.Items = append(out.Items, rows[i].toProto())
	}
	return out, nil
}
