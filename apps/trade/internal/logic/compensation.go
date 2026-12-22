package logic

import (
	"context"
	"encoding/json"
	"errors"

	"lucky/apps/assets/assets"
	"lucky/apps/gacha/gacha"
	"lucky/apps/trade/internal/store"
	"lucky/apps/trade/internal/svc"
	"lucky/pkg/utils/saga"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	// SagaTypeExternalExpire 外部支付失败/关闭后的订单过期补偿。
	SagaTypeExternalExpire = "trade.external.expire"
	// SagaTypeWalletExpire 钱包/零现金订单过期补偿。
	SagaTypeWalletExpire = "trade.wallet.expire"
	// SagaTypeOrderCancel 用户取消订单补偿。
	SagaTypeOrderCancel = "trade.order.cancel"
	// SagaTypeOrderAbort 钱包购买失败时的订单中止补偿。
	SagaTypeOrderAbort = "trade.order.abort"
	// SagaTypePaidRefund 已支付但预占/开奖确定失败后的退款补偿。
	SagaTypePaidRefund = "trade.paid.refund"
	// SagaTypeOrderSettle 钱包购买开奖后的扣款、核销报价和履约。
	SagaTypeOrderSettle = "trade.order.settle"

	orderClosingStepCount = 4
	paidRefundStepCount   = 4
	orderSettleStepCount  = 4
)

type orderSettlePayload struct {
	RequestID          string `json:"requestId"`
	AmountFen          int64  `json:"amountFen"`
	PaymentID          string `json:"paymentId"`
	QuoteToken         string `json:"quoteToken"`
	Reason             string `json:"reason"`
	CashFen            int64  `json:"cashFen"`
	LoyaltyPointsDebit int64  `json:"loyaltyPointsDebit"`
}

type orderClosingPayload struct {
	RequestID     string `json:"requestId"`
	AmountFen     int64  `json:"amountFen"`
	PaymentID     string `json:"paymentId"`
	QuoteToken    string `json:"quoteToken"`
	FromStatus    int32  `json:"fromStatus"`
	Reason        string `json:"reason"`
	TargetStatus  int32  `json:"targetStatus,omitempty"`
	PaymentStatus int32  `json:"paymentStatus,omitempty"`
}

type paidRefundPayload struct {
	RequestID  string `json:"requestId"`
	AmountFen  int64  `json:"amountFen"`
	PaymentID  string `json:"paymentId"`
	QuoteToken string `json:"quoteToken"`
	FromStatus int32  `json:"fromStatus"`
	Reason     string `json:"reason"`
	RefundFen  int64  `json:"refundFen"`
}

// NewTradeSagaRunner 注册 trade 全部补偿 SAGA 定义。
// 同步调用和 worker 恢复扫描共用同一套 runner，确保 RunOnce 不会遇到未注册类型。
func NewTradeSagaRunner(svcCtx *svc.ServiceContext) *saga.Runner {
	if svcCtx == nil || svcCtx.DB == nil {
		return nil
	}
	registry := saga.NewRegistry()
	for _, sagaType := range []string{
		SagaTypeExternalExpire,
		SagaTypeWalletExpire,
		SagaTypeOrderCancel,
		SagaTypeOrderAbort,
	} {
		registry.MustRegister(saga.Definition{
			Type:        sagaType,
			Steps:       orderClosingSteps(svcCtx),
			MaxAttempts: 5,
		})
	}
	registry.MustRegister(saga.Definition{
		Type:        SagaTypePaidRefund,
		Steps:       paidRefundSteps(svcCtx),
		MaxAttempts: 5,
	})
	registry.MustRegister(saga.Definition{
		Type:        SagaTypeOrderSettle,
		Steps:       orderSettleSteps(svcCtx),
		MaxAttempts: 5,
	})
	return saga.NewRunner(svcCtx.DB, registry)
}

