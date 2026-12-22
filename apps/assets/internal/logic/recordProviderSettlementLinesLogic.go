package logic

import (
	"context"

	"lucky/apps/assets/assets"
	"lucky/apps/assets/internal/store"
	"lucky/apps/assets/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type RecordProviderSettlementLinesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRecordProviderSettlementLinesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RecordProviderSettlementLinesLogic {
	return &RecordProviderSettlementLinesLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *RecordProviderSettlementLinesLogic) RecordProviderSettlementLines(in *assets.RecordProviderSettlementLinesRequest) (*assets.RecordProviderSettlementLinesResponse, error) {
	inputs := make([]store.SettlementLineInput, 0, len(in.Lines))
	for _, line := range in.Lines {
		if line == nil {
			continue
		}
		inputs = append(inputs, store.SettlementLineInput{
			LineID: line.LineId, ProviderOrderID: line.ProviderOrderId,
			GrossMinor: line.GrossMinor, FeeMinor: line.FeeMinor, NetMinor: line.NetMinor,
			Currency: line.Currency,
		})
	}
	result, err := l.svcCtx.Store.RecordProviderSettlementLines(l.ctx, in.Provider, in.MerchantAccountId, in.SettlementDate, inputs)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	out := &assets.RecordProviderSettlementLinesResponse{
		SuccessCount: result.SuccessCount, FailureCount: result.FailureCount,
		Results: make([]*assets.RecordSettlementLineResult, 0, len(result.Results)),
	}
	for i := range result.Results {
		item := &result.Results[i]
		out.Results = append(out.Results, &assets.RecordSettlementLineResult{
			LineId: item.LineID, ProviderOrderId: item.ProviderOrderID, Ok: item.OK, Error: item.Error,
			SettlementId: item.SettlementID, OrderId: item.OrderID, AttemptId: item.AttemptID,
			State: item.State, DiscrepancyCode: item.DiscrepancyCode, Replay: item.Replay,
		})
	}
	return out, nil
}
