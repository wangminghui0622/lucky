package payment

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"

	"lucky/apps/assets/assets"
	identitylogic "lucky/apps/gateway/internal/logic/identity"
	matchlogic "lucky/apps/gateway/internal/logic/match"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/apps/task/task"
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
		l.applyTaskProgress(resp, requestID)
	case biz == "gacha" || biz == "infinite" || biz == "trade":
		if _, err := l.svcCtx.TradeRpc.ConfirmPayment(l.ctx, &trade.ConfirmPaymentRequest{
			RequestId: requestID,
			PaymentId: paymentID,
		}); err != nil {
			l.Logger.Errorf("confirm payment after callback failed request_id=%s: %v", requestID, err)
			return nil, err
		}
		l.applyTaskProgress(resp, requestID)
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
		l.applyTaskProgress(resp, requestID)
	}
	return &types.PaymentCallbackResp{Status: "success"}, nil
}

func paymentTaskSpend(metadata string, fallback int64) int64 {
	var meta struct {
		PayableFen int64 `json:"payableFen"`
	}
	if json.Unmarshal([]byte(metadata), &meta) == nil && meta.PayableFen > 0 {
		return meta.PayableFen
	}
	if fallback > 0 {
		return fallback
	}
	return 0
}

func paymentTaskEventID(requestID string) string {
	requestID = strings.TrimSpace(requestID)
	eventID := "pay:" + requestID
	if len(eventID) <= 64 {
		return eventID
	}
	sum := sha256.Sum256([]byte(requestID))
	return "pay:" + hex.EncodeToString(sum[:16])
}

// applyTaskProgress advances spend tasks and pass XP once a purchase payment
// has been confirmed. The event id makes retries idempotent.
func (l *PaymentCallbackLogic) applyTaskProgress(resp *assets.PaymentCallbackResponse, requestID string) {
	if l.svcCtx.TaskRpc == nil || resp == nil || resp.UserId <= 0 || requestID == "" {
		return
	}
	amount := paymentTaskSpend(resp.Metadata, resp.AmountFen)
	if amount <= 0 {
		return
	}
	if _, err := l.svcCtx.TaskRpc.ApplyTaskProgress(l.ctx, &task.ApplyTaskProgressReq{
		UserId: resp.UserId, EventId: paymentTaskEventID(requestID),
		Metric: task.TaskMetric_TASK_METRIC_DRAW_SPEND_MINOR, Amount: amount,
	}); err != nil {
		l.Logger.Errorf("apply task progress after callback failed request_id=%s: %v", requestID, err)
	}
}
