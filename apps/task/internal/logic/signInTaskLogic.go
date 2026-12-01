package logic

import (
	"context"

	"lucky/apps/task/internal/svc"
	"lucky/apps/task/task"

	"github.com/zeromicro/go-zero/core/logx"
)

type SignInTaskLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSignInTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SignInTaskLogic {
	return &SignInTaskLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *SignInTaskLogic) SignInTask(in *task.SignInTaskReq) (*task.SignInTaskResp, error) {
	// todo: add your logic here and delete this line

	return &task.SignInTaskResp{}, nil
}
