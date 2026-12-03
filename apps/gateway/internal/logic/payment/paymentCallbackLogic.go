package payment

import (
	"context"

	"lucky/apps/assets/assets"
	matchlogic "lucky/apps/gateway/internal/logic/match"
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
		Headers:         req.Headers,
	})
	if err != nil {
		return nil, err
	}
	// 回调已经落库。先判断是否对对碰外部支付：是则直接创建对碰会话并核销报价；
	// 不是则继续走 trade 的抽奖/发奖流程。
	handled, matchErr := matchlogic.ConfirmMatchPayment(l.ctx, l.svcCtx, req.RequestId)
	if matchErr != nil {
		// 回调不失败，客户端短轮询 /memory-match/payments/:requestId 会继续重试。
		l.Logger.Errorf("confirm match payment after callback failed request_id=%s: %v", req.RequestId, matchErr)
	}
	if !handled {
		if _, err := l.svcCtx.TradeRpc.ConfirmPayment(l.ctx, &trade.ConfirmPaymentRequest{
			RequestId: req.RequestId,
			PaymentId: req.PaymentId,
		}); err != nil {
			// 支付单已落库；返回失败让渠道重试，重试会继续完成发放。
			l.Logger.Errorf("confirm payment after callback failed request_id=%s: %v", req.RequestId, err)
			return nil, err
		}
	}
	status := "success"
	if !resp.Accepted {
		status = "ignored"
	}
	return &types.PaymentCallbackResp{Status: status}, nil
}
