package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListTasksLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListTasksLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListTasksLogic {
	return &ListTasksLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 任务计划（，TaskService 控制台侧）
func (l *ListTasksLogic) ListTasks(in *ops.ListTasksRequest) (*ops.ListTasksReply, error) {
	// todo: add your logic here and delete this line

	return &ops.ListTasksReply{}, nil
}
