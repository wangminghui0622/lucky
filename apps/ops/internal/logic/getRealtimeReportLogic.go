package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetRealtimeReportLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetRealtimeReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRealtimeReportLogic {
	return &GetRealtimeReportLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 实时报表（今天/昨天 10 分钟桶；ops-rpc 直接查询业务库）
func (l *GetRealtimeReportLogic) GetRealtimeReport(in *ops.RealtimeReportRequest) (*ops.RealtimeReportReply, error) {
	// todo: add your logic here and delete this line

	return &ops.RealtimeReportReply{}, nil
}
