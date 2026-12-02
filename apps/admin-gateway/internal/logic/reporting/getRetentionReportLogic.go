package reporting

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetRetentionReportLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetRetentionReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRetentionReportLogic {
	return &GetRetentionReportLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetRetentionReportLogic) GetRetentionReport(req *types.RetentionReportReq) (*types.RetentionReportResp, error) {
	reply, err := l.svcCtx.OpsRpc.GetRetentionReport(l.ctx, &ops.RetentionReportRequest{
		ReportType: req.Type, StartDate: req.StartDate, EndDate: req.EndDate,
	})
	if err != nil {
		return nil, err
	}
	out := &types.RetentionReportResp{Type: reply.ReportType, DayNos: reply.DayNos,
		Rows: make([]types.RetentionRow, 0, len(reply.Rows))}
	for _, row := range reply.Rows {
		out.Rows = append(out.Rows, toRetentionRow(row))
	}
	if reply.Total != nil {
		out.Total = toRetentionRow(reply.Total)
	}
	return out, nil
}
