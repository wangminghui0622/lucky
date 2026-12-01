package logic

import (
	"context"

	"lucky/apps/assets/assets"
	"lucky/apps/assets/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetPaymentLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetPaymentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPaymentLogic {
	return &GetPaymentLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetPaymentLogic) GetPayment(in *assets.GetPaymentRequest) (*assets.PaymentResponse, error) {
	p, err := l.svcCtx.Store.GetPayment(l.ctx, in.RequestId)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &assets.PaymentResponse{Payment: toPayment(p)}, nil
}
