package logic

import (
	"context"

	"lucky/apps/task/internal/svc"
	"lucky/apps/task/task"

	"github.com/zeromicro/go-zero/core/logx"
)

type ApplyTaskProgressLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewApplyTaskProgressLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApplyTaskProgressLogic {
	return &ApplyTaskProgressLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ApplyTaskProgressLogic) ApplyTaskProgress(in *task.ApplyTaskProgressReq) (*task.ApplyTaskProgressResp, error) {
	// todo: add your logic here and delete this line

	return &task.ApplyTaskProgressResp{}, nil
}
