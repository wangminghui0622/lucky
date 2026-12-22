package logic

import (
	"context"

	"lucky/apps/assets/assets"
	"lucky/apps/assets/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetDailyProviderReconciliationLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetDailyProviderReconciliationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetDailyProviderReconciliationLogic {
	return &GetDailyProviderReconciliationLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetDailyProviderReconciliationLogic) GetDailyProviderReconciliation(in *assets.GetDailyProviderReconciliationRequest) (*assets.DailyProviderReconciliationResponse, error) {
	data, err := l.svcCtx.Store.GetDailyProviderReconciliation(l.ctx, in.Provider, in.MerchantAccountId, in.SettlementDate)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	out := &assets.DailyProviderReconciliationResponse{
		Provider: data.Provider, ProviderName: data.ProviderName,
		MerchantAccountId: data.MerchantAccountID, SettlementDate: data.SettlementDate,
		Summary: &assets.ProviderReconciliationSummary{
			LineCount: data.Summary.LineCount, MatchedCount: data.Summary.MatchedCount,
			DiscrepancyCount: data.Summary.DiscrepancyCount, OpenMissingCount: data.Summary.OpenMissingCount,
			GrossMinor: data.Summary.GrossMinor, FeeMinor: data.Summary.FeeMinor, NetMinor: data.Summary.NetMinor,
		},
		Lines:  make([]*assets.ProviderSettlementLine, 0, len(data.Lines)),
		Issues: make([]*assets.ProviderReconciliationIssue, 0, len(data.Issues)),
	}
	for i := range data.Lines {
		line := &data.Lines[i]
		out.Lines = append(out.Lines, &assets.ProviderSettlementLine{
			Id: line.ID, LineId: line.LineID, ProviderOrderId: line.ProviderOrderID,
			GrossMinor: line.GrossMinor, FeeMinor: line.FeeMinor, NetMinor: line.NetMinor,
			Currency: line.Currency, State: line.State, DiscrepancyCode: line.DiscrepancyCode,
			OrderId: line.OrderID, AttemptId: line.AttemptID,
			CreatedAtUnixMillis: line.CreatedAt.UnixMilli(),
		})
	}
	for i := range data.Issues {
		issue := &data.Issues[i]
		resolved := issue.ResolvedAt != nil
		var resolvedMillis int64
		if resolved && !issue.ResolvedAt.IsZero() {
			resolvedMillis = issue.ResolvedAt.UnixMilli()
		}
		out.Issues = append(out.Issues, &assets.ProviderReconciliationIssue{
			Id: issue.ID, IssueType: issue.IssueType, ProviderOrderId: issue.ProviderOrderID,
			OrderId: issue.OrderID, AttemptId: issue.AttemptID,
			ExpectedGrossMinor: issue.ExpectedGrossMinor, Currency: issue.Currency,
			Resolved: resolved, ResolvedSettlementId: issue.ResolvedSettlementID,
			CreatedAtUnixMillis: issue.CreatedAt.UnixMilli(), ResolvedAtUnixMillis: resolvedMillis,
		})
	}
	return out, nil
}
