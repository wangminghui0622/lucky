package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type PublishPoolLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPublishPoolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishPoolLogic {
	return &PublishPoolLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *PublishPoolLogic) PublishPool(in *gacha.PublishPoolRequest) (*gacha.PoolResponse, error) {
	pool, err := l.svcCtx.Store.PublishPool(l.ctx, in.PoolId)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &gacha.PoolResponse{Pool: toPool(pool)}, nil
}
