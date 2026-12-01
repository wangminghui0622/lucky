package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTaskPlanPublicationApprovalLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetTaskPlanPublicationApprovalLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTaskPlanPublicationApprovalLogic {
	return &GetTaskPlanPublicationApprovalLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetTaskPlanPublicationApprovalLogic) GetTaskPlanPublicationApproval(in *ops.GetTaskPlanPublicationApprovalRequest) (*ops.TaskPlanPublicationApproval, error) {
	// todo: add your logic here and delete this line

	return &ops.TaskPlanPublicationApproval{}, nil
}
