package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListMetricDefinitionsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListMetricDefinitionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListMetricDefinitionsLogic {
	return &ListMetricDefinitionsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 报表（，ReportingService）
func (l *ListMetricDefinitionsLogic) ListMetricDefinitions(in *ops.ListMetricDefinitionsRequest) (*ops.ListMetricDefinitionsReply, error) {
	// todo: add your logic here and delete this line

	return &ops.ListMetricDefinitionsReply{}, nil
}
