package logic

import (
	"context"

	"lucky/apps/trade/internal/svc"
	"lucky/apps/trade/trade"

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

func (l *GetOrderLogic) GetOrder(in *trade.GetOrderRequest) (*trade.OrderResponse, error) {
	// todo: add your logic here and delete this line

	return &trade.OrderResponse{}, nil
}
