package logic

import (
	"context"

	"lucky/apps/trade/internal/svc"
	"lucky/apps/trade/trade"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ConfirmPaymentLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewConfirmPaymentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConfirmPaymentLogic {
	return &ConfirmPaymentLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ConfirmPaymentLogic) ConfirmPayment(in *trade.ConfirmPaymentRequest) (*trade.OrderResponse, error) {
	if _, err := tenantID(l.ctx); err != nil {
		return nil, err
	}
	if in.RequestId == "" {
		return nil, status.Error(codes.InvalidArgument, "request_id is required")
	}
	order, err := l.svcCtx.Store.Get(l.ctx, in.RequestId)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	if in.PaymentId != "" && order.PaymentID != "" && in.PaymentId != order.PaymentID {
		return nil, status.Error(codes.FailedPrecondition, "payment_id mismatch")
	}
	// 支付回调已完成渠道验签和支付单落库，这里直接发放；轮询接口仍会走主动查单。
	flow := newPaymentFlow(l.ctx, l.svcCtx)
	synced, err := flow.confirmPaid(order)
	if err != nil {
		return nil, err
	}
	return flow.buildResponse(synced)
}
