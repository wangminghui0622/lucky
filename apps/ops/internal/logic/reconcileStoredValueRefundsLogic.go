package logic

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ReconcileStoredValueRefundsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewReconcileStoredValueRefundsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReconcileStoredValueRefundsLogic {
	return &ReconcileStoredValueRefundsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

type storedRefundAuditRow struct {
	OrderNo   string `gorm:"column:order_no"`
	UserID    uint64 `gorm:"column:user_id"`
	AmountFen int64  `gorm:"column:amount_fen"`
	Status    int32  `gorm:"column:status"`
}

type assetRefundAuditRow struct {
	RequestID string `gorm:"column:request_id"`
	PaymentID string `gorm:"column:payment_id"`
	AmountFen int64  `gorm:"column:amount_fen"`
	Status    int32  `gorm:"column:status"`
}

func (l *ReconcileStoredValueRefundsLogic) ReconcileStoredValueRefunds(in *ops.ReconcileStoredValueRefundsRequest) (*ops.ReconcileStoredValueRefundsReply, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	var storedRows []storedRefundAuditRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT order_no, user_id, amount_fen, status
		FROM gacha_assets.stored_value_refunds WHERE tenant_id = ? ORDER BY id DESC`, tenant).
		Scan(&storedRows).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	var refundRows []assetRefundAuditRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT rf.request_id, rf.payment_id, rf.amount_fen, rf.status
		FROM gacha_assets.refunds rf WHERE rf.tenant_id = ? ORDER BY rf.id DESC`, tenant).
		Scan(&refundRows).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	refundByOrder := make(map[string]assetRefundAuditRow, len(refundRows))
	settledCount := int64(0)
	settledAmount := int64(0)
	for _, row := range refundRows {
		if row.PaymentID != "" {
			refundByOrder[row.PaymentID] = row
		}
		if row.RequestID != "" {
			if _, exists := refundByOrder[row.RequestID]; !exists {
				refundByOrder[row.RequestID] = row
			}
		}
		if row.Status == 2 {
			settledCount++
			settledAmount += row.AmountFen
		}
	}
	summary := &ops.StoredRefundReconciliationSummary{
		StoredCount: int64(len(storedRows)), PaymentSettledCount: settledCount,
		PaymentSettledAmountFen: settledAmount,
	}
	mismatches := make([]*ops.StoredRefundMismatchItem, 0)
	for _, row := range storedRows {
		summary.StoredAmountFen += row.AmountFen
		switch row.Status {
		case 3:
			summary.SuccessCount++
			summary.SuccessAmountFen += row.AmountFen
		case 4:
			summary.FailedCount++
		default:
			summary.ProcessingCount++
		}
		item := &ops.StoredRefundMismatchItem{
			OrderNo: row.OrderNo, UserId: strconv.FormatUint(row.UserID, 10),
			AmountFen: row.AmountFen, StoredStatus: row.Status,
			IssueCodes: make([]string, 0), Issues: make([]string, 0),
		}
		addIssue := func(code, message string) {
			item.IssueCodes = append(item.IssueCodes, code)
			item.Issues = append(item.Issues, message)
		}
		refund, hasRefund := refundByOrder[row.OrderNo]
		if row.Status == 3 {
			if !hasRefund {
				addIssue("PAYMENT_REFUND_MISSING", "未找到对应的支付退款记录")
			} else {
				if refund.Status != 2 {
					addIssue("PAYMENT_REFUND_NOT_SETTLED", "支付退款记录尚未成功")
				}
				if refund.AmountFen != row.AmountFen {
					addIssue("PAYMENT_REFUND_AMOUNT_MISMATCH",
						fmt.Sprintf("支付退款金额(%d)与储值退款金额(%d)不一致", refund.AmountFen, row.AmountFen))
				}
			}
		} else if hasRefund && refund.Status == 2 {
			addIssue("STORED_STATUS_MISMATCH",
				fmt.Sprintf("储值退款状态(%d)与已成功的支付退款状态不一致", row.Status))
		}
		if len(item.IssueCodes) > 0 {
			mismatches = append(mismatches, item)
		}
	}
	sort.SliceStable(mismatches, func(i, j int) bool { return mismatches[i].OrderNo < mismatches[j].OrderNo })
	summary.MismatchCount = int64(len(mismatches))
	return &ops.ReconcileStoredValueRefundsReply{
		CheckedAtUnixMillis: time.Now().UnixMilli(), Summary: summary, Mismatches: mismatches,
	}, nil
}
