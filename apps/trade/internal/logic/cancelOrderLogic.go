package logic

import (
	"context"

	"lucky/apps/trade/internal/store"
	"lucky/apps/trade/internal/svc"
	"lucky/apps/trade/trade"
	"lucky/pkg/utils/saga"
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
	if !store.CanCancelOrder(order.OrderStatus) {
		return nil, status.Error(codes.FailedPrecondition, "order already drawn")
	}
	ctx := tenantctx.Outgoing(l.ctx, tenant)
	inst, err := runClosingSagaWithRunner(ctx, l.svcCtx, nil, SagaTypeOrderCancel, order, in.Reason,
		store.OrderStatusClosed, store.PaymentStatusClosed)
	if err != nil {
		l.Logger.Errorf("cancel order saga request_id=%s: %v", in.RequestId, err)
		return nil, status.Error(codes.Internal, "cancel order failed")
	}
	if inst == nil || inst.State != saga.StateCompleted {
		return nil, status.Error(codes.Unavailable, "order cancellation is pending, retry")
	}
	return &trade.CancelOrderResponse{Canceled: true}, nil
}
