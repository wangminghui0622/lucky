package logic

import (
	"context"
	"time"

	"lucky/apps/assets/assets"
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
	if in.Method < assets.PaymentMethod_PAYMENT_METHOD_ALIPAY || in.Method > assets.PaymentMethod_PAYMENT_METHOD_BANK_CARD {
		return nil, status.Error(codes.InvalidArgument, "invalid payment method")
	}
	expireAt := time.Unix(in.ExpireAt, 0)
	p, err := l.svcCtx.Store.CreatePayment(l.ctx, in.RequestId, in.UserId, in.AmountFen,
		int32(in.Method), in.Subject, expireAt)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &assets.PaymentResponse{Payment: toPayment(p)}, nil
}
