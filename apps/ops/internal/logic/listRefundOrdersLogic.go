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

type ListRefundOrdersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListRefundOrdersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListRefundOrdersLogic {
	return &ListRefundOrdersLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListRefundOrdersLogic) ListRefundOrders(in *ops.ListRefundOrdersRequest) (*ops.ListRefundOrdersReply, error) {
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
			where = append(where, "(r.order_no LIKE ? OR r.real_name LIKE ? OR r.alipay_account LIKE ?)")
			args = append(args, "%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
		}
	}
	if in.AuditRemark != "" {
		where = append(where, "(r.audit_remark LIKE ? OR r.error_message LIKE ?)")
		args = append(args, "%"+in.AuditRemark+"%", "%"+in.AuditRemark+"%")
	}
	if in.Status != StatusUnspecified {
		where = append(where, "r.status=?")
		args = append(args, in.Status)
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
	if in.TimeField == "completed" {
		timeColumn = "r.completed_at"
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
	base := ` FROM gacha_ops.admin_refund_orders r
		LEFT JOIN gacha_identity.user_users u ON u.tenant_id=r.tenant_id AND u.id=r.user_id
		WHERE ` + strings.Join(where, " AND ")
	var total struct {
		Count int64 `gorm:"column:count"`
	}
	countArgs := append([]any{}, args...)
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT COUNT(*) AS count`+base, countArgs...).Scan(&total).Error; err != nil {
		return nil, err
	}
	var rows []refundOrderRow
	query := `SELECT r.id, r.order_no, COALESCE(r.business_type, '') AS business_type,
		r.user_id, COALESCE(u.nickname, '') AS nickname, r.real_name,
		r.alipay_account, r.amount_fen, r.status, r.created_at, r.completed_at, r.third_party_order_id,
		r.refund_merchant_id, r.auditor, r.finance_auditor, r.audit_remark,
		COALESCE(r.apply_reason, '') AS apply_reason, r.error_message,
		COALESCE(NULLIF(r.source, ''), 'user') AS source, r.auto_approved,
		r.auto_approved_at, r.auto_approve_at, COALESCE(r.auto_mode, '') AS auto_mode,
		r.wallet_state, r.wallet_clawback, r.attempt_no` + base +
		` ORDER BY r.created_at DESC, r.id DESC LIMIT ? OFFSET ?`
	queryArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(query, queryArgs...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &ops.ListRefundOrdersReply{Items: make([]*ops.RefundOrder, 0, len(rows)), Total: uint64(total.Count)}
	for i := range rows {
		out.Items = append(out.Items, rows[i].toProto())
	}
	return out, nil
}
