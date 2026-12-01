package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetRetentionReportLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetRetentionReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRetentionReportLogic {
	return &GetRetentionReportLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 留存报表（读 gacha_report 5 张留存表；ops-rpc 定时聚合）
func (l *GetRetentionReportLogic) GetRetentionReport(in *ops.RetentionReportRequest) (*ops.RetentionReportReply, error) {
	// todo: add your logic here and delete this line

	return &ops.RetentionReportReply{}, nil
}
