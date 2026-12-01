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
	return nil, status.Error(codes.Unimplemented, "external payment not implemented")
}
