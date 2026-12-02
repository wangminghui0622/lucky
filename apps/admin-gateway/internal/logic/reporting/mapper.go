package reporting

import (
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"
)

func toBusinessSummary(in *ops.BusinessDailySummary) types.BusinessDailySummary {
	if in == nil {
		return types.BusinessDailySummary{}
	}
	return types.BusinessDailySummary{
		Registrations:             in.Registrations,
		PayingUsers:               in.PayingUsers,
		DrawCount:                 in.DrawCount,
		DrawAmountFen:             in.DrawAmountFen,
		PrizeAmountFen:            in.PrizeAmountFen,
		GrossProfitFen:            in.GrossProfitFen,
		GrossMarginBps:            in.GrossMarginBps,
		TotalReceivedFen:          in.TotalReceivedFen,
		TotalRechargeFen:          in.TotalRechargeFen,
		TotalRefundFen:            in.TotalRefundFen,
		AlipayRechargeFen:         in.AlipayRechargeFen,
		HuifuRechargeFen:          in.HuifuRechargeFen,
		AlipayRefundFen:           in.AlipayRefundFen,
		HuifuRefundFen:            in.HuifuRefundFen,
		RechargeOriginalRefundFen: in.RechargeOriginalRefundFen,
		UserRefundFen:             in.UserRefundFen,
		RechargeMinusRefundFen:    in.RechargeMinusRefundFen,
		RefundRateBps:             in.RefundRateBps,
	}
}

func toBusinessRows(in []*ops.BusinessDailyRow) []types.BusinessDailyRow {
	out := make([]types.BusinessDailyRow, 0, len(in))
	for _, row := range in {
		out = append(out, types.BusinessDailyRow{
			Date:                      row.Date,
			Registrations:             row.Registrations,
			ActiveUsers:               row.ActiveUsers,
			PayingUsers:               row.PayingUsers,
			RefundableFen:             row.RefundableFen,
			BalanceFen:                row.BalanceFen,
			InventoryValueFen:         row.InventoryValueFen,
			DrawCount:                 row.DrawCount,
			DrawAmountFen:             row.DrawAmountFen,
			PrizeAmountFen:            row.PrizeAmountFen,
			GrossProfitFen:            row.GrossProfitFen,
			GrossMarginBps:            row.GrossMarginBps,
			TotalReceivedFen:          row.TotalReceivedFen,
			TotalRechargeFen:          row.TotalRechargeFen,
			TotalRefundFen:            row.TotalRefundFen,
			AlipayRechargeFen:         row.AlipayRechargeFen,
			HuifuRechargeFen:          row.HuifuRechargeFen,
			AlipayRefundFen:           row.AlipayRefundFen,
			HuifuRefundFen:            row.HuifuRefundFen,
			RechargeOriginalRefundFen: row.RechargeOriginalRefundFen,
			UserRefundFen:             row.UserRefundFen,
			RechargeMinusRefundFen:    row.RechargeMinusRefundFen,
			RefundRateBps:             row.RefundRateBps,
		})
	}
	return out
}

func toRetentionRow(in *ops.RetentionRow) types.RetentionRow {
	out := types.RetentionRow{CohortDate: in.CohortDate, TotalUsers: in.TotalUsers,
		Cells: make([]types.RetentionCell, 0, len(in.Cells))}
	for _, cell := range in.Cells {
		out.Cells = append(out.Cells, types.RetentionCell{
			DayNo: cell.DayNo, TotalUsers: cell.TotalUsers, RetainedUsers: cell.RetainedUsers,
			RateBps: cell.RateBps, Available: cell.Available,
		})
	}
	return out
}
