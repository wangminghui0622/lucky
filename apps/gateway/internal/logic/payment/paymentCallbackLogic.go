package payment

import (
	"context"

	"lucky/apps/assets/assets"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/apps/trade/trade"

	"github.com/zeromicro/go-zero/core/logx"
)

type PaymentCallbackLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 支付回调
func NewPaymentCallbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PaymentCallbackLogic {
	return &PaymentCallbackLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PaymentCallbackLogic) PaymentCallback(req *types.PaymentCallbackReq) (*types.PaymentCallbackResp, error) {
	resp, err := l.svcCtx.AssetsRpc.HandlePaymentCallback(l.ctx, &assets.PaymentCallbackRequest{
		Provider:        req.Provider,
		PaymentId:       req.PaymentId,
		RequestId:       req.RequestId,
		ProviderEventId: req.ProviderEventId,
		Payload:         req.Payload,
	})
	if err != nil {
		return nil, err
	}
	// 回调已经落库。立即推进抽奖；失败也不影响渠道重试，客户端轮询会再次触发查单。
	if _, err := l.svcCtx.TradeRpc.ConfirmPayment(l.ctx, &trade.ConfirmPaymentRequest{
		RequestId: req.RequestId,
		PaymentId: req.PaymentId,
	}); err != nil {
		l.Logger.Errorf("confirm payment after callback failed request_id=%s: %v", req.RequestId, err)
	}
	status := "success"
	if !resp.Accepted {
		status = "ignored"
	}
	return &types.PaymentCallbackResp{Status: status}, nil
}
