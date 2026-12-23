package logic

import (
	"context"
	"errors"
	"strings"

	"lucky/apps/assets/assets"
	"lucky/apps/assets/internal/payment"
	"lucky/apps/assets/internal/store"
	"lucky/apps/assets/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type HandlePaymentCallbackLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewHandlePaymentCallbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HandlePaymentCallbackLogic {
	return &HandlePaymentCallbackLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *HandlePaymentCallbackLogic) HandlePaymentCallback(in *assets.PaymentCallbackRequest) (*assets.PaymentCallbackResponse, error) {
	providerName := strings.ToLower(strings.TrimSpace(in.Provider))
	var provider payment.Provider
	var current *store.Payment

	if in.RequestId != "" {
		// JSON replay / mock callback with business request id. Load the local
		// payment first and verify the signed payload belongs to it.
		var err error
		current, err = l.svcCtx.Store.GetPayment(l.ctx, in.RequestId)
		if err != nil {
			return nil, mapError(l.ctx, err)
		}
		provider = providerForStoredPayment(l.svcCtx, current.Method, current.Provider)
		if provider == nil {
			return nil, status.Error(codes.FailedPrecondition, "payment provider not configured")
		}
		if providerName != "" && providerName != provider.Name() {
			return nil, status.Error(codes.InvalidArgument, "callback provider mismatch")
		}
	} else {
		// Raw channel callback: parse and verify the payload before looking up
		// the payment by the verified out_trade_no.
		provider = payment.FindProvider(l.svcCtx.PaymentProviders, providerName)
		if provider == nil {
			return nil, status.Error(codes.InvalidArgument, "payment provider not configured")
		}
	}

	event, err := provider.VerifyCallback(l.ctx, payment.CallbackInput{
		PaymentID: in.PaymentId, RequestID: in.RequestId,
		ProviderEventID: in.ProviderEventId, Payload: in.Payload, Headers: in.Headers,
	})
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if event.RequestID == "" {
		return nil, status.Error(codes.InvalidArgument, "callback missing request_id")
	}
	if current == nil {
		current, err = l.svcCtx.Store.GetPayment(l.ctx, event.RequestID)
		if errors.Is(err, store.ErrNotFound) {
			current, err = l.svcCtx.Store.FindPaymentByProviderOrder(l.ctx, provider.Name(), event.RequestID)
		}
		if err != nil {
			return nil, mapError(l.ctx, err)
		}
		expected := providerForStoredPayment(l.svcCtx, current.Method, current.Provider)
		if expected == nil || expected.Name() != provider.Name() {
			return nil, status.Error(codes.InvalidArgument, "callback provider mismatch")
		}
	}
	if event.RequestID != current.RequestID && event.RequestID != current.ProviderOrderID &&
		event.RequestID != payment.ProviderOutTradeNo(provider.Name(), current.RequestID) {
		return nil, status.Error(codes.FailedPrecondition, "callback request_id mismatch")
	}
	if !event.Paid {
		return callbackResponse(current, false, current.Status), nil
	}
	if event.AmountFen > 0 && event.AmountFen != current.AmountFen {
		return nil, status.Error(codes.FailedPrecondition, "callback amount mismatch")
	}
	paymentID := firstNonEmpty(event.PaymentID, in.PaymentId, event.RequestID)
	requestID := current.RequestID
	eventID := firstNonEmpty(event.ProviderEventID, in.ProviderEventId)
	p, err := l.svcCtx.Store.MarkPaymentPaid(l.ctx, provider.Name(), paymentID, requestID, eventID, in.Payload)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return callbackResponse(p, true, p.Status), nil
}

func callbackResponse(p *store.Payment, accepted bool, statusValue int32) *assets.PaymentCallbackResponse {
	out := &assets.PaymentCallbackResponse{
		Accepted: accepted,
		Status:   toProtoPaymentStatus(statusValue),
	}
	if p != nil {
		out.RequestId = p.RequestID
		out.Metadata = p.Metadata
		out.UserId = p.UserID
		out.AmountFen = p.AmountFen
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
