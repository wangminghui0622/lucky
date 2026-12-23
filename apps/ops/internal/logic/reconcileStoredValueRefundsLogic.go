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

type refundTaskAuditRow struct {
	OrderNo        string `gorm:"column:order_no"`
	UserID         uint64 `gorm:"column:user_id"`
	AmountFen      int64  `gorm:"column:amount_fen"`
	Status         int32  `gorm:"column:status"`
	WalletClawback int32  `gorm:"column:wallet_clawback"`
	WalletState    int32  `gorm:"column:wallet_state"`
}

func (l *ReconcileStoredValueRefundsLogic) ReconcileStoredValueRefunds(in *ops.ReconcileStoredValueRefundsRequest) (*ops.ReconcileStoredValueRefundsReply, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	db := l.svcCtx.DB.WithContext(l.ctx)
	var storedRows []storedRefundAuditRow
	if err := db.Raw(`SELECT order_no, user_id, amount_fen, status
		FROM gacha_assets.stored_value_refunds WHERE tenant_id = ? ORDER BY id DESC`, tenant).
		Scan(&storedRows).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	var taskRows []refundTaskAuditRow
	if err := db.Raw(`SELECT order_no, user_id, amount_fen, status, wallet_clawback, wallet_state
		FROM admin_refund_orders WHERE tenant_id = ? AND order_no <> ''`, tenant).
		Scan(&taskRows).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	taskByOrder := make(map[string]refundTaskAuditRow, len(taskRows))
	for _, row := range taskRows {
		taskByOrder[row.OrderNo] = row
	}

	var refundRows []assetRefundAuditRow
	if err := db.Raw(`SELECT rf.request_id, rf.payment_id, rf.amount_fen, rf.status
		FROM gacha_assets.refunds rf WHERE rf.tenant_id = ? ORDER BY rf.id DESC`, tenant).
		Scan(&refundRows).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	refundByRequest := make(map[string]assetRefundAuditRow, len(refundRows))
	refundByPayment := make(map[string]assetRefundAuditRow, len(refundRows))
	settledCount := int64(0)
	settledAmount := int64(0)
	for _, row := range refundRows {
		if row.RequestID != "" {
			refundByRequest[row.RequestID] = row
		}
		if row.PaymentID != "" {
			refundByPayment[row.PaymentID] = row
		}
		if row.Status == 2 {
			settledCount++
			settledAmount += row.AmountFen
		}
	}

	var walletRows []struct {
		UserID uint64 `gorm:"column:user_id"`
		OrderNo string `gorm:"column:order_no"`
		Delta  int64  `gorm:"column:delta"`
	}
	if err := db.Raw(`SELECT h.user_id, h.biz_id AS order_no, l.amount_fen AS delta
		FROM gacha_assets.wallet_holds h
		JOIN gacha_assets.wallet_ledgers l ON l.tenant_id=h.tenant_id AND l.request_id=h.request_id
		WHERE h.tenant_id=? AND h.biz_type IN ('recharge_refund','after_sale_refund')
		  AND l.direction IN (3,4)`, tenant).Scan(&walletRows).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	walletByOrder := make(map[string]int64, len(walletRows))
	walletDebit, walletRevert, walletNet := int64(0), int64(0), int64(0)
	for _, row := range walletRows {
		key := fmt.Sprintf("%d|%s", row.UserID, row.OrderNo)
		walletByOrder[key] += row.Delta
		walletNet += row.Delta
		if row.Delta < 0 {
			walletDebit += -row.Delta
		} else {
			walletRevert += row.Delta
		}
	}

	summary := &ops.StoredRefundReconciliationSummary{
		StoredCount: int64(len(storedRows)), TaskCount: int64(len(taskByOrder)),
		PaymentSettledCount: settledCount, PaymentSettledAmountFen: settledAmount,
		WalletDebitAmountFen: walletDebit, WalletRevertAmountFen: walletRevert,
		WalletNetAmountFen: walletNet,
	}
	mismatches := make([]*ops.StoredRefundMismatchItem, 0)
	seenOrders := make(map[string]bool, len(storedRows))
	for _, row := range storedRows {
		seenOrders[row.OrderNo] = true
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
			WalletNetFen: walletByOrder[fmt.Sprintf("%d|%s", row.UserID, row.OrderNo)],
			IssueCodes:   make([]string, 0), Issues: make([]string, 0),
		}
		addIssue := func(code, message string) {
			item.IssueCodes = append(item.IssueCodes, code)
			item.Issues = append(item.Issues, message)
		}
		task, found := taskByOrder[row.OrderNo]
		if !found {
			addIssue("TASK_NOT_FOUND", "未找到对应退款任务")
		} else {
			item.TaskStatus = task.Status
			expectedStatus := storedRefundStatusFromTask(task.Status)
			if expectedStatus != row.Status {
				addIssue("STORED_STATUS_MISMATCH",
					fmt.Sprintf("储值退款状态(%d)与退款任务状态(%d)不一致", row.Status, expectedStatus))
			}
			if task.AmountFen != row.AmountFen {
				addIssue("AMOUNT_MISMATCH",
					fmt.Sprintf("储值退款金额(%d)与退款任务金额(%d)不一致", row.AmountFen, task.AmountFen))
			}
			if task.WalletClawback != 0 {
				expectedNet := int64(0)
				if task.WalletState == RefundWalletDebited {
					expectedNet = -row.AmountFen
				}
				if item.WalletNetFen != expectedNet {
					addIssue("WALLET_LEDGER_MISMATCH",
						fmt.Sprintf("钱包流水净额(%d)与预期(%d)不一致", item.WalletNetFen, expectedNet))
				}
				if expectedStatus == 3 && task.WalletState != RefundWalletDebited {
					addIssue("WALLET_CLAWBACK_MISSING", "退款成功但钱包扣回状态异常")
				}
				if expectedStatus == 4 && task.WalletState == RefundWalletDebited {
					addIssue("FAILED_REFUND_WALLET_NOT_REVERTED", "退款失败的钱包扣款尚未退回")
				}
			}
			if row.Status == 3 || expectedStatus == 3 {
				refund, exists := refundByRequest[rechargeRefundRequestID(row.OrderNo)]
				if !exists {
					refund, exists = refundByPayment[row.OrderNo]
				}
				if !exists {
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
			}
		}
		if len(item.IssueCodes) > 0 {
			mismatches = append(mismatches, item)
		}
	}
	for orderNo, task := range taskByOrder {
		if seenOrders[orderNo] {
			continue
		}
		mismatches = append(mismatches, &ops.StoredRefundMismatchItem{
			OrderNo: orderNo, UserId: strconv.FormatUint(task.UserID, 10),
			AmountFen: task.AmountFen, StoredStatus: 0, TaskStatus: task.Status,
			WalletNetFen: walletByOrder[fmt.Sprintf("%d|%s", task.UserID, orderNo)],
			IssueCodes:   []string{"STORED_REFUND_MISSING"},
			Issues:       []string{"退款任务尚未同步储值退款单"},
		})
	}
	sort.SliceStable(mismatches, func(i, j int) bool { return mismatches[i].OrderNo < mismatches[j].OrderNo })
	summary.MismatchCount = int64(len(mismatches))
	return &ops.ReconcileStoredValueRefundsReply{
		CheckedAtUnixMillis: time.Now().UnixMilli(), Summary: summary, Mismatches: mismatches,
	}, nil
}
