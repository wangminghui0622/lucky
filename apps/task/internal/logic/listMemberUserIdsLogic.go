package logic

import (
	"context"

	"lucky/apps/task/internal/svc"
	"lucky/apps/task/task"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListMemberUserIdsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListMemberUserIdsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListMemberUserIdsLogic {
	return &ListMemberUserIdsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListMemberUserIdsLogic) ListMemberUserIds(in *task.ListMemberUserIdsReq) (*task.ListMemberUserIdsResp, error) {
	tenant := int64(1)
	if value, err := tenantctx.FromContext(l.ctx); err == nil && value > 0 {
		tenant = int64(value)
	}
	limit := int(in.Limit)
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}
	var rows []struct {
		UserID int64 `gorm:"column:user_id"`
		Spend  int64 `gorm:"column:spend"`
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`
SELECT user_id, COALESCE(SUM(amount_fen), 0) AS spend
FROM gacha_trade.orders
WHERE tenant_id=? AND payment_status=? AND user_id>?
GROUP BY user_id
HAVING spend >= ? AND (? = 0 OR spend <= ?)
ORDER BY user_id ASC LIMIT ?`,
		tenant, tradePaymentStatusPaid, in.AfterUserId, in.MinSpendMinor,
		in.MaxSpendMinor, in.MaxSpendMinor, limit).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &task.ListMemberUserIdsResp{UserIds: make([]int64, 0, len(rows))}
	for _, row := range rows {
		out.UserIds = append(out.UserIds, row.UserID)
	}
	if len(rows) == limit {
		out.NextAfterUserId = rows[len(rows)-1].UserID
	}
	return out, nil
}
