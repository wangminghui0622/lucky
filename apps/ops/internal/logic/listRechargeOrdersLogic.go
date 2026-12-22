package logic

import (
	"context"
	"strconv"
	"strings"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// syncRechargeOrders mirrors payment_orders and legacy recharge wallet ledgers
// into the admin_recharge_orders read model so admin sees real Alipay orders.
func (l *ListRechargeOrdersLogic) syncRechargeOrders() error {
	db := l.svcCtx.DB.WithContext(l.ctx)
	if err := db.Exec(`
INSERT INTO admin_recharge_orders
  (tenant_id, order_no, user_id, amount_fen, credited_fen, discount_fen, platform, status, recharge_type,
   created_at, completed_at, refund_amount_fen, refund_order_no, pay_platform_order_id, pay_platform_openid, error_message)
SELECT p.tenant_id, p.request_id, p.user_id, p.amount_fen,
  CASE WHEN p.status IN (2,5,6) THEN p.amount_fen ELSE 0 END,
  0,
  CASE p.method WHEN 2 THEN 'alipay' WHEN 3 THEN 'wechat' WHEN 4 THEN 'bank' ELSE 'wallet' END,
  CASE p.status WHEN 2 THEN 4 WHEN 0 THEN 1 WHEN 1 THEN 1 WHEN 3 THEN 6 WHEN 4 THEN 5 WHEN 5 THEN 7 WHEN 6 THEN 9 ELSE 1 END,
  CASE WHEN JSON_VALID(p.metadata_json) THEN COALESCE(JSON_UNQUOTE(JSON_EXTRACT(p.metadata_json, '$.biz')), '') ELSE '' END,
  p.created_at, p.paid_at, 0, '', p.provider_order_id, '', ''
FROM gacha_assets.payment_orders p
WHERE (CASE WHEN JSON_VALID(p.metadata_json) THEN LOWER(JSON_UNQUOTE(JSON_EXTRACT(p.metadata_json, '$.biz'))) ELSE '' END)
      IN ('miniapp_recharge','recharge','wallet_recharge','mock_recharge')
ON DUPLICATE KEY UPDATE
  credited_fen=VALUES(credited_fen),
  platform=VALUES(platform),
  status=CASE WHEN admin_recharge_orders.status IN (9,10,13,14) AND VALUES(status) IN (4,7)
              THEN admin_recharge_orders.status ELSE VALUES(status) END,
  recharge_type=VALUES(recharge_type),
  completed_at=COALESCE(VALUES(completed_at), admin_recharge_orders.completed_at),
  pay_platform_order_id=VALUES(pay_platform_order_id)`).Error; err != nil {
		return err
	}
	return db.Exec(`
INSERT IGNORE INTO admin_recharge_orders
  (tenant_id, order_no, user_id, amount_fen, credited_fen, discount_fen, platform, status, recharge_type,
   created_at, completed_at, refund_amount_fen, refund_order_no, pay_platform_order_id, pay_platform_openid, error_message)
SELECT l.tenant_id, l.request_id, l.user_id, l.amount_fen, l.amount_fen, 0,
  CASE WHEN l.biz_type = 'mock_recharge' THEN 'mock'
       ELSE CASE l.biz_type WHEN 'miniapp_recharge' THEN 'alipay' ELSE l.biz_type END END,
  4, l.biz_type, l.created_at, l.created_at, 0, '', '', '', ''
FROM gacha_assets.wallet_ledgers l
WHERE l.direction = 1 AND l.amount_fen > 0
  AND l.biz_type IN ('mock_recharge','miniapp_recharge','recharge','wallet_recharge')`).Error
}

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
	if err := l.syncRechargeOrders(); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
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