func orderClosingSteps(svcCtx *svc.ServiceContext) []saga.Step {
	return []saga.Step{
		{
			Name: "release_holds",
			Execute: func(ctx context.Context, inst *saga.Instance) error {
				payload, err := decodeClosingPayload(inst, store.OrderStatusExpired, store.PaymentStatusClosed)
				if err != nil {
					return saga.Permanent(err)
				}
				orderCtx := tenantctx.WithTenant(ctx, inst.TenantID)
				for _, requestID := range []string{payload.RequestID, LoyaltyHoldID(payload.RequestID)} {
					if _, err := svcCtx.Assets.ReleaseHold(orderCtx, &assets.ReleaseHoldRequest{
						RequestId: requestID, Reason: payload.Reason,
					}); err != nil && !ignorableSagaError(err) {
						return err
					}
				}
				return nil
			},
		},
		{
			Name: "release_quote",
			Execute: func(ctx context.Context, inst *saga.Instance) error {
				payload, err := decodeClosingPayload(inst, store.OrderStatusExpired, store.PaymentStatusClosed)
				if err != nil {
					return saga.Permanent(err)
				}
				orderCtx := tenantctx.WithTenant(ctx, inst.TenantID)
				if err := releaseMarketingQuote(orderCtx, svcCtx, payload.RequestID, payload.QuoteToken); err != nil && !ignorableSagaError(err) {
					return err
				}
				return nil
			},
		},
		{
			Name: "release_gacha",
			Execute: func(ctx context.Context, inst *saga.Instance) error {
				payload, err := decodeClosingPayload(inst, store.OrderStatusExpired, store.PaymentStatusClosed)
				if err != nil {
					return saga.Permanent(err)
				}
				orderCtx := tenantctx.WithTenant(ctx, inst.TenantID)
				if _, err := svcCtx.Gacha.Release(orderCtx, &gacha.ReleaseRequest{
					RequestId: payload.RequestID, Reason: payload.Reason,
				}); err != nil && !ignorableSagaError(err) {
					return err
				}
				return nil
			},
		},
		{
			Name: "close_order",
			Execute: func(ctx context.Context, inst *saga.Instance) error {
				payload, err := decodeClosingPayload(inst, store.OrderStatusExpired, store.PaymentStatusClosed)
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
				if order.OrderStatus == payload.TargetStatus {
					return nil
				}
				switch payload.TargetStatus {
				case store.OrderStatusExpired, store.OrderStatusClosed:
					// 已开奖/已履约订单不能被过期或取消覆盖。
					if store.IsOrderDrawnOrGranted(order.OrderStatus) {
						return nil
					}
					if store.IsOrderFinal(order.OrderStatus) {
						return nil
					}
				case store.OrderStatusFailed:
					if store.IsOrderFinal(order.OrderStatus) {
						return nil
					}
				}
				if !store.CanTransitionOrder(order.OrderStatus, payload.TargetStatus) {
					return nil
				}
				if err := svcCtx.Store.Update(orderCtx, payload.RequestID, order.AmountFen,
					payload.PaymentStatus, payload.TargetStatus, order.PaymentID); err != nil {
					if errors.Is(err, store.ErrInvalidTransition) || errors.Is(err, store.ErrConflict) {
						return nil
					}
					return err
				}
				_ = svcCtx.Store.AddLog(orderCtx, payload.RequestID, order.OrderStatus,
					payload.TargetStatus, payload.Reason)
				return nil
			},
		},
	}
}

func paidRefundSteps(svcCtx *svc.ServiceContext) []saga.Step {
	return []saga.Step{
		{
			Name: "release_gacha",
			Execute: func(ctx context.Context, inst *saga.Instance) error {
				payload, err := decodePaidRefundPayload(inst)
				if err != nil {
					return saga.Permanent(err)
				}
				orderCtx := tenantctx.WithTenant(ctx, inst.TenantID)
				if _, err := svcCtx.Gacha.Release(orderCtx, &gacha.ReleaseRequest{
					RequestId: payload.RequestID, Reason: payload.Reason,
				}); err != nil && !ignorableSagaError(err) {
					return err
				}
				return nil
			},
		},
		{
			Name: "refund_payment",
			Execute: func(ctx context.Context, inst *saga.Instance) error {
				payload, err := decodePaidRefundPayload(inst)
				if err != nil {
					return saga.Permanent(err)
				}
				if payload.RefundFen <= 0 {
					return nil
				}
				orderCtx := tenantctx.WithTenant(ctx, inst.TenantID)
				resp, err := svcCtx.Assets.Refund(orderCtx, &assets.RefundRequest{
					RequestId: payload.RequestID,
					PaymentId: payload.PaymentID,
					AmountFen: payload.RefundFen,
					Reason:    payload.Reason,
				})
				if err != nil {
					return err
				}
				if resp == nil || resp.Refund == nil {
					return errors.New("refund returned empty result")
				}
				return nil
			},
		},
		{
			Name: "release_quote",
			Execute: func(ctx context.Context, inst *saga.Instance) error {
				payload, err := decodePaidRefundPayload(inst)
				if err != nil {
					return saga.Permanent(err)
				}
				orderCtx := tenantctx.WithTenant(ctx, inst.TenantID)
				if err := releaseMarketingQuote(orderCtx, svcCtx, payload.RequestID, payload.QuoteToken); err != nil && !ignorableSagaError(err) {
					return err
				}
				return nil
			},
		},
		{
			Name: "finalize_order",
			Execute: func(ctx context.Context, inst *saga.Instance) error {
				payload, err := decodePaidRefundPayload(inst)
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
				if store.IsOrderFinal(order.OrderStatus) {
					return nil
				}
				targetStatus, paymentStatus := store.OrderStatusFailed, store.PaymentStatusClosed
				logReason := payload.Reason
				if payload.RefundFen > 0 {
					targetStatus, paymentStatus = store.OrderStatusRefunded, store.PaymentStatusRefunded
					logReason += ", payment refunded"
				}
				if !store.CanTransitionOrder(order.OrderStatus, targetStatus) {
					return nil
				}
				if err := svcCtx.Store.Update(orderCtx, payload.RequestID, order.AmountFen,
					paymentStatus, targetStatus, order.PaymentID); err != nil {
					if errors.Is(err, store.ErrInvalidTransition) || errors.Is(err, store.ErrConflict) {
						return nil
					}
					return err
				}
				_ = svcCtx.Store.AddLog(orderCtx, payload.RequestID, order.OrderStatus, targetStatus, logReason)
				return nil
			},
		},
	}
}

