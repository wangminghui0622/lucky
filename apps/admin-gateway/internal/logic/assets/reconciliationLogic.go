package assets

import (
	"context"
	"strconv"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	assetsrpc "lucky/apps/assets/assets"

	"github.com/zeromicro/go-zero/core/logx"
)

type ReconciliationLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewReconciliationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReconciliationLogic {
	return &ReconciliationLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func formatInt64(value int64) string {
	return strconv.FormatInt(value, 10)
}

func (l *ReconciliationLogic) GetDailyProviderReconciliation(req *types.GetDailyProviderReconciliationReq) (*types.DailyProviderReconciliationResp, error) {
	reply, err := l.svcCtx.AssetsRpc.GetDailyProviderReconciliation(l.ctx, &assetsrpc.GetDailyProviderReconciliationRequest{
		Provider: req.Provider, MerchantAccountId: req.MerchantAccountId, SettlementDate: req.SettlementDate,
	})
	if err != nil {
		return nil, err
	}
	out := &types.DailyProviderReconciliationResp{
		Provider: reply.Provider, ProviderName: reply.ProviderName,
		MerchantAccountId: reply.MerchantAccountId, SettlementDate: reply.SettlementDate,
		Lines:  make([]types.ProviderSettlementLineResp, 0, len(reply.Lines)),
		Issues: make([]types.ProviderReconciliationIssueResp, 0, len(reply.Issues)),
	}
	if summary := reply.Summary; summary != nil {
		out.Summary = types.ProviderReconciliationSummaryResp{
			LineCount: summary.LineCount, MatchedCount: summary.MatchedCount,
			DiscrepancyCount: summary.DiscrepancyCount, OpenMissingCount: summary.OpenMissingCount,
			GrossMinor: summary.GrossMinor, FeeMinor: summary.FeeMinor, NetMinor: summary.NetMinor,
		}
	}
	for _, line := range reply.Lines {
		if line == nil {
			continue
		}
		stateText := "DISCREPANCY"
		if line.State == 1 {
			stateText = "MATCHED"
		}
		out.Lines = append(out.Lines, types.ProviderSettlementLineResp{
			Id: formatInt64(line.Id), LineId: line.LineId, ProviderOrderId: line.ProviderOrderId,
			GrossMinor: line.GrossMinor, FeeMinor: line.FeeMinor, NetMinor: line.NetMinor,
			Currency: line.Currency, State: line.State, StateText: stateText,
			DiscrepancyCode: line.DiscrepancyCode, OrderId: formatInt64(line.OrderId),
			AttemptId: formatInt64(line.AttemptId), CreatedAtUnixMillis: line.CreatedAtUnixMillis,
		})
	}
	for _, issue := range reply.Issues {
		if issue == nil {
			continue
		}
		out.Issues = append(out.Issues, types.ProviderReconciliationIssueResp{
			Id: formatInt64(issue.Id), IssueType: issue.IssueType,
			ProviderOrderId: issue.ProviderOrderId, OrderId: formatInt64(issue.OrderId),
			AttemptId: formatInt64(issue.AttemptId), ExpectedGrossMinor: issue.ExpectedGrossMinor,
			Currency: issue.Currency, Resolved: issue.Resolved,
			ResolvedSettlementId: formatInt64(issue.ResolvedSettlementId),
			CreatedAtUnixMillis:  issue.CreatedAtUnixMillis, ResolvedAtUnixMillis: issue.ResolvedAtUnixMillis,
		})
	}
	return out, nil
}

func (l *ReconciliationLogic) RecordProviderSettlementLines(req *types.RecordProviderSettlementLinesReq) (*types.RecordProviderSettlementLinesResp, error) {
	inputs := make([]*assetsrpc.ProviderSettlementLineInput, 0, len(req.Lines))
	for _, line := range req.Lines {
		inputs = append(inputs, &assetsrpc.ProviderSettlementLineInput{
			LineId: line.LineId, ProviderOrderId: line.ProviderOrderId,
			GrossMinor: line.GrossMinor, FeeMinor: line.FeeMinor, NetMinor: line.NetMinor,
			Currency: line.Currency,
		})
	}
	reply, err := l.svcCtx.AssetsRpc.RecordProviderSettlementLines(l.ctx, &assetsrpc.RecordProviderSettlementLinesRequest{
		Provider: req.Provider, MerchantAccountId: req.MerchantAccountId,
		SettlementDate: req.SettlementDate, Lines: inputs,
	})
	if err != nil {
		return nil, err
	}
	out := &types.RecordProviderSettlementLinesResp{
		SuccessCount: reply.SuccessCount, FailureCount: reply.FailureCount,
		Results: make([]types.RecordSettlementLineResult, 0, len(reply.Results)),
	}
	for _, item := range reply.Results {
		if item == nil {
			continue
		}
		out.Results = append(out.Results, types.RecordSettlementLineResult{
			LineId: item.LineId, ProviderOrderId: item.ProviderOrderId, Ok: item.Ok, Error: item.Error,
			SettlementId: formatInt64(item.SettlementId), OrderId: formatInt64(item.OrderId),
			AttemptId: formatInt64(item.AttemptId), State: item.State,
			DiscrepancyCode: item.DiscrepancyCode, Replay: item.Replay,
		})
	}
	return out, nil
}

func (l *ReconciliationLogic) FinalizeDailyProviderReconciliation(req *types.FinalizeDailyProviderReconciliationReq) (*types.FinalizeDailyProviderReconciliationResp, error) {
	reply, err := l.svcCtx.AssetsRpc.FinalizeDailyProviderReconciliation(l.ctx, &assetsrpc.FinalizeDailyProviderReconciliationRequest{
		Provider: req.Provider, MerchantAccountId: req.MerchantAccountId, SettlementDate: req.SettlementDate,
	})
	if err != nil {
		return nil, err
	}
	return &types.FinalizeDailyProviderReconciliationResp{
		Provider: reply.Provider, ProviderName: reply.ProviderName,
		MerchantAccountId: reply.MerchantAccountId, SettlementDate: reply.SettlementDate,
		PaidFromUnixMillis: reply.PaidFromUnixMillis, PaidToUnixMillis: reply.PaidToUnixMillis,
		ScannedPaidAttemptCount: reply.ScannedPaidAttemptCount, NewIssueCount: reply.NewIssueCount,
		OpenMissingCount: reply.OpenMissingCount,
	}, nil
}
