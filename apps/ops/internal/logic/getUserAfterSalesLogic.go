package logic

import (
	"context"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	defaultAfterSaleLimitFen   int64 = 500000
	defaultAfterSaleLimitCount int64 = 10
)

type userAfterSaleLedgerRow struct {
	RequestID    string    `gorm:"column:request_id"`
	AmountFen    int64     `gorm:"column:amount_fen"`
	BusinessType string    `gorm:"column:business_type"`
	CreatedAt    time.Time `gorm:"column:created_at"`
}

type userAfterSaleRefundRow struct {
	ID             uint64     `gorm:"column:id"`
	OrderNo        string     `gorm:"column:order_no"`
	AmountFen      int64      `gorm:"column:amount_fen"`
	Status         int32      `gorm:"column:status"`
	ApplyReason    string     `gorm:"column:apply_reason"`
	AuditRemark    string     `gorm:"column:audit_remark"`
	ErrorMessage   string     `gorm:"column:error_message"`
	Source         string     `gorm:"column:source"`
	AutoApproved   int32      `gorm:"column:auto_approved"`
	AutoApproveAt  *time.Time `gorm:"column:auto_approve_at"`
	AutoApprovedAt *time.Time `gorm:"column:auto_approved_at"`
	CreatedAt      time.Time  `gorm:"column:created_at"`
	CompletedAt    *time.Time `gorm:"column:completed_at"`
}

type afterSaleLimits struct {
	RawFen     int64
	RawCount   int64
	UsedAmount int64
	UsedCount  int64
	LimitFen   int64
	LimitCount int64
}

func loadUserAfterSaleLimits(ctx context.Context, svcCtx *svc.ServiceContext, tenant, userID uint64) (afterSaleLimits, error) {
	out := afterSaleLimits{LimitFen: defaultAfterSaleLimitFen, LimitCount: defaultAfterSaleLimitCount}
	var profile struct {
		RefundLimitFen   int64 `gorm:"column:refund_limit_fen"`
		RefundLimitCount int64 `gorm:"column:refund_limit_count"`
	}
	if err := svcCtx.DB.WithContext(ctx).Raw(`SELECT refund_limit_fen, refund_limit_count
		FROM gacha_identity.user_finance_settings WHERE tenant_id = ? AND user_id = ? LIMIT 1`,
		tenant, userID).Scan(&profile).Error; err != nil {
		return out, status.Error(codes.Internal, "读取售后额度失败")
	}
	out.RawFen = profile.RefundLimitFen
	out.RawCount = profile.RefundLimitCount
	if out.RawFen > 0 {
		out.LimitFen = out.RawFen
	}
	if out.RawCount > 0 {
		out.LimitCount = out.RawCount
	}
	var used struct {
		Count  int64 `gorm:"column:count"`
		Amount int64 `gorm:"column:amount"`
	}
	if err := svcCtx.DB.WithContext(ctx).Raw(`SELECT COUNT(*) AS count, COALESCE(SUM(amount_fen), 0) AS amount
		FROM admin_refund_orders WHERE tenant_id = ? AND user_id = ? AND status IN (1,2,3,5,6)
		  AND COALESCE(NULLIF(source, ''), 'user') = 'user'`,
		tenant, userID).Scan(&used).Error; err != nil {
		return out, status.Error(codes.Internal, "读取售后记录失败")
	}
	out.UsedCount = used.Count
	out.UsedAmount = used.Amount
	return out, nil
}

type GetUserAfterSalesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetUserAfterSalesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserAfterSalesLogic {
	return &GetUserAfterSalesLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetUserAfterSalesLogic) GetUserAfterSales(in *ops.GetUserAfterSalesRequest) (*ops.GetUserAfterSalesReply, error) {
	if in.TenantId == 0 || in.UserId == 0 {
		return nil, status.Error(codes.InvalidArgument, "tenant_id/user_id required")
	}
	limits, err := loadUserAfterSaleLimits(l.ctx, l.svcCtx, in.TenantId, in.UserId)
	if err != nil {
		return nil, err
	}
	out := &ops.GetUserAfterSalesReply{
		Limits: &ops.UserAfterSaleLimits{
			RefundLimitFen: limits.RawFen, RefundLimitCount: limits.RawCount,
			EffectiveLimitFen: limits.LimitFen, EffectiveLimitCount: limits.LimitCount,
			UsedAmountFen: limits.UsedAmount, UsedCount: limits.UsedCount,
			RemainingAmountFen: maxInt64(0, limits.LimitFen-limits.UsedAmount),
			RemainingCount:     maxInt64(0, limits.LimitCount-limits.UsedCount),
		},
		Orders:   []*ops.UserAfterSaleOrder{},
		Requests: []*ops.UserAfterSaleRequest{},
	}
	var refundRows []userAfterSaleRefundRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT id, order_no, amount_fen, status,
		apply_reason, audit_remark, error_message, COALESCE(NULLIF(source,''),'user') AS source,
		auto_approved, auto_approve_at, auto_approved_at, created_at, completed_at
		FROM admin_refund_orders WHERE tenant_id = ? AND user_id = ? ORDER BY id DESC LIMIT 50`,
		in.TenantId, in.UserId).Scan(&refundRows).Error; err != nil {
		return nil, status.Error(codes.Internal, "读取售后记录失败")
	}
	requestByOrder := make(map[string]*ops.UserAfterSaleRequest, len(refundRows))
	for i := range refundRows {
		row := &refundRows[i]
		applyReason := row.ApplyReason
		if applyReason == "" {
			applyReason = row.AuditRemark
		}
		completed := int64(0)
		if row.CompletedAt != nil {
			completed = row.CompletedAt.UnixMilli()
		}
		updated := row.CreatedAt.UnixMilli()
		if completed > 0 {
			updated = completed
		}
		req := &ops.UserAfterSaleRequest{
			Id: row.ID, OrderNo: row.OrderNo, AmountFen: row.AmountFen, Status: row.Status,
			ApplyReason: applyReason, AuditRemark: row.AuditRemark, ErrorMessage: row.ErrorMessage,
			CreatedAtUnixMillis: row.CreatedAt.UnixMilli(), UpdatedAtUnixMillis: updated,
			Source: normalizeRefundSource(row.Source), AutoApproved: row.AutoApproved != 0,
		}
		if row.AutoApproveAt != nil {
			req.AutoApproveAtUnixMillis = row.AutoApproveAt.UnixMilli()
		}
		if row.AutoApprovedAt != nil {
			req.AutoApprovedAtUnixMillis = row.AutoApprovedAt.UnixMilli()
		}
		out.Requests = append(out.Requests, req)
		copyReq := *req
		requestByOrder[row.OrderNo] = &copyReq
	}
	var ledgers []userAfterSaleLedgerRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT request_id, amount_fen, created_at
		FROM gacha_assets.wallet_ledgers
		WHERE tenant_id = ? AND user_id = ? AND direction = 1
		  AND biz_type IN ('mock_recharge','miniapp_recharge','recharge','wallet_recharge')
		ORDER BY id DESC LIMIT 50`, in.TenantId, in.UserId).Scan(&ledgers).Error; err != nil {
		return nil, status.Error(codes.Internal, "读取充值订单失败")
	}
	for i := range ledgers {
		row := &ledgers[i]
		if row.RequestID == "" {
			continue
		}
		millis := row.CreatedAt.UnixMilli()
		order := &ops.UserAfterSaleOrder{
			OrderNo: row.RequestID, AmountFen: row.AmountFen, Status: 3,
			PaidAtUnixMillis: millis, CreatedAtUnixMillis: millis,
		}
		out.Orders = append(out.Orders, order)
	}
	if requestByOrder == nil {
		requestByOrder = map[string]*ops.UserAfterSaleRequest{}
	}
	// 将订单与申请关联信息附在请求列表上；前端按 orderNo 查找，这里保持两张列表独立返回。
	return out, nil
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