func orderSettleSteps(svcCtx *svc.ServiceContext) []saga.Step {
	return []saga.Step{
		{
			Name: "capture_cash_hold",
			Execute: func(ctx context.Context, inst *saga.Instance) error {
				payload, err := decodeSettlePayload(inst)
				if err != nil {
					return saga.Permanent(err)
				}
				if payload.CashFen <= 0 {
					return nil
				}
				orderCtx := tenantctx.WithTenant(ctx, inst.TenantID)
				if _, err := svcCtx.Assets.CaptureHold(orderCtx, &assets.CaptureHoldRequest{RequestId: payload.RequestID}); err != nil {
					return err
				}
				return nil
			},
		},
		{
			Name: "capture_loyalty_hold",
			Execute: func(ctx context.Context, inst *saga.Instance) error {
				payload, err := decodeSettlePayload(inst)
				if err != nil {
					return saga.Permanent(err)
				}
				if payload.LoyaltyPointsDebit <= 0 {
					return nil
				}
				orderCtx := tenantctx.WithTenant(ctx, inst.TenantID)
				if _, err := svcCtx.Assets.CaptureHold(orderCtx, &assets.CaptureHoldRequest{
					RequestId: LoyaltyHoldID(payload.RequestID),
				}); err != nil {
					return err
				}
				return nil
			},
		},
		{
			Name: "commit_quote",
			Execute: func(ctx context.Context, inst *saga.Instance) error {
				payload, err := decodeSettlePayload(inst)
				if err != nil {
					return saga.Permanent(err)
				}
				if payload.QuoteToken == "" {
					return nil
				}
				orderCtx := tenantctx.WithTenant(ctx, inst.TenantID)
				return commitMarketingQuote(orderCtx, svcCtx, payload.QuoteToken)
			},
		},
		{
			Name: "grant_order",
			Execute: func(ctx context.Context, inst *saga.Instance) error {
				payload, err := decodeSettlePayload(inst)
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
				if order.OrderStatus == store.OrderStatusGranted || store.IsOrderFinal(order.OrderStatus) {
					return nil
				}
				if !store.CanTransitionOrder(order.OrderStatus, store.OrderStatusGranted) {
					return nil
				}
				from := order.OrderStatus
				if err := svcCtx.Store.Grant(orderCtx, payload.RequestID, order.AmountFen, from); err != nil {
					if errors.Is(err, store.ErrInvalidTransition) || errors.Is(err, store.ErrConflict) {
						return nil
					}
					return err
				}
				_ = svcCtx.Store.AddLog(orderCtx, payload.RequestID, from, store.OrderStatusGranted, payload.Reason)
				return nil
			},
		},
	}
}

func decodeSettlePayload(inst *saga.Instance) (*orderSettlePayload, error) {
	var payload orderSettlePayload
	if err := json.Unmarshal(inst.Payload, &payload); err != nil {
		return nil, err
	}
	if payload.RequestID == "" {
		return nil, errors.New("requestId is required")
	}
	if payload.Reason == "" {
		payload.Reason = "wallet order settled"
	}
	return &payload, nil
}

