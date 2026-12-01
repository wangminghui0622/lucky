package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/store"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdatePoolLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdatePoolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdatePoolLogic {
	return &UpdatePoolLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UpdatePoolLogic) UpdatePool(in *gacha.UpdatePoolRequest) (*gacha.PoolResponse, error) {
	pool, err := l.svcCtx.Store.UpdatePool(l.ctx, store.UpdatePoolInput{
		ID:           in.PoolId,
		Name:         in.Name,
		TotalTickets: int64(in.TotalTickets),
		PriceFen:     in.PriceFen,
		BucketCount:  in.BucketCount,
		ConfigJSON:   in.ConfigJson,
		Prizes:       toPrizeInputs(in.Prizes),
	})
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &gacha.PoolResponse{Pool: toPool(pool)}, nil
}
