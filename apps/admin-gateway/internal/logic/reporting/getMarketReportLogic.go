package reporting

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetMarketReportLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetMarketReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMarketReportLogic {
	return &GetMarketReportLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetMarketReportLogic) GetMarketReport(req *types.ReportRangeReq) (*types.MarketReportResp, error) {
	reply, err := l.svcCtx.OpsRpc.GetMarketReport(l.ctx, &ops.MarketReportRequest{
		StartDate: req.StartDate, EndDate: req.EndDate,
	})
	if err != nil {
		return nil, err
	}
	out := &types.MarketReportResp{Rows: make([]types.MarketReportRow, 0, len(reply.Rows))}
	for _, row := range reply.Rows {
		out.Rows = append(out.Rows, types.MarketReportRow{
			Date: row.Date, Participants: row.Participants, NewOrders: row.NewOrders,
			AmountTotalFen: row.AmountTotalFen, AmountNormalFen: row.AmountNormalFen,
			AmountSampleFen: row.AmountSampleFen,
		})
	}
	return out, nil
}
