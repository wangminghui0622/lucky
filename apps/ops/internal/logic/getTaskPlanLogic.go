package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTaskPlanLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetTaskPlanLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTaskPlanLogic {
	return &GetTaskPlanLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetTaskPlanLogic) GetTaskPlan(in *ops.GetTaskPlanRequest) (*ops.TaskPlan, error) {
	// todo: add your logic here and delete this line

	return &ops.TaskPlan{}, nil
}
