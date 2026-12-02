package reporting

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetRealtimeReportLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetRealtimeReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRealtimeReportLogic {
	return &GetRealtimeReportLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetRealtimeReportLogic) GetRealtimeReport() (*types.RealtimeReportResp, error) {
	reply, err := l.svcCtx.OpsRpc.GetRealtimeReport(l.ctx, &ops.RealtimeReportRequest{})
	if err != nil {
		return nil, err
	}
	out := &types.RealtimeReportResp{
		Summary: types.RealtimeSummary{
			TotalRegistrations: reply.Summary.TotalRegistrations,
			TotalPayingUsers:   reply.Summary.TotalPayingUsers,
			TotalPayFen:        reply.Summary.TotalPayFen,
			TotalRechargeUsers: reply.Summary.TotalRechargeUsers,
			TotalRechargeFen:   reply.Summary.TotalRechargeFen,
			TotalRefundFen:     reply.Summary.TotalRefundFen,
			ArppuFen:           reply.Summary.ArppuFen,
			TodayRegistrations: reply.Summary.TodayRegistrations,
			TodayPayFen:        reply.Summary.TodayPayFen,
			TodayRechargeFen:   reply.Summary.TodayRechargeFen,
		},
		Labels: reply.Labels,
		Charts: make([]types.RealtimeChart, 0, len(reply.Charts)),
	}
	for _, chart := range reply.Charts {
		item := types.RealtimeChart{Title: chart.Title, Series: make([]types.RealtimeSeries, 0, len(chart.Series))}
		for _, series := range chart.Series {
			item.Series = append(item.Series, types.RealtimeSeries{Name: series.Name, Kind: series.Kind, Values: series.Values})
		}
		out.Charts = append(out.Charts, item)
	}
	return out, nil
}
