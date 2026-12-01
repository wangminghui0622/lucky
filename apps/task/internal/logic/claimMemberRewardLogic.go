package logic

import (
	"context"

	"lucky/apps/task/internal/svc"
	"lucky/apps/task/task"

	"github.com/zeromicro/go-zero/core/logx"
)

type ClaimMemberRewardLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewClaimMemberRewardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ClaimMemberRewardLogic {
	return &ClaimMemberRewardLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ClaimMemberRewardLogic) ClaimMemberReward(in *task.ClaimMemberRewardReq) (*task.ClaimMemberRewardResp, error) {
	// todo: add your logic here and delete this line

	return &task.ClaimMemberRewardResp{}, nil
}
