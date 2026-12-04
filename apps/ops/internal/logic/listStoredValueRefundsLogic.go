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

type ListStoredValueRefundsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListStoredValueRefundsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListStoredValueRefundsLogic {
	return &ListStoredValueRefundsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListStoredValueRefundsLogic) ListStoredValueRefunds(in *ops.ListStoredValueRefundsRequest) (*ops.ListStoredValueRefundsReply, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	page := int(in.Page)
	if page <= 0 {
		page = 1
	}
	pageSize := int(in.PageSize)
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	where := "r.tenant_id=?"
	args := []any{tenant}
	if in.CreatedFromMillis > 0 {
		where += " AND r.created_at>=?"
		args = append(args, time.UnixMilli(in.CreatedFromMillis))
	}
	if in.CreatedToMillis > 0 {
		where += " AND r.created_at<?"
		args = append(args, time.UnixMilli(in.CreatedToMillis))
	}
	if in.RefundedFromMillis > 0 {
		where += " AND r.refunded_at>=?"
		args = append(args, time.UnixMilli(in.RefundedFromMillis))
	}
	if in.RefundedToMillis > 0 {
		where += " AND r.refunded_at<?"
		args = append(args, time.UnixMilli(in.RefundedToMillis))
	}
	if order := strings.TrimSpace(in.OrderId); order != "" {
		where += " AND r.order_no=?"
		args = append(args, order)
	}
	if userID := strings.TrimSpace(in.UserId); userID != "" {
		if parsed, err := strconv.ParseUint(userID, 10, 64); err == nil {
			where += " AND r.user_id=?"
			args = append(args, parsed)
		}
	}
	if in.AccountType != "" {
		where += " AND r.account_type=?"
		args = append(args, in.AccountType)
	}
	if in.Status != StatusUnspecified {
		where += " AND r.status=?"
		args = append(args, in.Status)
	}
	base := ` FROM gacha_assets.stored_value_refunds r
		LEFT JOIN gacha_identity.user_users u ON u.tenant_id=r.tenant_id AND u.id=r.user_id
		WHERE ` + where
	var total struct {
		Count int64 `gorm:"column:count"`
	}
	countArgs := append([]any{}, args...)
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT COUNT(*) AS count`+base, countArgs...).Scan(&total).Error; err != nil {
		return nil, err
	}
	var rows []struct {
		ID          uint64     `gorm:"column:id"`
		OrderNo     string     `gorm:"column:order_no"`
		UserID      uint64     `gorm:"column:user_id"`
		Nickname    string     `gorm:"column:nickname"`
		AmountFen   int64      `gorm:"column:amount_fen"`
		AccountType string     `gorm:"column:account_type"`
		AccountNo   string     `gorm:"column:account_no"`
		Status      int32      `gorm:"column:status"`
		RefundedAt  *time.Time `gorm:"column:refunded_at"`
		Remark      string     `gorm:"column:remark"`
		CreatedAt   time.Time  `gorm:"column:created_at"`
	}
	query := `SELECT r.id, r.order_no, r.user_id, COALESCE(u.nickname, '') AS nickname, r.amount_fen,
		r.account_type, r.account_no, r.status, r.refunded_at, r.remark, r.created_at` + base +
		` ORDER BY r.created_at DESC, r.id DESC LIMIT ? OFFSET ?`
	queryArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(query, queryArgs...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &ops.ListStoredValueRefundsReply{Items: make([]*ops.StoredValueRefund, 0, len(rows)), Total: uint64(total.Count)}
	for _, row := range rows {
		item := &ops.StoredValueRefund{
			Id: row.ID, OrderNo: row.OrderNo, UserId: row.UserID, Nickname: row.Nickname,
			AmountFen: row.AmountFen, AccountType: row.AccountType, AccountNo: row.AccountNo,
			Status: row.Status, Remark: row.Remark, CreatedAtUnixMillis: row.CreatedAt.UnixMilli(),
		}
		if row.RefundedAt != nil {
			item.RefundedAtUnixMillis = row.RefundedAt.UnixMilli()
		}
		out.Items = append(out.Items, item)
	}
	return out, nil
}
