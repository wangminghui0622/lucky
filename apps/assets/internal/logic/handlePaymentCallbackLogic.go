package logic

import (
	"context"

	"lucky/apps/assets/assets"
	"lucky/apps/assets/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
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
	p, err := l.svcCtx.Store.MarkPaymentPaid(l.ctx, in.Provider, in.PaymentId, in.RequestId, in.ProviderEventId, in.Payload)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &assets.PaymentCallbackResponse{Accepted: true, Status: assets.PaymentStatus(p.Status + 1)}, nil
}
