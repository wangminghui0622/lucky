package logic

import (
	"context"
	"errors"

	"lucky/apps/assets/assets"
	"lucky/apps/assets/internal/payment"
	"lucky/apps/assets/internal/store"
	"lucky/apps/assets/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type RefundLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRefundLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RefundLogic {
	return &RefundLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *RefundLogic) Refund(in *assets.RefundRequest) (*assets.RefundResponse, error) {
	if existing, err := l.svcCtx.Store.GetRefund(l.ctx, in.RequestId); err == nil {
		return &assets.RefundResponse{Refund: toRefund(existing)}, nil
	} else if !errors.Is(err, store.ErrNotFound) {
		return nil, mapError(l.ctx, err)
	}

	original, err := l.svcCtx.Store.GetPayment(l.ctx, in.PaymentId)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	if original.Status != store.PaymentOrderPaid {
		return nil, status.Error(codes.FailedPrecondition, "payment is not refundable")
	}
	provider := providerForStoredPayment(l.svcCtx, original.Method, original.Provider)
	if provider == nil {
		return nil, status.Error(codes.FailedPrecondition, "payment provider not configured")
	}
	result, err := provider.Refund(l.ctx, payment.RefundInput{
		RequestID: in.RequestId, PaymentID: in.PaymentId, AmountFen: in.AmountFen, Reason: in.Reason,
	})
	if err != nil {
		return nil, status.Error(codes.Unavailable, err.Error())
	}
	refund, err := l.svcCtx.Store.Refund(l.ctx, in.RequestId, in.PaymentId, in.AmountFen, in.Reason, result.ProviderRefundID)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &assets.RefundResponse{Refund: toRefund(refund)}, nil
}