// RunWalletSettlementSaga 用于钱包购物开奖后的扣款、核销报价和订单履约。
// 任一步失败会保留实例，由 recovery worker 继续推进。
func RunWalletSettlementSaga(ctx context.Context, svcCtx *svc.ServiceContext, order *store.Order) (*saga.Instance, error) {
	return runSettlementSaga(ctx, svcCtx, order, true, "wallet order settled")
}

// RunPaidOrderSettlementSaga 用于外部支付已确认、开奖完成后核销报价并履约。
// 外部支付没有资产冻结单，因此跳过 CaptureHold 步骤。
func RunPaidOrderSettlementSaga(ctx context.Context, svcCtx *svc.ServiceContext, order *store.Order, reason string) (*saga.Instance, error) {
	if reason == "" {
		reason = "external order settled"
	}
	return runSettlementSaga(ctx, svcCtx, order, false, reason)
}

func runSettlementSaga(ctx context.Context, svcCtx *svc.ServiceContext, order *store.Order,
	captureHolds bool, reason string) (*saga.Instance, error) {
	if svcCtx == nil || order == nil || order.RequestID == "" {
		return nil, errors.New("invalid order settlement saga request")
	}
	runner := NewTradeSagaRunner(svcCtx)
	if runner == nil {
		return nil, errors.New("trade saga runner is not configured")
	}
	tenant := order.TenantID
	if tenant <= 0 {
		if id, err := tenantID(ctx); err == nil {
			tenant = id
		}
	}
	if tenant <= 0 {
		return nil, errors.New("tenant is required for settlement saga")
	}
	cashFen := order.CashFen
	if order.QuoteToken == "" {
		cashFen = order.AmountFen
	}
	if !captureHolds {
		cashFen = 0
	}
	loyaltyDebit := order.LoyaltyPointsDebit
	if !captureHolds {
		loyaltyDebit = 0
	}
	payload, err := json.Marshal(orderSettlePayload{
		RequestID: order.RequestID, AmountFen: order.AmountFen, PaymentID: order.PaymentID,
		QuoteToken: order.QuoteToken, Reason: reason,
		CashFen: cashFen, LoyaltyPointsDebit: loyaltyDebit,
	})
	if err != nil {
		return nil, err
	}
	inst, err := runner.Start(ctx, tenant, SagaTypeOrderSettle, order.RequestID, payload)
	if err != nil {
		return nil, err
	}
	return advanceSaga(ctx, runner, inst.ID, orderSettleStepCount)
}

func decodeClosingPayload(inst *saga.Instance, defaultTarget, defaultPayment int32) (*orderClosingPayload, error) {
	var payload orderClosingPayload
	if err := json.Unmarshal(inst.Payload, &payload); err != nil {
		return nil, err
	}
	if payload.RequestID == "" {
		return nil, errors.New("requestId is required")
	}
	if payload.Reason == "" {
		payload.Reason = "order closed"
	}
	if payload.TargetStatus == 0 {
		payload.TargetStatus = defaultTarget
	}
	if payload.PaymentStatus == 0 {
		payload.PaymentStatus = defaultPayment
	}
	return &payload, nil
}

func decodePaidRefundPayload(inst *saga.Instance) (*paidRefundPayload, error) {
	var payload paidRefundPayload
	if err := json.Unmarshal(inst.Payload, &payload); err != nil {
		return nil, err
	}
	if payload.RequestID == "" {
		return nil, errors.New("requestId is required")
	}
	if payload.Reason == "" {
		payload.Reason = "paid order compensation"
	}
	return &payload, nil
}

func ignorableSagaError(err error) bool {
	code := status.Code(err)
	return code == codes.NotFound || code == codes.FailedPrecondition
}

func advanceSaga(ctx context.Context, runner *saga.Runner, id int64, maxSteps int) (*saga.Instance, error) {
	var last *saga.Instance
	for i := 0; i <= maxSteps; i++ {
		if err := runner.Advance(ctx, id); err != nil {
			return nil, err
		}
		inst, err := runner.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		last = inst
		if inst.IsTerminal() || inst.LastError != "" || int(inst.StepIndex) >= maxSteps {
			break
		}
	}
	return last, nil
}

