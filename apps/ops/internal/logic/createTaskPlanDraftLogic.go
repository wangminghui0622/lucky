package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateTaskPlanDraftLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateTaskPlanDraftLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateTaskPlanDraftLogic {
	return &CreateTaskPlanDraftLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CreateTaskPlanDraftLogic) CreateTaskPlanDraft(in *ops.CreateTaskPlanDraftRequest) (*ops.TaskPlan, error) {
	// todo: add your logic here and delete this line

	return &ops.TaskPlan{}, nil
}
