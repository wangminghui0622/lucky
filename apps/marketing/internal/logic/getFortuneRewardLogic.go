package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetFortuneRewardLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetFortuneRewardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFortuneRewardLogic {
	return &GetFortuneRewardLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetFortuneRewardLogic) GetFortuneReward(in *marketing.GetFortuneRewardRequest) (*marketing.FortuneReward, error) {
	// todo: add your logic here and delete this line

	return &marketing.FortuneReward{}, nil
}
