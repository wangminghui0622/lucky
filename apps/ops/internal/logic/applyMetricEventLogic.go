package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ApplyMetricEventLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewApplyMetricEventLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApplyMetricEventLogic {
	return &ApplyMetricEventLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 指标事件应用（：integration 指标管线接入；内部 RPC 无 HTTP 路由）
func (l *ApplyMetricEventLogic) ApplyMetricEvent(in *ops.ApplyMetricEventRequest) (*ops.ApplyMetricEventReply, error) {
	// todo: add your logic here and delete this line

	return &ops.ApplyMetricEventReply{}, nil
}
