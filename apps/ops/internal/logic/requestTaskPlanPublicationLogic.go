package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type RequestTaskPlanPublicationLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRequestTaskPlanPublicationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RequestTaskPlanPublicationLogic {
	return &RequestTaskPlanPublicationLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *RequestTaskPlanPublicationLogic) RequestTaskPlanPublication(in *ops.RequestTaskPlanPublicationRequest) (*ops.TaskPlanPublicationApproval, error) {
	// todo: add your logic here and delete this line

	return &ops.TaskPlanPublicationApproval{}, nil
}
