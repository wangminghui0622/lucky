package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListFortuneRewardsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListFortuneRewardsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListFortuneRewardsLogic {
	return &ListFortuneRewardsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ── 吉祥值奖励配置 ──
func (l *ListFortuneRewardsLogic) ListFortuneRewards(in *marketing.ListFortuneRewardsRequest) (*marketing.ListFortuneRewardsReply, error) {
	// todo: add your logic here and delete this line

	return &marketing.ListFortuneRewardsReply{}, nil
}
