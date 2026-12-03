package logic

import (
	"context"
	"errors"

	"lucky/apps/assets/assets"
	"lucky/apps/assets/internal/store"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func mapError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	logx.WithContext(ctx).Errorf("assets store: %v", err)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return status.Error(codes.NotFound, "not found")
	case errors.Is(err, store.ErrInsufficient):
		return status.Error(codes.FailedPrecondition, "insufficient balance")
	case errors.Is(err, store.ErrConflict):
		return status.Error(codes.FailedPrecondition, "state conflict")
	case errors.Is(err, store.ErrInvalid):
		return status.Error(codes.InvalidArgument, "invalid request")
	case errors.Is(err, store.ErrUnauthenticated):
		return status.Error(codes.Unauthenticated, "tenant_id missing")
	default:
		return status.Error(codes.Internal, "internal error")
	}
}

func toPayment(p *store.Payment) *assets.PaymentOrder {
	if p == nil {
		return nil
	}
	var paidAt int64
	if p.PaidAt != nil {
		paidAt = p.PaidAt.Unix()
	}
	return &assets.PaymentOrder{
		RequestId:       p.RequestID,
		UserId:          p.UserID,
		AmountFen:       p.AmountFen,
		Method:          assets.PaymentMethod(p.Method),
		Provider:        p.Provider,
		ProviderOrderId: p.ProviderOrderID,
		Status:          assets.PaymentStatus(p.Status + 1),
		PayUrl:          p.PayURL,
		Metadata:        p.Metadata,
		PayParams:       p.PayParams,
		ExpireAt:        p.ExpireAt.Unix(),
		PaidAt:          paidAt,
		CreatedAt:       p.CreatedAt.Unix(),
	}
}

func toRefund(r *store.Refund) *assets.RefundOrder {
	if r == nil {
		return nil
	}
	return &assets.RefundOrder{
		RequestId: r.RequestID, PaymentId: r.PaymentID, AmountFen: r.AmountFen,
		Status: assets.RefundStatus(r.Status + 1), Reason: r.Reason,
		ProviderRefundId: r.ProviderRefundID, CreatedAt: r.CreatedAt.Unix(),
	}
}

func toWallet(w *store.Wallet) *assets.Wallet {
	if w == nil {
		return nil
	}
	return &assets.Wallet{
		UserId: w.UserID, WalletKind: assets.WalletKind(w.WalletKind), Currency: w.Currency,
		AvailableFen: w.AvailableFen, HeldFen: w.HeldFen, Version: w.Version,
	}
}
