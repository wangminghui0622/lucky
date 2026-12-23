package logic

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type CreateUserAfterSaleLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateUserAfterSaleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateUserAfterSaleLogic {
	return &CreateUserAfterSaleLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *CreateUserAfterSaleLogic) CreateUserAfterSale(in *ops.CreateUserAfterSaleRequest) (*ops.CreateUserAfterSaleReply, error) {
	if in.TenantId == 0 || in.UserId == 0 {
		return nil, status.Error(codes.InvalidArgument, "tenant_id/user_id required")
	}
	orderNo := strings.TrimSpace(in.OrderNo)
	reason := strings.TrimSpace(in.Reason)
	if orderNo == "" {
		return nil, status.Error(codes.InvalidArgument, "请选择需要售后的充值订单")
	}
	if reason == "" {
		return nil, status.Error(codes.InvalidArgument, "请填写售后原因")
	}
	if utf8.RuneCountInString(reason) > 200 {
		return nil, status.Error(codes.InvalidArgument, "售后原因不能超过200字")
	}
	var ledger userAfterSaleLedgerRow
	res := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT request_id, amount_fen, business_type, created_at
		FROM (SELECT request_id, amount_fen, biz_type AS business_type, created_at
			FROM gacha_assets.wallet_ledgers
			WHERE tenant_id = ? AND user_id = ? AND direction = 1
			  AND biz_type IN ('mock_recharge','miniapp_recharge','recharge','wallet_recharge')
			  AND request_id = ?
			ORDER BY id LIMIT 1) AS ledger`, in.TenantId, in.UserId, orderNo).Scan(&ledger)
	if res.Error != nil {
		return nil, status.Error(codes.Internal, "读取充值订单失败")
	}
	if res.RowsAffected == 0 || ledger.AmountFen <= 0 {
		return nil, status.Error(codes.NotFound, "充值订单不存在")
	}
	limits, err := loadUserAfterSaleLimits(l.ctx, l.svcCtx, in.TenantId, in.UserId)
	if err != nil {
		return nil, err
	}
	var exists int64
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT COUNT(*) FROM admin_refund_orders
		WHERE tenant_id = ? AND order_no = ?`, in.TenantId, orderNo).Scan(&exists).Error; err != nil {
		return nil, status.Error(codes.Internal, "检查售后申请失败")
	}
	if exists > 0 {
		return nil, status.Error(codes.AlreadyExists, "该订单已有售后申请")
	}
	if limits.UsedCount+1 > limits.LimitCount {
		return nil, status.Error(codes.FailedPrecondition, "已达到售后次数上限")
	}
	if limits.UsedAmount+ledger.AmountFen > limits.LimitFen {
		return nil, status.Error(codes.FailedPrecondition, "超过售后金额上限")
	}
	now := time.Now().UTC()
	cfg, err := loadRefundAutoConfig(l.ctx, l.svcCtx.DB, in.TenantId)
	if err != nil {
		return nil, status.Error(codes.Internal, "读取自动退款配置失败")
	}
	var autoApproveAtArg any
	var autoApproveAtMillis int64
	if at := refundAutoApproveAt(cfg, ledger.AmountFen, now); at != nil {
		autoApproveAtArg = *at
		autoApproveAtMillis = at.UnixMilli()
	}
	var id uint64
	err = l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`INSERT INTO admin_refund_orders
			(tenant_id, order_no, business_type, user_id, amount_fen, status, created_at, updated_at,
			 apply_reason, audit_remark, source, auto_approved, auto_approve_at,
			 wallet_clawback, wallet_state, attempt_no)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, '', 'user', 0, ?, 0, 0, 1)`,
			in.TenantId, orderNo, ledger.BusinessType, in.UserId, ledger.AmountFen,
			RefundOrderStatusPending, now, now, reason, autoApproveAtArg).Error; err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
				return status.Error(codes.AlreadyExists, "该订单已有售后申请")
			}
			return err
		}
		if err := tx.Raw(`SELECT id FROM admin_refund_orders WHERE tenant_id = ? AND order_no = ? LIMIT 1`,
			in.TenantId, orderNo).Scan(&id).Error; err != nil {
			return err
		}
		return syncStoredRefundRow(l.ctx, tx, in.TenantId, orderNo, in.UserId,
			ledger.AmountFen, 1, reason, &now, nil)
	})
	if err != nil {
		if _, ok := status.FromError(err); ok {
			return nil, err
		}
		return nil, status.Error(codes.Internal, "提交售后申请失败")
	}
	return &ops.CreateUserAfterSaleReply{Request: &ops.UserAfterSaleRequest{
		Id: id, OrderNo: orderNo, AmountFen: ledger.AmountFen, Status: RefundOrderStatusPending,
		ApplyReason: reason, AuditRemark: "",
		CreatedAtUnixMillis: now.UnixMilli(), UpdatedAtUnixMillis: now.UnixMilli(),
		Source: RefundSourceUser, AutoApproveAtUnixMillis: autoApproveAtMillis,
	}}, nil
}
