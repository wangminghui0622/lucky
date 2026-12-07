package reporting

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetBoxRevenueReportLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetBoxRevenueReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetBoxRevenueReportLogic {
	return &GetBoxRevenueReportLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetBoxRevenueReportLogic) GetBoxRevenueReport(req *types.BoxRevenueReportReq) (*types.BoxRevenueReportResp, error) {
	reply, err := l.svcCtx.OpsRpc.GetBoxRevenueReport(l.ctx, &ops.BoxRevenueReportRequest{
		Project:           req.Project,
		Keyword:           req.Keyword,
		DrawRatioMinBps:   req.DrawRatioMinBps,
		DrawRatioMaxBps:   req.DrawRatioMaxBps,
		RevenueMinFen:     req.RevenueMinFen,
		RevenueMaxFen:     req.RevenueMaxFen,
		RevenueRateMinBps: req.RevenueRateMinBps,
		RevenueRateMaxBps: req.RevenueRateMaxBps,
		ExcludeWelfare:    req.ExcludeWelfare,
		Page:              uint32(req.Page),
		PageSize:          uint32(req.PageSize),
	})
	if err != nil {
		return nil, err
	}
	out := &types.BoxRevenueReportResp{
		Rows: make([]types.BoxRevenueReportRow, 0, len(reply.Rows)),
		Summary: types.BoxRevenueSummary{
			DrawCount:             reply.GetSummary().GetDrawCount(),
			TotalConsumptionFen:   reply.GetSummary().GetTotalConsumptionFen(),
			PendingConsumptionFen: reply.GetSummary().GetPendingConsumptionFen(),
			IssuedCostFen:         reply.GetSummary().GetIssuedCostFen(),
			RemainingCostFen:      reply.GetSummary().GetRemainingCostFen(),
			RevenueFen:            reply.GetSummary().GetRevenueFen(),
			RevenueRateBps:        reply.GetSummary().GetRevenueRateBps(),
			Total:                 reply.GetSummary().GetTotal(),
		},
	}
	for _, row := range reply.Rows {
		out.Rows = append(out.Rows, types.BoxRevenueReportRow{
			PoolId:                row.PoolId,
			Project:               row.Project,
			ProjectName:           row.ProjectName,
			DrawCount:             row.DrawCount,
			TotalTickets:          row.TotalTickets,
			DrawRatioBps:          row.DrawRatioBps,
			UnitPriceFen:          row.UnitPriceFen,
			TotalConsumptionFen:   row.TotalConsumptionFen,
			PendingConsumptionFen: row.PendingConsumptionFen,
			IssuedCostFen:         row.IssuedCostFen,
			RemainingCostFen:      row.RemainingCostFen,
			RevenueFen:            row.RevenueFen,
			RevenueRateBps:        row.RevenueRateBps,
			Welfare:               row.Welfare,
			DiscountPriceFen:      row.DiscountPriceFen,
			IssuedBoxUnitFen:      row.IssuedBoxUnitFen,
			RemainingBoxUnitFen:   row.RemainingBoxUnitFen,
			IssuedBoxValueFen:     row.IssuedBoxValueFen,
			RemainingBoxValueFen:  row.RemainingBoxValueFen,
			RemainingRetailFen:    row.RemainingRetailFen,
			SpRemaining:           row.SpRemaining,
		})
	}
	return out, nil
}
