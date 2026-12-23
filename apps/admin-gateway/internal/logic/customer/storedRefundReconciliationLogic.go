package customer

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
)

type StoredRefundReconciliationLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewStoredRefundReconciliationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *StoredRefundReconciliationLogic {
	return &StoredRefundReconciliationLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *StoredRefundReconciliationLogic) Get() (*types.StoredRefundReconciliationResp, error) {
	tenant := uint64(1)
	if value, err := tenantctx.FromContext(l.ctx); err == nil && value > 0 {
		tenant = uint64(value)
	}
	reply, err := l.svcCtx.OpsRpc.ReconcileStoredValueRefunds(l.ctx, &ops.ReconcileStoredValueRefundsRequest{TenantId: tenant})
	if err != nil {
		return nil, err
	}
	out := &types.StoredRefundReconciliationResp{
		CheckedAtUnixMillis: reply.CheckedAtUnixMillis,
		Mismatches:          make([]types.StoredRefundMismatchResp, 0, len(reply.Mismatches)),
	}
	if s := reply.Summary; s != nil {
		out.Summary = types.StoredRefundReconciliationSummaryResp{
			StoredCount: s.StoredCount, StoredAmountFen: s.StoredAmountFen,
			SuccessCount: s.SuccessCount, SuccessAmountFen: s.SuccessAmountFen,
			ProcessingCount: s.ProcessingCount, FailedCount: s.FailedCount,
			TaskCount: s.TaskCount,
			PaymentSettledCount: s.PaymentSettledCount, PaymentSettledAmountFen: s.PaymentSettledAmountFen,
			WalletDebitAmountFen: s.WalletDebitAmountFen, WalletRevertAmountFen: s.WalletRevertAmountFen,
			WalletNetAmountFen: s.WalletNetAmountFen,
			MismatchCount:      s.MismatchCount,
		}
	}
	for _, item := range reply.Mismatches {
		if item == nil {
			continue
		}
		out.Mismatches = append(out.Mismatches, types.StoredRefundMismatchResp{
			OrderNo: item.OrderNo, UserId: item.UserId, AmountFen: item.AmountFen,
			StoredStatus: item.StoredStatus, TaskStatus: item.TaskStatus,
			WalletNetFen: item.WalletNetFen, IssueCodes: item.IssueCodes, Issues: item.Issues,
		})
	}
	return out, nil
}
