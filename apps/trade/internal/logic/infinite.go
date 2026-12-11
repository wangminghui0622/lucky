package logic

import (
	"context"
	"errors"
	"time"

	"lucky/apps/assets/assets"
	infinitepb "lucky/apps/gacha/infinite"
	"lucky/apps/trade/internal/store"
	"lucky/apps/trade/trade"
	"lucky/pkg/utils/tenantctx"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// 无限赏赏池 ID 区间：[2000001, 3000001)。
const (
	poolInfiniteMin int64 = 2000001
	poolInfiniteMax int64 = 3000001
)

func isInfinitePool(poolID int64) bool {
	return poolID >= poolInfiniteMin && poolID < poolInfiniteMax
}

// buyInfiniteFlow 只处理无限赏：钱包同步开奖或外部支付。
func (l *BuyLogic) buyInfiniteFlow(in *trade.BuyRequest, idempotencyKey, factsJSON, riskJSON string) (*trade.BuyResponse, error) {
	if in.PaymentMethod != trade.PaymentMethod_PAYMENT_METHOD_WALLET {
		if in.UseLoyaltyOffset {
			return nil, status.Error(codes.FailedPrecondition, "external payment does not accept loyalty offset")
		}
		return l.buyWithExternalPayment(in)
	}
	return l.buyInfiniteWallet(in, idempotencyKey, factsJSON, riskJSON)
}

// buyInfiniteWallet 是无限赏钱包同步链路：冻结余额后直接开奖。
func (l *BuyLogic) buyInfiniteWallet(in *trade.BuyRequest, idempotencyKey, factsJSON, riskJSON string) (*trade.BuyResponse, error) {
	if existing, err := l.svcCtx.Store.Get(l.ctx, in.RequestId); err == nil {
		if verr := validateBuyRequest(existing, in); verr != nil {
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
		return l.runInfinite(existing)
	} else if !errors.Is(err, store.ErrNotFound) {
		return nil, mapError(l.ctx, err)
	}

	expireAt := time.Now().Add(5 * time.Minute)
	order, err := l.svcCtx.Store.Create(l.ctx, in.RequestId, idempotencyKey, requestHash(in.UserId, in.PoolId, in.Count, int32(in.PaymentMethod), in.UserCouponId, in.UseLoyaltyOffset),
		in.UserId, in.PoolId, store.ModeInfinite, in.Count, 0, int32(in.PaymentMethod),
		in.UserCouponId, in.UseLoyaltyOffset, factsJSON, riskJSON, in.EngineSeed, expireAt)
	if err != nil {
		if existing, e := l.svcCtx.Store.Get(l.ctx, in.RequestId); e == nil {
			if verr := validateBuyRequest(existing, in); verr != nil {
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
			return l.runInfinite(existing)
		}
		return nil, mapError(l.ctx, err)
	}
	return l.runInfinite(order)
}

func (l *BuyLogic) runInfinite(order *store.Order) (*trade.BuyResponse, error) {
	facts := factsFromJSON(order.EligibilityFactsJSON)
	tenant, err := tenantID(l.ctx)
	if err != nil {
		return nil, err
	}
	ctx := tenantctx.Outgoing(context.WithoutCancel(l.ctx), tenant)
	from := order.OrderStatus
	client := l.svcCtx.Gacha.Infinite()

	// 无限赏钱包购买是可重入状态机：
	//   CREATED -> 首次购买，需要报价、冻结钱包和开奖；
	//   DRAWN   -> 已开奖，但 Capture / 提交报价 / Grant 可能未完成，需要继续收尾。
	// GRANTED / FAILED / REFUNDED 等终态直接读回已有订单，避免重复扣款或重复发奖。
	switch order.OrderStatus {
	case store.OrderStatusCreated, store.OrderStatusDrawn: // 可继续推进
	default:
		return l.responseInfinite(order)
	}

	poolResp, err := client.GetPool(ctx, &infinitepb.GetPoolRequest{PoolId: order.PoolID})
	if err != nil {
		return nil, err
	}
	if poolResp.Pool == nil {
		return nil, status.Error(codes.NotFound, "pool not found")
	}
	if order.OrderStatus == store.OrderStatusCreated && poolResp.Pool.Status != infinitepb.PoolStatus_POOL_STATUS_LIVE {
		_ = l.fail(ctx, order, "pool is not live")
		return nil, status.Error(codes.FailedPrecondition, "pool is not live")
	}
	gross := poolResp.Pool.PriceFen * int64(order.Count)

	if order.OrderStatus == store.OrderStatusCreated {
		order.GrossFen = gross
		if err := l.checkInfiniteEligibility(ctx, order, poolResp.Pool, facts); err != nil {
			return nil, err
		}
		if err := l.checkInfiniteRisk(ctx, order, gross); err != nil {
			return nil, err
		}
		if gross > 0 {
			if _, err := ensureMarketingQuote(ctx, l.svcCtx, order, gross); err != nil {
				if isDefinite(err) {
					_ = l.fail(ctx, order, "promotion quote failed")
				}
				return nil, err
			}
		} else {
			order.AmountFen = 0
		}
		if err := l.holdInfiniteWallet(ctx, order); err != nil {
			return nil, err
		}
		order.PaymentStatus = store.PaymentStatusPaying
	}

	drawn, err := client.Draw(ctx, &infinitepb.DrawRequest{
		RequestId: order.RequestID, PoolId: order.PoolID, UserId: order.UserID, Count: order.Count,
		PaymentMethod: infinitepb.PaymentMethod(order.PaymentMethod), PaymentId: order.RequestID,
		EngineSeed: order.EngineSeed,
	})
	if err != nil {
		if isDefinite(err) {
			if releaseErr := l.abortInfinite(ctx, order, "infinite draw failed"); releaseErr != nil {
				return nil, releaseErr
			}
		}
		return nil, err
	}
	order.OrderStatus = store.OrderStatusDrawn

	cashFen := order.CashFen
	if order.QuoteToken == "" {
		cashFen = order.AmountFen
	}
	if cashFen > 0 {
		if _, err := l.svcCtx.Assets.CaptureHold(ctx, &assets.CaptureHoldRequest{RequestId: order.RequestID}); err != nil {
			l.Logger.Errorf("infinite capture failed request_id=%s: %v", order.RequestID, err)
			return l.responseInfiniteWith(order, drawn.Order)
		}
	}
	if order.LoyaltyPointsDebit > 0 {
		if _, err := l.svcCtx.Assets.CaptureHold(ctx, &assets.CaptureHoldRequest{RequestId: LoyaltyHoldID(order.RequestID)}); err != nil {
			l.Logger.Errorf("infinite loyalty capture failed request_id=%s: %v", order.RequestID, err)
			return l.responseInfiniteWith(order, drawn.Order)
		}
	}
	if err := commitMarketingQuote(ctx, l.svcCtx, order.QuoteToken); err != nil {
		l.Logger.Errorf("infinite commit quote failed request_id=%s: %v", order.RequestID, err)
		return l.responseInfiniteWith(order, drawn.Order)
	}
	if err := l.svcCtx.Store.Grant(ctx, order.RequestID, order.AmountFen, from); err != nil {
		return nil, mapError(l.ctx, err)
	}
	order.OrderStatus, order.PaymentStatus = store.OrderStatusGranted, store.PaymentStatusPaid
	return l.responseInfiniteWith(order, drawn.Order)
}

func (l *BuyLogic) checkInfiniteEligibility(ctx context.Context, order *store.Order, pool *infinitepb.Pool, facts map[string]storedFact) error {
	if err := evaluateDrawEligibility(ctx, l.svcCtx, order, pool.EligibilityConfigured, infiniteBindings(pool), facts); err != nil {
		if isPolicyRejected(err) {
			_ = l.fail(ctx, order, "eligibility check failed")
		}
		return err
	}
	return nil
}

func (l *BuyLogic) checkInfiniteRisk(ctx context.Context, order *store.Order, amount int64) error {
	if err := evaluateDrawRisk(ctx, l.svcCtx, order, amount); err != nil {
		if isPolicyRejected(err) {
			_ = l.fail(ctx, order, "risk check failed")
		}
		return err
	}
	return nil
}

func (l *BuyLogic) holdInfiniteWallet(ctx context.Context, order *store.Order) error {
	cashFen := order.CashFen
	if order.QuoteToken == "" {
		cashFen = order.AmountFen
	}
	if cashFen > 0 {
		if _, err := l.svcCtx.Assets.Hold(ctx, &assets.HoldRequest{
			RequestId: order.RequestID, UserId: order.UserID, WalletKind: assets.WalletKind_WALLET_KIND_CASH,
			AmountFen: cashFen, BizType: "infinite", BizId: order.RequestID,
		}); err != nil {
			if isDefinite(err) {
				if abortErr := l.abortInfinite(ctx, order, "wallet hold failed"); abortErr != nil {
					return abortErr
				}
			}
			return err
		}
	}
	if order.LoyaltyPointsDebit > 0 {
		if _, err := l.svcCtx.Assets.Hold(ctx, &assets.HoldRequest{
			RequestId: LoyaltyHoldID(order.RequestID), UserId: order.UserID,
			WalletKind: assets.WalletKind_WALLET_KIND_FORTUNE, AmountFen: order.LoyaltyPointsDebit,
			BizType: "infinite_loyalty", BizId: order.RequestID,
		}); err != nil {
			if isDefinite(err) {
				if abortErr := l.abortInfinite(ctx, order, "loyalty hold failed"); abortErr != nil {
					return abortErr
				}
			}
			return err
		}
	}
	return nil
}

func (l *BuyLogic) abortInfinite(ctx context.Context, order *store.Order, reason string) error {
	if _, err := l.svcCtx.Assets.ReleaseHold(ctx, &assets.ReleaseHoldRequest{
		RequestId: order.RequestID, Reason: reason,
	}); err != nil && status.Code(err) != codes.NotFound && status.Code(err) != codes.FailedPrecondition {
		return err
	}
	if _, err := l.svcCtx.Assets.ReleaseHold(ctx, &assets.ReleaseHoldRequest{
		RequestId: LoyaltyHoldID(order.RequestID), Reason: reason,
	}); err != nil && status.Code(err) != codes.NotFound && status.Code(err) != codes.FailedPrecondition {
		return err
	}
	if err := releaseMarketingQuote(ctx, l.svcCtx, order.RequestID, order.QuoteToken); err != nil {
		return err
	}
	order.QuoteToken = ""
	return l.fail(ctx, order, reason)
}

func (l *BuyLogic) responseInfinite(order *store.Order) (*trade.BuyResponse, error) {
	tenant, err := tenantID(l.ctx)
	if err != nil {
		return nil, err
	}
	ctx := tenantctx.Outgoing(context.WithoutCancel(l.ctx), tenant)
	resp, err := l.svcCtx.Gacha.Infinite().GetOrder(ctx, &infinitepb.GetOrderRequest{
		RequestId: order.RequestID, UserId: order.UserID,
	})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return l.responseInfiniteWith(order, nil)
		}
		return nil, err
	}
	return l.responseInfiniteWith(order, resp.Order)
}

func (l *BuyLogic) responseInfiniteWith(order *store.Order, infiniteOrder *infinitepb.Order) (*trade.BuyResponse, error) {
	out := toTradeOrder(order)
	if infiniteOrder != nil {
		out.AmountFen = infiniteOrder.AmountFen
		for _, a := range infiniteOrder.Awards {
			out.Prizes = append(out.Prizes, &trade.PrizeResult{
				PrizeIndex: a.PrizeIndex, Unit: a.Unit, Name: a.Name, Grade: a.Grade,
				PrizeKind: int32(a.PrizeKind), CashFen: a.CashFen, PointsAmount: a.PointsAmount,
				CouponTemplateNo: a.CouponTemplateNo, SkuId: a.SkuId,
			})
		}
	}
	return &trade.BuyResponse{Order: out}, nil
}
