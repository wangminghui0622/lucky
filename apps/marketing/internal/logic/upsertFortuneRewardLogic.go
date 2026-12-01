package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpsertFortuneRewardLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpsertFortuneRewardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpsertFortuneRewardLogic {
	return &UpsertFortuneRewardLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UpsertFortuneRewardLogic) UpsertFortuneReward(in *marketing.UpsertFortuneRewardRequest) (*marketing.FortuneReward, error) {
	// todo: add your logic here and delete this line

	return &marketing.FortuneReward{}, nil
}
