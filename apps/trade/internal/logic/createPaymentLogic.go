package logic

import (
	"context"

	"lucky/apps/trade/internal/svc"
	"lucky/apps/trade/trade"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreatePaymentLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreatePaymentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePaymentLogic {
	return &CreatePaymentLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CreatePaymentLogic) CreatePayment(in *trade.CreatePaymentRequest) (*trade.CreatePaymentResponse, error) {
	// todo: add your logic here and delete this line

	return &trade.CreatePaymentResponse{}, nil
}
