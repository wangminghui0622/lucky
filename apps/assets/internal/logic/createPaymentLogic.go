package logic

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"lucky/apps/assets/assets"
	"lucky/apps/assets/internal/payment"
	"lucky/apps/assets/internal/store"
	"lucky/apps/assets/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CreatePaymentLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreatePaymentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePaymentLogic {
	return &CreatePaymentLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *CreatePaymentLogic) CreatePayment(in *assets.CreatePaymentRequest) (*assets.PaymentResponse, error) {
	if strings.TrimSpace(in.RequestId) == "" || in.UserId <= 0 || in.AmountFen <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid payment request")
	}
	if in.Method < assets.PaymentMethod_PAYMENT_METHOD_ALIPAY || in.Method > assets.PaymentMethod_PAYMENT_METHOD_BANK_CARD {
		return nil, status.Error(codes.InvalidArgument, "invalid payment method")
	}
	// Check idempotency before resolving route/provider or calling the channel
	// so a retried request returns the existing payment unchanged.
	if existing, err := l.svcCtx.Store.GetPayment(l.ctx, in.RequestId); err == nil {
		if existing.UserID != in.UserId || existing.AmountFen != in.AmountFen ||
			existing.Method != int32(in.Method) || existing.Metadata != in.Metadata {
			return nil, status.Error(codes.FailedPrecondition, "payment request_id conflict")
		}
		return &assets.PaymentResponse{Payment: toPayment(existing)}, nil
	} else if !errors.Is(err, store.ErrNotFound) {
		return nil, mapError(l.ctx, err)
	}
	var provider payment.Provider
	route, err := resolvePaymentRoute(l.ctx, l.svcCtx, in.Method, in.Channel, in.Scene, in.RequestId)
	if err != nil {
		return nil, err
	}
	if route != nil {
		provider = route.Provider
	} else {
		provider = l.svcCtx.PaymentProviders[int32(in.Method)]
	}
	if provider == nil {
		return nil, status.Error(codes.InvalidArgument, "payment provider not configured")
	}
	expireAt := time.Unix(in.ExpireAt, 0)
	created, err := provider.Create(l.ctx, payment.CreateInput{
		RequestID: in.RequestId, UserID: in.UserId, AmountFen: in.AmountFen,
		Subject: in.Subject, ExpireAt: expireAt,
	})
	if err != nil {
		return nil, status.Error(codes.Unavailable, err.Error())
	}
	payParamsJSON := "{}"
	if len(created.PayParams) > 0 {
		raw, err := json.Marshal(created.PayParams)
		if err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
		payParamsJSON = string(raw)
	}
	p, err := l.svcCtx.Store.CreatePayment(l.ctx, in.RequestId, in.UserId, in.AmountFen,
		int32(in.Method), in.Subject, provider.Name(), created.ProviderOrderID, created.PayURL,
		in.Metadata, payParamsJSON, expireAt)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	out := toPayment(p)
	out.PayParams = p.PayParams
	return &assets.PaymentResponse{Payment: out}, nil
}
