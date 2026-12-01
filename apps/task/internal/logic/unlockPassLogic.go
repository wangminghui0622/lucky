package logic

import (
	"context"

	"lucky/apps/task/internal/svc"
	"lucky/apps/task/task"

	"github.com/zeromicro/go-zero/core/logx"
)

type UnlockPassLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUnlockPassLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UnlockPassLogic {
	return &UnlockPassLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UnlockPassLogic) UnlockPass(in *task.UnlockPassReq) (*task.UnlockPassResp, error) {
	// todo: add your logic here and delete this line

	return &task.UnlockPassResp{}, nil
}
