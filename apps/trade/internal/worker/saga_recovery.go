package worker

import (
	"context"
	"encoding/json"
	"errors"

	"lucky/apps/assets/assets"
	"lucky/apps/gacha/gacha"
	"lucky/apps/marketing/marketing"
	"lucky/apps/trade/internal/logic"
	"lucky/apps/trade/internal/store"
	"lucky/apps/trade/internal/svc"
	"lucky/pkg/utils/saga"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const sagaTypeExternalExpiry = "trade.external.expire"

type externalExpiryPayload struct {
	RequestID  string `json:"requestId"`
	AmountFen  int64  `json:"amountFen"`
	PaymentID  string `json:"paymentId"`
	QuoteToken string `json:"quoteToken"`
	FromStatus int32  `json:"fromStatus"`
	Reason     string `json:"reason"`
}

// newExpirySagaRunner 注册外部订单过期补偿 SAGA。
// 每一步都是幂等的释放/关闭动作；某一步失败时由 Runner 退避重试，
// 进程崩溃后由 startRecovery 定时 RunOnce 继续执行。
func newExpirySagaRunner(svcCtx *svc.ServiceContext) *saga.Runner {
	if svcCtx == nil || svcCtx.DB == nil {
		return nil
	}
	registry := saga.NewRegistry()
	registry.MustRegister(saga.Definition{
		Type: sagaTypeExternalExpiry,
		Steps: []saga.Step{
			{
				Name: "release_holds",
				Execute: func(ctx context.Context, inst *saga.Instance) error {
					payload, err := decodeExpiryPayload(inst)
					if err != nil {
						return saga.Permanent(err)
					}
					orderCtx := tenantctx.WithTenant(ctx, inst.TenantID)
					for _, requestID := range []string{payload.RequestID, logic.LoyaltyHoldID(payload.RequestID)} {
						if _, err := svcCtx.Assets.ReleaseHold(orderCtx, &assets.ReleaseHoldRequest{
							RequestId: requestID, Reason: payload.Reason,
						}); err != nil && !ignorableReleaseError(err) {
							return err
						}
					}
					return nil
				},
			},
			{
				Name: "release_quote",
				Execute: func(ctx context.Context, inst *saga.Instance) error {
					payload, err := decodeExpiryPayload(inst)
					if err != nil {
						return saga.Permanent(err)
					}
					if payload.QuoteToken == "" {
						return nil
					}
					orderCtx := tenantctx.WithTenant(ctx, inst.TenantID)
					if _, err := svcCtx.Marketing.ReleaseQuote(orderCtx, &marketing.ReleaseQuoteReq{
						RequestId: logic.QuoteRequestID(payload.RequestID), QuoteToken: payload.QuoteToken,
					}); err != nil && !ignorableReleaseError(err) {
						return err
					}
					return nil
				},
			},
			{
				Name: "release_gacha",
				Execute: func(ctx context.Context, inst *saga.Instance) error {
					payload, err := decodeExpiryPayload(inst)
					if err != nil {
						return saga.Permanent(err)
					}
					orderCtx := tenantctx.WithTenant(ctx, inst.TenantID)
					if _, err := svcCtx.Gacha.Release(orderCtx, &gacha.ReleaseRequest{
						RequestId: payload.RequestID, Reason: payload.Reason,
					}); err != nil && !ignorableReleaseError(err) {
						return err
					}
					return nil
				},
			},
			{
				Name: "expire_order",
				Execute: func(ctx context.Context, inst *saga.Instance) error {
					payload, err := decodeExpiryPayload(inst)
					if err != nil {
						return saga.Permanent(err)
					}
					orderCtx := tenantctx.WithTenant(ctx, inst.TenantID)
					order, err := svcCtx.Store.Get(orderCtx, payload.RequestID)
					if err != nil {
						if errors.Is(err, store.ErrNotFound) {
							return saga.Permanent(err)
						}
						return err
					}
					if store.IsOrderFinal(order.OrderStatus) || store.IsOrderDrawnOrGranted(order.OrderStatus) {
						return nil
					}
					if err := svcCtx.Store.Update(orderCtx, payload.RequestID, payload.AmountFen,
						store.PaymentStatusClosed, store.OrderStatusExpired, payload.PaymentID); err != nil {
						if errors.Is(err, store.ErrInvalidTransition) || errors.Is(err, store.ErrConflict) {
							return nil
						}
						return err
					}
					_ = svcCtx.Store.AddLog(orderCtx, payload.RequestID, payload.FromStatus,
						store.OrderStatusExpired, payload.Reason)
					return nil
				},
			},
		},
	})
	return saga.NewRunner(svcCtx.DB, registry)
}

func decodeExpiryPayload(inst *saga.Instance) (*externalExpiryPayload, error) {
	var payload externalExpiryPayload
	if err := json.Unmarshal(inst.Payload, &payload); err != nil {
		return nil, err
	}
	if payload.RequestID == "" {
		return nil, errors.New("requestId is required")
	}
	if payload.Reason == "" {
		payload.Reason = "external payment expired"
	}
	return &payload, nil
}

func ignorableReleaseError(err error) bool {
	code := status.Code(err)
	return code == codes.NotFound || code == codes.FailedPrecondition
}

// expireExternalOrder 将外部支付失败/关闭后的释放与关单收敛为一个可恢复 SAGA。
func expireExternalOrder(ctx context.Context, svcCtx *svc.ServiceContext, order *store.Order, runner *saga.Runner) {
	if !store.IsOrderBeforeDrawn(order.OrderStatus) {
		return
	}
	if runner == nil {
		runner = newExpirySagaRunner(svcCtx)
	}
	if runner == nil {
		logx.WithContext(ctx).Errorf("trade recovery expiry saga runner unavailable request_id=%s", order.RequestID)
		return
	}
	payload, err := json.Marshal(externalExpiryPayload{
		RequestID: order.RequestID, AmountFen: order.AmountFen, PaymentID: order.PaymentID,
		QuoteToken: order.QuoteToken, FromStatus: order.OrderStatus, Reason: "external payment expired",
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("trade recovery marshal expiry saga request_id=%s: %v", order.RequestID, err)
		return
	}
	inst, err := runner.Start(ctx, order.TenantID, sagaTypeExternalExpiry, order.RequestID, payload)
	if err != nil {
		logx.WithContext(ctx).Errorf("trade recovery start expiry saga request_id=%s: %v", order.RequestID, err)
		return
	}
	for i := 0; i < 6; i++ {
		if err := runner.Advance(ctx, inst.ID); err != nil {
			logx.WithContext(ctx).Errorf("trade recovery advance expiry saga request_id=%s: %v", order.RequestID, err)
			return
		}
	}
}
