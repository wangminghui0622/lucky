package logic

import (
	"context"

	"lucky/apps/task/internal/svc"
	"lucky/apps/task/task"

	"github.com/zeromicro/go-zero/core/logx"
)

type ClaimPassRewardLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewClaimPassRewardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ClaimPassRewardLogic {
	return &ClaimPassRewardLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ClaimPassRewardLogic) ClaimPassReward(in *task.ClaimPassRewardReq) (*task.ClaimPassRewardResp, error) {
	// todo: add your logic here and delete this line

	return &task.ClaimPassRewardResp{}, nil
}
