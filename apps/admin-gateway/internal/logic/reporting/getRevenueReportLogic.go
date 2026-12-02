package reporting

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetRevenueReportLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetRevenueReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRevenueReportLogic {
	return &GetRevenueReportLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetRevenueReportLogic) GetRevenueReport(req *types.ReportRangeReq) (*types.RevenueReportResp, error) {
	reply, err := l.svcCtx.OpsRpc.GetRevenueReport(l.ctx, &ops.RevenueReportRequest{
		StartDate: req.StartDate, EndDate: req.EndDate,
	})
	if err != nil {
		return nil, err
	}
	out := &types.RevenueReportResp{Rows: make([]types.RevenueReportRow, 0, len(reply.Rows))}
	for _, row := range reply.Rows {
		out.Rows = append(out.Rows, types.RevenueReportRow{
			Date: row.Date, Registrations: row.Registrations, ActiveUsers: row.ActiveUsers,
			NewActiveUsers: row.NewActiveUsers, OldActiveUsers: row.OldActiveUsers,
			ActiveUsers7D: row.ActiveUsers_7D, ActiveUsers15D: row.ActiveUsers_15D,
			Churn1DBps: row.Churn_1DBps, Churn3DBps: row.Churn_3DBps,
			PayAmountFen: row.PayAmountFen, NewPayAmountFen: row.NewPayAmountFen, OldPayAmountFen: row.OldPayAmountFen,
			RefundAmountFen: row.RefundAmountFen, RefundUsers: row.RefundUsers,
			PayingUsers: row.PayingUsers, NewPayingUsers: row.NewPayingUsers, OldPayingUsers: row.OldPayingUsers,
			ArpuFen: row.ArpuFen, ArppuFen: row.ArppuFen, PenetrationBps: row.PenetrationBps,
			NetRevenueFen: row.NetRevenueFen, WechatPayFen: row.WechatPayFen, AlipayPayFen: row.AlipayPayFen,
			HuifuPayFen: row.HuifuPayFen, WechatGiftFen: row.WechatGiftFen, AlipayGiftFen: row.AlipayGiftFen,
			HuifuGiftFen: row.HuifuGiftFen, WechatRefundFen: row.WechatRefundFen,
			AlipayRefundFen: row.AlipayRefundFen, HuifuRefundFen: row.HuifuRefundFen,
			WechatGiftRefundFen: row.WechatGiftRefundFen, AlipayGiftRefundFen: row.AlipayGiftRefundFen,
			HuifuGiftRefundFen: row.HuifuGiftRefundFen, TaxFen: row.TaxFen, NewTaxFen: row.NewTaxFen,
			OldTaxFen: row.OldTaxFen, WalletBalanceFen: row.WalletBalanceFen, BonusBalanceFen: row.BonusBalanceFen,
			RedeemPointBalance: row.RedeemPointBalance, LoyaltyPointBalance: row.LoyaltyPointBalance,
			PlatformCurrencyPayFen: row.PlatformCurrencyPayFen,
			ArpuNewFen:             row.ArpuNewFen, ArpuOldFen: row.ArpuOldFen,
			PenetrationNewBps: row.PenetrationNewBps, PenetrationOldBps: row.PenetrationOldBps,
			RefundRateBps: row.RefundRateBps, RevenueRateBps: row.RevenueRateBps, RevenueArpuFen: row.RevenueArpuFen,
		})
	}
	return out, nil
}
