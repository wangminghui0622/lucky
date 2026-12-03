package logic

import (
	"context"
	"time"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/store"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ReserveLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewReserveLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReserveLogic {
	return &ReserveLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ReserveLogic) Reserve(in *gacha.ReserveRequest) (*gacha.OrderResponse, error) {
	var expireAt time.Time
	if in.ExpireAt > 0 {
		expireAt = time.Unix(in.ExpireAt, 0)
	}
	order, err := l.svcCtx.Store.Reserve(l.ctx, store.ReserveInput{
		RequestID:     in.RequestId,
		PoolID:        in.PoolId,
		UserID:        in.UserId,
		Count:         in.Count,
		PaymentMethod: int32(in.PaymentMethod),
		EngineSeed:    in.EngineSeed,
		ExpireAt:      expireAt,
	})
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &gacha.OrderResponse{Order: toOrder(order)}, nil
}