func runClosingSagaWithRunner(ctx context.Context, svcCtx *svc.ServiceContext, runner *saga.Runner,
	sagaType string, order *store.Order, reason string, targetStatus, paymentStatus int32) (*saga.Instance, error) {
	if svcCtx == nil || order == nil || order.RequestID == "" {
		return nil, errors.New("invalid order closing saga request")
	}
	if runner == nil {
		runner = NewTradeSagaRunner(svcCtx)
	}
	if runner == nil {
		return nil, errors.New("trade saga runner is not configured")
	}
	tenant := order.TenantID
	if tenant <= 0 {
		if id, err := tenantID(ctx); err == nil {
			tenant = id
		}
	}
	if tenant <= 0 {
		return nil, errors.New("tenant is required for order saga")
	}
	payload, err := json.Marshal(orderClosingPayload{
		RequestID: order.RequestID, AmountFen: order.AmountFen, PaymentID: order.PaymentID,
		QuoteToken: order.QuoteToken, FromStatus: order.OrderStatus, Reason: reason,
		TargetStatus: targetStatus, PaymentStatus: paymentStatus,
	})
	if err != nil {
		return nil, err
	}
	inst, err := runner.Start(ctx, tenant, sagaType, order.RequestID, payload)
	if err != nil {
		return nil, err
	}
	return advanceSaga(ctx, runner, inst.ID, orderClosingStepCount)
}

// ExpireExternalOrderSaga 把外部支付失败/关闭订单的释放与关单交给 SAGA。
func ExpireExternalOrderSaga(ctx context.Context, svcCtx *svc.ServiceContext, runner *saga.Runner,
	order *store.Order, reason string) (*saga.Instance, error) {
	if order == nil || !store.IsOrderBeforeDrawn(order.OrderStatus) {
		return nil, nil
	}
	if reason == "" {
		reason = "external payment expired"
	}
	return runClosingSagaWithRunner(ctx, svcCtx, runner, SagaTypeExternalExpire, order, reason,
		store.OrderStatusExpired, store.PaymentStatusClosed)
}

func expireWalletOrderSaga(ctx context.Context, svcCtx *svc.ServiceContext, order *store.Order, reason string) (*saga.Instance, error) {
	if order == nil || !store.IsOrderBeforeDrawn(order.OrderStatus) {
		return nil, nil
	}
	if reason == "" {
		reason = "wallet order expired"
	}
	return runClosingSagaWithRunner(ctx, svcCtx, nil, SagaTypeWalletExpire, order, reason,
		store.OrderStatusExpired, store.PaymentStatusClosed)
}

func abortWalletOrderSaga(ctx context.Context, svcCtx *svc.ServiceContext, order *store.Order, reason string) (*saga.Instance, error) {
	if order == nil {
		return nil, errors.New("order is required")
	}
	if reason == "" {
		reason = "wallet purchase aborted"
	}
	return runClosingSagaWithRunner(ctx, svcCtx, nil, SagaTypeOrderAbort, order, reason,
		store.OrderStatusFailed, store.PaymentStatusUnpaid)
}

// abortWalletOrderBestEffort 用于已经准备返回原始业务错误的失败分支：
// 仍把释放/中止动作持久化为 SAGA，失败时由 worker 继续重试。
func abortWalletOrderBestEffort(ctx context.Context, svcCtx *svc.ServiceContext, order *store.Order, reason string) {
	if order == nil {
		return
	}
	if _, err := abortWalletOrderSaga(ctx, svcCtx, order, reason); err != nil {
		// 只记录错误，调用方仍返回原始业务错误。
		logx.WithContext(ctx).Errorf("abort order saga request_id=%s: %v", order.RequestID, err)
	}
}

// CompensatePaidFailure 对已支付但预占/开奖确定失败的订单执行可恢复退款补偿。
func CompensatePaidFailure(ctx context.Context, svcCtx *svc.ServiceContext, order *store.Order, reason string) (*saga.Instance, error) {
	if svcCtx == nil || order == nil || order.RequestID == "" {
		return nil, errors.New("invalid paid failure compensation request")
	}
	if reason == "" {
		reason = "paid order failed"
	}
	runner := NewTradeSagaRunner(svcCtx)
	if runner == nil {
		return nil, errors.New("trade saga runner is not configured")
	}
	tenant := order.TenantID
	if tenant <= 0 {
		if id, err := tenantID(ctx); err == nil {
			tenant = id
		}
	}
	if tenant <= 0 {
		return nil, errors.New("tenant is required for paid refund saga")
	}
	payload, err := json.Marshal(paidRefundPayload{
		RequestID: order.RequestID, AmountFen: order.AmountFen, PaymentID: order.PaymentID,
		QuoteToken: order.QuoteToken, FromStatus: order.OrderStatus, Reason: reason,
		RefundFen: cashPaid(order),
	})
	if err != nil {
		return nil, err
	}
	inst, err := runner.Start(ctx, tenant, SagaTypePaidRefund, order.RequestID, payload)
	if err != nil {
		return nil, err
	}
	return advanceSaga(ctx, runner, inst.ID, paidRefundStepCount)
}
