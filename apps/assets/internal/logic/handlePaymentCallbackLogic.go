package logic

import (
	"context"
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
		// 已带业务请求 ID（Mock/手工重放）：先找到支付单再确定渠道。
		var err error
		current, err = l.svcCtx.Store.GetPayment(l.ctx, in.RequestId)
		if err != nil {
			return nil, mapError(l.ctx, err)
		}
		provider = l.svcCtx.PaymentProviders[current.Method]
		if provider == nil {
			return nil, status.Error(codes.FailedPrecondition, "payment provider not configured")
		}
		if providerName != "" && providerName != provider.Name() {
			return nil, status.Error(codes.InvalidArgument, "callback provider mismatch")
		}
	} else {
		// 真实渠道原始回调：先按路径渠道验签/解密，再从事件里取 request_id。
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
	if current == nil {
		if event.RequestID == "" {
			return nil, status.Error(codes.InvalidArgument, "callback missing request_id")
		}
		current, err = l.svcCtx.Store.GetPayment(l.ctx, event.RequestID)
		if err != nil {
			return nil, mapError(l.ctx, err)
		}
		expected := l.svcCtx.PaymentProviders[current.Method]
		if expected == nil || expected.Name() != provider.Name() {
			return nil, status.Error(codes.InvalidArgument, "callback provider mismatch")
		}
	}
	if !event.Paid {
		return &assets.PaymentCallbackResponse{Accepted: false, Status: assets.PaymentStatus(current.Status + 1)}, nil
	}
	if event.AmountFen > 0 && event.AmountFen != current.AmountFen {
		return nil, status.Error(codes.FailedPrecondition, "callback amount mismatch")
	}
	paymentID := firstNonEmpty(event.PaymentID, in.PaymentId, in.RequestId)
	requestID := firstNonEmpty(event.RequestID, in.RequestId)
	eventID := firstNonEmpty(event.ProviderEventID, in.ProviderEventId)
	p, err := l.svcCtx.Store.MarkPaymentPaid(l.ctx, provider.Name(), paymentID, requestID, eventID, in.Payload)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &assets.PaymentCallbackResponse{Accepted: true, Status: assets.PaymentStatus(p.Status + 1)}, nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
