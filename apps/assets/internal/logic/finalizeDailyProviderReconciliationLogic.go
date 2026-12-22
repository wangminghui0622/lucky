package logic

import (
	"context"

	"lucky/apps/assets/assets"
	"lucky/apps/assets/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type FinalizeDailyProviderReconciliationLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewFinalizeDailyProviderReconciliationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FinalizeDailyProviderReconciliationLogic {
	return &FinalizeDailyProviderReconciliationLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *FinalizeDailyProviderReconciliationLogic) FinalizeDailyProviderReconciliation(in *assets.FinalizeDailyProviderReconciliationRequest) (*assets.FinalizeDailyProviderReconciliationResponse, error) {
	result, err := l.svcCtx.Store.FinalizeDailyProviderReconciliation(l.ctx, in.Provider, in.MerchantAccountId, in.SettlementDate)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &assets.FinalizeDailyProviderReconciliationResponse{
		Provider: result.Provider, ProviderName: result.ProviderName,
		MerchantAccountId: result.MerchantAccountID, SettlementDate: result.SettlementDate,
		PaidFromUnixMillis: result.PaidFromUnixMillis, PaidToUnixMillis: result.PaidToUnixMillis,
		ScannedPaidAttemptCount: result.ScannedPaidAttemptCount, NewIssueCount: result.NewIssueCount,
		OpenMissingCount: result.OpenMissingCount,
	}, nil
}
