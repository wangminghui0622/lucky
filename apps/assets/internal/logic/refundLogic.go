package logic

import (
	"context"

	"lucky/apps/assets/assets"
	"lucky/apps/assets/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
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
	refund, err := l.svcCtx.Store.Refund(l.ctx, in.RequestId, in.PaymentId, in.AmountFen, in.Reason)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &assets.RefundResponse{Refund: toRefund(refund)}, nil
}
