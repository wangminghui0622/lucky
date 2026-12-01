package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/store"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreatePoolLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreatePoolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePoolLogic {
	return &CreatePoolLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CreatePoolLogic) CreatePool(in *gacha.CreatePoolRequest) (*gacha.PoolResponse, error) {
	pool, err := l.svcCtx.Store.CreatePool(l.ctx, store.CreatePoolInput{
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
