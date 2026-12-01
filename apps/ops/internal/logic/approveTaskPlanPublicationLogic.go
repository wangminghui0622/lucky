package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ApproveTaskPlanPublicationLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewApproveTaskPlanPublicationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApproveTaskPlanPublicationLogic {
	return &ApproveTaskPlanPublicationLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ApproveTaskPlanPublicationLogic) ApproveTaskPlanPublication(in *ops.ApproveTaskPlanPublicationRequest) (*ops.TaskPlanPublicationApproval, error) {
	// todo: add your logic here and delete this line

	return &ops.TaskPlanPublicationApproval{}, nil
}
