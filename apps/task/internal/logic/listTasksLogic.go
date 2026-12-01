package logic

import (
	"context"

	"lucky/apps/task/internal/svc"
	"lucky/apps/task/task"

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

// ApplyTaskProgress/UnlockPass 为内部 RPC（网关购买挂钩/通行证解锁，无 HTTP 路由）
func (l *ListTasksLogic) ListTasks(in *task.ListTasksReq) (*task.ListTasksResp, error) {
	// todo: add your logic here and delete this line

	return &task.ListTasksResp{}, nil
}
