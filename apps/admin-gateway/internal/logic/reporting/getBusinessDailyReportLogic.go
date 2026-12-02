package reporting

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetBusinessDailyReportLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetBusinessDailyReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetBusinessDailyReportLogic {
	return &GetBusinessDailyReportLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetBusinessDailyReportLogic) GetBusinessDailyReport(req *types.ReportRangeReq) (*types.BusinessDailyReportResp, error) {
	reply, err := l.svcCtx.OpsRpc.GetBusinessDailyReport(l.ctx, &ops.BusinessDailyReportRequest{
		StartDate: req.StartDate, EndDate: req.EndDate,
	})
	if err != nil {
		return nil, err
	}
	return &types.BusinessDailyReportResp{
		Summary: toBusinessSummary(reply.Summary),
		Month:   toBusinessSummary(reply.Month),
		Rows:    toBusinessRows(reply.Rows),
	}, nil
}
