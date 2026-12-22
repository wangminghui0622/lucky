package logic

import (
	"context"
	"errors"
	"strings"
	"time"

	"lucky/apps/assets/assets"
	"lucky/apps/gacha/gacha"
	infinitepb "lucky/apps/gacha/infinite"
	"lucky/apps/trade/internal/store"
	"lucky/apps/trade/internal/svc"
	"lucky/apps/trade/trade"
	"lucky/pkg/utils/tenantctx"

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

func (l *CreatePaymentLogic) CreatePayment(in *trade.CreatePaymentRequest) (*trade.CreatePaymentResponse, error) {
	if _, err := tenantID(l.ctx); err != nil {
		return nil, err
	}
	if in.Method != trade.PaymentMethod_PAYMENT_METHOD_WALLET && in.UseLoyaltyOffset {
		return nil, status.Error(codes.FailedPrecondition, "external payment does not accept loyalty offset")
	}
	_, factsJSON := normalizeEligibilityFacts(in.EligibilityFacts)
	_, riskJSON := normalizeRiskInput(in.DeviceId, in.RiskNumericFeatures, in.RiskContext)
	idempotencyKey := strings.TrimSpace(in.IdempotencyKey)
	if idempotencyKey == "" {
		idempotencyKey = in.RequestId
	}
	// 请求参数由 gateway 的 .api 统一校验；trade 只处理业务不变量和幂等。
	// 统一幂等校验：吉祥赏/无限赏、所有外部支付方式共用，必须在分支前完成。
	if existing, err := l.svcCtx.Store.Get(l.ctx, in.RequestId); err == nil {
		if verr := validatePaymentOrder(existing, in); verr != nil {
			return nil, verr
		}
		if existing.IdempotencyKey != "" && existing.IdempotencyKey != idempotencyKey {
			return nil, status.Error(codes.FailedPrecondition, "request_id already used with a different idempotency_key")
		}
		if factsJSON != "{}" && existing.EligibilityFactsJSON != factsJSON {
			return nil, status.Error(codes.FailedPrecondition, "request_id already used with different eligibility facts")
		}
		if riskJSON != "{}" && existing.RiskInputJSON != riskJSON {
			return nil, status.Error(codes.FailedPrecondition, "request_id already used with different risk input")
		}
		return l.resume(existing)
	} else if !errors.Is(err, store.ErrNotFound) {
		return nil, mapError(l.ctx, err)
	}
	return l.createPayment(in, idempotencyKey, factsJSON, riskJSON)
}

// createPayment 创建新的外部支付单；调用方必须已完成 request_id 参数校验。
func (l *CreatePaymentLogic) createPayment(in *trade.CreatePaymentRequest, idempotencyKey, factsJSON, riskJSON string) (*trade.CreatePaymentResponse, error) {
	tenant, err := tenantID(l.ctx)
	if err != nil {
		return nil, err
	}
	ctx := tenantctx.Outgoing(l.ctx, tenant)
	if isInfinitePool(in.PoolId) {
		return l.createInfinitePayment(ctx, in, idempotencyKey, factsJSON, riskJSON)
	}
	return l.createGashaponPayment(ctx, in, idempotencyKey, factsJSON, riskJSON)
}

func (l *CreatePaymentLogic) createGashaponPayment(ctx context.Context, in *trade.CreatePaymentRequest, idempotencyKey, factsJSON, riskJSON string) (*trade.CreatePaymentResponse, error) {
	expireAt := time.Now().Add(15 * time.Minute)
	order, err := l.svcCtx.Store.Create(l.ctx, in.RequestId, idempotencyKey,
		requestHash(in.UserId, in.PoolId, in.Count, int32(in.Method), in.UserCouponId, in.UseLoyaltyOffset),
		in.UserId, in.PoolId, store.ModeGashapon, in.Count, 0, int32(in.Method),
		in.UserCouponId, in.UseLoyaltyOffset, factsJSON, riskJSON, in.EngineSeed, expireAt)
	if err != nil {
		if existing, e := l.svcCtx.Store.Get(l.ctx, in.RequestId); e == nil {
			if verr := validateOrderParams(existing, in.UserId, in.PoolId, in.Count, in.Method, in.UserCouponId, in.UseLoyaltyOffset); verr != nil {
				return nil, verr
			}
			if existing.IdempotencyKey != "" && existing.IdempotencyKey != idempotencyKey {
				return nil, status.Error(codes.FailedPrecondition, "request_id already used with a different idempotency_key")
			}
			if factsJSON != "{}" && existing.EligibilityFactsJSON != factsJSON {
				return nil, status.Error(codes.FailedPrecondition, "request_id already used with different eligibility facts")
			}
			if riskJSON != "{}" && existing.RiskInputJSON != riskJSON {
				return nil, status.Error(codes.FailedPrecondition, "request_id already used with different risk input")
			}
			return l.resume(existing)
		}
		return nil, mapError(l.ctx, err)
	}
	updated, err := l.prepareGashaponPayment(ctx, order)
	if err != nil {
		return nil, err
	}
	return l.buildResponse(updated)
}

// prepareGashaponPayment 可重入地推进“定价 -> 资格 -> 风控 -> 营销报价 -> 支付单”。
// 已存在订单（例如进程在创建支付单前崩溃）会从当前状态继续，而不是重新建单。
// 库存预占在支付确认后、Draw 之前执行，和 server_v2 一致，未支付不占库存。
func (l *CreatePaymentLogic) prepareGashaponPayment(ctx context.Context, order *store.Order) (*store.Order, error) {
	if !store.IsOrderBeforePaying(order.OrderStatus) {
		return order, nil
	}
	facts := factsFromJSON(order.EligibilityFactsJSON)
	pool, err := loadGashaponPool(ctx, l.svcCtx, order)
	if err != nil {
		if isDefinite(err) {
			_ = l.fail(ctx, order, "quote pool failed")
		}
		return nil, err
	}
	amount := pool.PriceFen * int64(order.Count)
	order.GrossFen = amount
	if order.OrderStatus == store.OrderStatusCreated {
		if err := NewBuyLogic(l.ctx, l.svcCtx).checkEligibility(ctx, order, pool, facts); err != nil {
			return nil, err
		}
	}
	if err := evaluateDrawRisk(ctx, l.svcCtx, order, amount); err != nil {
		if isPolicyRejected(err) {
			_ = l.fail(ctx, order, "risk check failed")
		}
		return nil, err
	}
	if amount > 0 {
		if _, err := ensureMarketingQuote(ctx, l.svcCtx, order, amount); err != nil {
			if isDefinite(err) {
				_ = l.fail(ctx, order, "promotion quote failed")
			}
			return nil, err
		}
	} else {
		order.AmountFen = 0
	}
	if order.CashFen == 0 {
		return l.completeZeroCashPayment(ctx, order, "external payment skipped: payable is zero")
	}

	payment, err := l.svcCtx.Assets.CreatePayment(ctx, &assets.CreatePaymentRequest{
		RequestId: order.RequestID,
		UserId:    order.UserID,
		AmountFen: order.CashFen,
		Method:    assets.PaymentMethod(order.PaymentMethod),
		Subject:   "gacha purchase",
		ExpireAt:  order.ExpireAt.Unix(),
		Metadata:  paymentMetadata(order, "gacha"),
	})
	if err != nil {
		if isDefinite(err) {
			abortWalletOrderBestEffort(ctx, l.svcCtx, order, "create payment failed")
		}
		return nil, err
	}
	if payment.Payment == nil {
		abortWalletOrderBestEffort(ctx, l.svcCtx, order, "create payment returned empty payment")
		return nil, status.Error(codes.Internal, "create payment returned empty payment")
	}
	affected, err := l.svcCtx.Store.MarkPaying(l.ctx, order.RequestID, order.AmountFen, order.RequestID)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	if affected {
		_ = l.svcCtx.Store.AddLog(l.ctx, order.RequestID, store.OrderStatusCreated, store.OrderStatusPaying, "external payment created")
	}
	updated, err := l.svcCtx.Store.Get(l.ctx, order.RequestID)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return updated, nil
}

// completeZeroCashPayment 在优惠后现金应付为 0 时不创建外部支付单，直接完成开奖。
func (l *CreatePaymentLogic) completeZeroCashPayment(ctx context.Context, order *store.Order, reason string) (*store.Order, error) {
	affected, err := l.svcCtx.Store.MarkPaying(l.ctx, order.RequestID, order.AmountFen, "")
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	if affected {
		_ = l.svcCtx.Store.AddLog(l.ctx, order.RequestID, store.OrderStatusCreated, store.OrderStatusPaying, reason)
	}
	updated, err := l.svcCtx.Store.Get(l.ctx, order.RequestID)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	completed, err := newPaymentFlow(l.ctx, l.svcCtx).grantPaid(ctx, updated)
	if err != nil {
		return nil, err
	}
	return completed, nil
}

func (l *CreatePaymentLogic) createInfinitePayment(ctx context.Context, in *trade.CreatePaymentRequest, idempotencyKey, factsJSON, riskJSON string) (*trade.CreatePaymentResponse, error) {
	expireAt := time.Now().Add(15 * time.Minute)
	order, err := l.svcCtx.Store.Create(l.ctx, in.RequestId, idempotencyKey,
		requestHash(in.UserId, in.PoolId, in.Count, int32(in.Method), in.UserCouponId, in.UseLoyaltyOffset),
		in.UserId, in.PoolId, store.ModeInfinite, in.Count, 0, int32(in.Method),
		in.UserCouponId, in.UseLoyaltyOffset, factsJSON, riskJSON, in.EngineSeed, expireAt)
	if err != nil {
		if existing, e := l.svcCtx.Store.Get(l.ctx, in.RequestId); e == nil {
			if verr := validateOrderParams(existing, in.UserId, in.PoolId, in.Count, in.Method, in.UserCouponId, in.UseLoyaltyOffset); verr != nil {
				return nil, verr
			}
			if existing.IdempotencyKey != "" && existing.IdempotencyKey != idempotencyKey {
				return nil, status.Error(codes.FailedPrecondition, "request_id already used with a different idempotency_key")
			}
			if factsJSON != "{}" && existing.EligibilityFactsJSON != factsJSON {
				return nil, status.Error(codes.FailedPrecondition, "request_id already used with different eligibility facts")
			}
			if riskJSON != "{}" && existing.RiskInputJSON != riskJSON {
				return nil, status.Error(codes.FailedPrecondition, "request_id already used with different risk input")
			}
			return l.resume(existing)
		}
		return nil, mapError(l.ctx, err)
	}
	updated, err := l.prepareInfinitePayment(ctx, order)
	if err != nil {
		return nil, err
	}
	return l.infiniteResponse(ctx, updated)
}

// prepareInfinitePayment 可重入地推进“定价 -> 资格 -> 风控 -> 营销报价 -> 支付单”。
func (l *CreatePaymentLogic) prepareInfinitePayment(ctx context.Context, order *store.Order) (*store.Order, error) {
	if !store.IsOrderBeforePaying(order.OrderStatus) {
		return order, nil
	}
	facts := factsFromJSON(order.EligibilityFactsJSON)
	poolResp, err := l.svcCtx.Gacha.Infinite().GetPool(ctx, &infinitepb.GetPoolRequest{PoolId: order.PoolID})
	if err != nil {
		if isDefinite(err) {
			_ = l.fail(ctx, order, "get infinite pool failed")
		}
		return nil, err
	}
	if poolResp.Pool == nil {
		_ = l.fail(ctx, order, "infinite pool not found")
		return nil, status.Error(codes.NotFound, "pool not found")
	}
	if poolResp.Pool.Status != infinitepb.PoolStatus_POOL_STATUS_LIVE {
		_ = l.fail(ctx, order, "pool is not live")
		return nil, status.Error(codes.FailedPrecondition, "pool is not live")
	}
	amount := poolResp.Pool.PriceFen * int64(order.Count)
	order.GrossFen = amount
	if order.OrderStatus == store.OrderStatusCreated {
		if err := NewBuyLogic(l.ctx, l.svcCtx).checkInfiniteEligibility(ctx, order, poolResp.Pool, facts); err != nil {
			return nil, err
		}
	}
	if err := evaluateDrawRisk(ctx, l.svcCtx, order, amount); err != nil {
		if isPolicyRejected(err) {
			_ = l.fail(ctx, order, "risk check failed")
		}
		return nil, err
	}
	if amount > 0 {
		if _, err := ensureMarketingQuote(ctx, l.svcCtx, order, amount); err != nil {
			if isDefinite(err) {
				_ = l.fail(ctx, order, "promotion quote failed")
			}
			return nil, err
		}
	} else {
		order.AmountFen = 0
	}
	if order.CashFen == 0 {
		return l.completeZeroCashPayment(ctx, order, "infinite external payment skipped: payable is zero")
	}

	payment, err := l.svcCtx.Assets.CreatePayment(ctx, &assets.CreatePaymentRequest{
		RequestId: order.RequestID,
		UserId:    order.UserID,
		AmountFen: order.CashFen,
		Method:    assets.PaymentMethod(order.PaymentMethod),
		Subject:   "infinite gacha purchase",
		ExpireAt:  order.ExpireAt.Unix(),
		Metadata:  paymentMetadata(order, "infinite"),
	})
	if err != nil {
		if isDefinite(err) {
			abortWalletOrderBestEffort(ctx, l.svcCtx, order, "create payment failed")
		}
		return nil, err
	}
	if payment.Payment == nil {
		abortWalletOrderBestEffort(ctx, l.svcCtx, order, "create payment returned empty payment")
		return nil, status.Error(codes.Internal, "create payment returned empty payment")
	}
	affected, err := l.svcCtx.Store.MarkPaying(l.ctx, order.RequestID, order.AmountFen, order.RequestID)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	if affected {
		_ = l.svcCtx.Store.AddLog(l.ctx, order.RequestID, store.OrderStatusReserved, store.OrderStatusPaying, "infinite external payment created")
	}
	updated, err := l.svcCtx.Store.Get(l.ctx, order.RequestID)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return updated, nil
}

func (l *CreatePaymentLogic) infiniteResponse(ctx context.Context, order *store.Order) (*trade.CreatePaymentResponse, error) {
	var payment *assets.PaymentOrder
	if p, err := l.svcCtx.Assets.GetPayment(ctx, &assets.GetPaymentRequest{RequestId: order.RequestID}); err == nil {
		payment = p.Payment
	}
	resp := &trade.CreatePaymentResponse{Payment: toPaymentInfo(payment)}
	if order.OrderStatus == store.OrderStatusDrawn || order.OrderStatus == store.OrderStatusGranted {
		buyResp, err := NewBuyLogic(l.ctx, l.svcCtx).responseInfinite(order)
		if err != nil {
			return nil, err
		}
		resp.Order = buyResp.Order
	} else {
		resp.Order = toTradeOrder(order)
	}
	return resp, nil
}

func validatePaymentOrder(order *store.Order, in *trade.CreatePaymentRequest) error {
	if err := validateOrderParams(order, in.UserId, in.PoolId, in.Count, in.Method, in.UserCouponId, in.UseLoyaltyOffset); err != nil {
		return err
	}
	return validateSeed(order, in.EngineSeed)
}

func (l *CreatePaymentLogic) resume(order *store.Order) (*trade.CreatePaymentResponse, error) {
	tenant, err := tenantID(l.ctx)
	if err != nil {
		return nil, err
	}
	ctx := tenantctx.Outgoing(l.ctx, tenant)
	prepared := order
	// 外部支付创建中断（只有订单、没有支付单）时，从当前状态继续补建。
	// 0 CREATED / 1 RESERVED 都还没走到支付单，重跑资格/预占/风控/建支付单是幂等的。
	if store.IsOrderBeforePaying(order.OrderStatus) {
		if order.Mode == store.ModeInfinite {
			prepared, err = l.prepareInfinitePayment(ctx, order)
		} else {
			prepared, err = l.prepareGashaponPayment(ctx, order)
		}
		if err != nil {
			return nil, err
		}
	}
	synced, err := newPaymentFlow(l.ctx, l.svcCtx).sync(prepared)
	if err != nil {
		return nil, err
	}
	if synced.Mode == store.ModeInfinite {
		return l.infiniteResponse(ctx, synced)
	}
	return l.buildResponse(synced)
}

func (l *CreatePaymentLogic) buildResponse(synced *store.Order) (*trade.CreatePaymentResponse, error) {
	tenant, err := tenantID(l.ctx)
	if err != nil {
		return nil, err
	}
	ctx := tenantctx.Outgoing(l.ctx, tenant)
	var payment *assets.PaymentOrder
	if p, err := l.svcCtx.Assets.GetPayment(ctx, &assets.GetPaymentRequest{RequestId: synced.RequestID}); err == nil {
		payment = p.Payment
	}
	g, _ := l.svcCtx.Gacha.GetOrder(ctx, &gacha.GetOrderRequest{RequestId: synced.RequestID, UserId: synced.UserID})
	var gOrder *gacha.Order
	if g != nil {
		gOrder = g.Order
	}
	return &trade.CreatePaymentResponse{
		Order:   toOrder(synced, gOrder),
		Payment: toPaymentInfo(payment),
	}, nil
}

func (l *CreatePaymentLogic) fail(ctx context.Context, order *store.Order, reason string) error {
	_ = l.svcCtx.Store.Update(l.ctx, order.RequestID, order.AmountFen, store.PaymentStatusUnpaid, store.OrderStatusFailed, "")
	return l.svcCtx.Store.AddLog(l.ctx, order.RequestID, order.OrderStatus, store.OrderStatusFailed, reason)
}
