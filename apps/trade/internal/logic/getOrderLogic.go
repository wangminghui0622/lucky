package logic

import (
	"context"

	"lucky/apps/trade/internal/store"
	"lucky/apps/trade/internal/svc"
	"lucky/apps/trade/trade"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GetOrderLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetOrderLogic {
	return &GetOrderLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetOrderLogic) GetOrder(in *trade.GetOrderRequest) (*trade.OrderResponse, error) {
	if _, err := tenantID(l.ctx); err != nil {
		return nil, err
	}
	order, err := l.svcCtx.Store.Get(l.ctx, in.RequestId)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	if in.UserId > 0 && order.UserID != in.UserId {
		return nil, status.Error(codes.PermissionDenied, "forbidden")
	}
	if order.Mode == store.ModeInfinite {
		if order.PaymentMethod == int32(trade.PaymentMethod_PAYMENT_METHOD_WALLET) {
			resp, err := NewBuyLogic(l.ctx, l.svcCtx).runInfinite(order)
			if err != nil {
				return nil, err
			}
			return &trade.OrderResponse{Order: resp.Order}, nil
		}
		return newPaymentFlow(l.ctx, l.svcCtx).response(order)
	}
	if order.PaymentMethod == int32(trade.PaymentMethod_PAYMENT_METHOD_WALLET) {
		resp, err := NewBuyLogic(l.ctx, l.svcCtx).run(order)
		if err != nil {
			return nil, err
		}
		return &trade.OrderResponse{Order: resp.Order}, nil
	}
	return newPaymentFlow(l.ctx, l.svcCtx).response(order)
}
