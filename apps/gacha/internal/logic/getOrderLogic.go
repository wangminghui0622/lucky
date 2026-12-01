package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetOrderLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetOrderLogic {
	return &GetOrderLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetOrderLogic) GetOrder(in *gacha.GetOrderRequest) (*gacha.OrderResponse, error) {
	order, err := l.svcCtx.Store.GetOrder(l.ctx, in.RequestId, in.UserId)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &gacha.OrderResponse{Order: toOrder(order)}, nil
}
