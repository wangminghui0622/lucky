package payment

import (
	"context"
	"strings"

	"lucky/apps/assets/assets"
	identitylogic "lucky/apps/gateway/internal/logic/identity"
	matchlogic "lucky/apps/gateway/internal/logic/match"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/apps/trade/trade"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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
	if !resp.Accepted {
		return &types.PaymentCallbackResp{Status: "ignored"}, nil
	}
	requestID := strings.TrimSpace(resp.RequestId)
	if requestID == "" {
		requestID = strings.TrimSpace(req.RequestId)
	}
	if requestID == "" {
		return nil, status.Error(codes.Internal, "payment callback missing request id")
	}
	paymentID := strings.TrimSpace(req.PaymentId)
	biz := identitylogic.PaymentBiz(resp.Metadata)
	switch {
	case identitylogic.IsRechargeBiz(biz):
		if err := identitylogic.ConfirmRechargePayment(l.ctx, l.svcCtx, requestID); err != nil {
			l.Logger.Errorf("credit recharge after callback failed request_id=%s: %v", requestID, err)
			return nil, err
		}
	case biz == "match":
		handled, err := matchlogic.ConfirmMatchPayment(l.ctx, l.svcCtx, requestID)
		if err != nil {
			l.Logger.Errorf("confirm match payment after callback failed request_id=%s: %v", requestID, err)
			return nil, err
		}
		if !handled {
			l.Logger.Errorf("match payment handler not found after callback request_id=%s", requestID)
			return nil, status.Error(codes.Internal, "match payment not found")
		}
	case biz == "gacha" || biz == "infinite" || biz == "trade":
		if _, err := l.svcCtx.TradeRpc.ConfirmPayment(l.ctx, &trade.ConfirmPaymentRequest{
			RequestId: requestID,
			PaymentId: paymentID,
		}); err != nil {
			l.Logger.Errorf("confirm payment after callback failed request_id=%s: %v", requestID, err)
			return nil, err
		}
	default:
		// Legacy payments without a biz marker: preserve the old match-then-trade
		// dispatch order.
		handled, matchErr := matchlogic.ConfirmMatchPayment(l.ctx, l.svcCtx, requestID)
		if matchErr != nil {
			l.Logger.Errorf("confirm match payment after callback failed request_id=%s: %v", requestID, matchErr)
			return nil, matchErr
		}
		if !handled {
			if _, err := l.svcCtx.TradeRpc.ConfirmPayment(l.ctx, &trade.ConfirmPaymentRequest{
				RequestId: requestID,
				PaymentId: paymentID,
			}); err != nil {
				l.Logger.Errorf("confirm payment after callback failed request_id=%s: %v", requestID, err)
				return nil, err
			}
		}
	}
	return &types.PaymentCallbackResp{Status: "success"}, nil
}
