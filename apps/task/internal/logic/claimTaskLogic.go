package logic

import (
	"context"

	"lucky/apps/task/internal/svc"
	"lucky/apps/task/task"

	"github.com/zeromicro/go-zero/core/logx"
)

type ClaimTaskLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewClaimTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ClaimTaskLogic {
	return &ClaimTaskLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ClaimTaskLogic) ClaimTask(in *task.ClaimTaskReq) (*task.ClaimTaskResp, error) {
	// todo: add your logic here and delete this line

	return &task.ClaimTaskResp{}, nil
}
