package logic

import (
	"context"

	"lucky/apps/assets/assets"
	"lucky/apps/gacha/gacha"
	"lucky/apps/trade/internal/store"
	"lucky/apps/trade/internal/svc"
	"lucky/apps/trade/trade"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CancelOrderLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCancelOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CancelOrderLogic {
	return &CancelOrderLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *CancelOrderLogic) CancelOrder(in *trade.CancelOrderRequest) (*trade.CancelOrderResponse, error) {
	tenant, err := tenantID(l.ctx)
	if err != nil {
		return nil, err
	}
	order, err := l.svcCtx.Store.Get(l.ctx, in.RequestId)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	if order.OrderStatus >= store.OrderStatusDrawn && order.OrderStatus != store.OrderStatusFailed {
		return nil, status.Error(codes.FailedPrecondition, "order already drawn")
	}
	ctx := tenantctx.Outgoing(l.ctx, tenant)
	_, _ = l.svcCtx.Assets.ReleaseHold(ctx, &assets.ReleaseHoldRequest{RequestId: in.RequestId, Reason: in.Reason})
	_, _ = l.svcCtx.Assets.ReleaseHold(ctx, &assets.ReleaseHoldRequest{RequestId: LoyaltyHoldID(in.RequestId), Reason: in.Reason})
	_ = releaseMarketingQuote(ctx, l.svcCtx, in.RequestId, order.QuoteToken)
	_, _ = l.svcCtx.Gacha.Release(ctx, &gacha.ReleaseRequest{RequestId: in.RequestId, Reason: in.Reason})
	if err := l.svcCtx.Store.Update(l.ctx, in.RequestId, order.AmountFen, store.PaymentStatusClosed, store.OrderStatusClosed, ""); err != nil {
		return nil, mapError(l.ctx, err)
	}
	_ = l.svcCtx.Store.AddLog(l.ctx, in.RequestId, order.OrderStatus, store.OrderStatusClosed, in.Reason)
	return &trade.CancelOrderResponse{Canceled: true}, nil
}
