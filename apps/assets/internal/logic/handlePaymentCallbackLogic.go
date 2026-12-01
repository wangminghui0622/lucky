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
	return &HandlePaymentCallbackLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *HandlePaymentCallbackLogic) HandlePaymentCallback(in *assets.PaymentCallbackRequest) (*assets.PaymentCallbackResponse, error) {
	// todo: add your logic here and delete this line

	return &assets.PaymentCallbackResponse{}, nil
}
