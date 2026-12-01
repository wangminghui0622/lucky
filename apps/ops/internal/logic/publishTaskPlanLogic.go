package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type PublishTaskPlanLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPublishTaskPlanLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishTaskPlanLogic {
	return &PublishTaskPlanLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *PublishTaskPlanLogic) PublishTaskPlan(in *ops.PublishTaskPlanRequest) (*ops.TaskPlan, error) {
	// todo: add your logic here and delete this line

	return &ops.TaskPlan{}, nil
}
