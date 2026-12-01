package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetBusinessDailyReportLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetBusinessDailyReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetBusinessDailyReportLogic {
	return &GetBusinessDailyReportLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 经营日报（读 gacha_report 读模型；ops-rpc 定时聚合）
func (l *GetBusinessDailyReportLogic) GetBusinessDailyReport(in *ops.BusinessDailyReportRequest) (*ops.BusinessDailyReportReply, error) {
	// todo: add your logic here and delete this line

	return &ops.BusinessDailyReportReply{}, nil
}
