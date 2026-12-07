package logic

import (
	"context"
	"errors"
	"time"

	"lucky/apps/assets/assets"
	"lucky/apps/base/base"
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

func (l *BuyLogic) buyInfinite(in *trade.BuyRequest) (*trade.BuyResponse, error) {
	if existing, err := l.svcCtx.Store.Get(l.ctx, in.RequestId); err == nil {
		if verr := validateBuyRequest(existing, in); verr != nil {
			return nil, verr
		}
		return l.runInfinite(existing)
	} else if !errors.Is(err, store.ErrNotFound) {
		return nil, mapError(l.ctx, err)
	}

	expireAt := time.Now().Add(5 * time.Minute)
	order, err := l.svcCtx.Store.Create(l.ctx, in.RequestId, requestHash(in.UserId, in.PoolId, in.Count, int32(in.PaymentMethod)),
		in.UserId, in.PoolId, store.ModeInfinite, in.Count, 0, int32(in.PaymentMethod), in.EngineSeed, expireAt)
	if err != nil {
		if existing, e := l.svcCtx.Store.Get(l.ctx, in.RequestId); e == nil {
			if verr := validateBuyRequest(existing, in); verr != nil {
				return nil, verr
			}
			return l.runInfinite(existing)
		}
		return nil, mapError(l.ctx, err)
	}
	return l.runInfinite(order)
}

func (l *BuyLogic) runInfinite(order *store.Order) (*trade.BuyResponse, error) {
	tenant, err := tenantID(l.ctx)
	if err != nil {
		return nil, err
	}
	ctx := tenantctx.Outgoing(context.WithoutCancel(l.ctx), tenant)
	from := order.OrderStatus
	client := l.svcCtx.Gacha.Infinite()

	switch order.OrderStatus {
	case store.OrderStatusCreated, store.OrderStatusDrawn:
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
	amount := poolResp.Pool.PriceFen * int64(order.Count)

	if order.OrderStatus == store.OrderStatusCreated {
		if _, err := l.svcCtx.Base.EvaluatePolicy(ctx, &base.EvaluatePolicyReq{
			RequestId: order.RequestID, UserId: order.UserID, BoxId: order.PoolID, Scene: "DRAW",
		}); err != nil {
			if isDefinite(err) {
				_ = l.fail(ctx, order, "eligibility check failed")
			}
			return nil, err
		}
		if _, err := l.svcCtx.Base.RiskEvaluate(ctx, &base.RiskEvaluateReq{
			RequestId: order.RequestID, UserId: order.UserID, BoxId: order.PoolID,
			Scene: "DRAW", AmountFen: amount,
		}); err != nil {
			if isDefinite(err) {
				_ = l.fail(ctx, order, "risk check failed")
			}
			return nil, err
		}
		if _, err := l.svcCtx.Assets.Hold(ctx, &assets.HoldRequest{
			RequestId: order.RequestID, UserId: order.UserID, WalletKind: assets.WalletKind_WALLET_KIND_CASH,
			AmountFen: amount, BizType: "infinite", BizId: order.RequestID,
		}); err != nil {
			if isDefinite(err) {
				_ = l.fail(ctx, order, "wallet hold failed")
			}
			return nil, err
		}
		order.AmountFen = amount
		order.PaymentStatus = store.PaymentStatusPaying
	}

	drawn, err := client.Draw(ctx, &infinitepb.DrawRequest{
		RequestId: order.RequestID, PoolId: order.PoolID, UserId: order.UserID, Count: order.Count,
		PaymentMethod: infinitepb.PaymentMethod_PAYMENT_METHOD_WALLET, PaymentId: order.RequestID,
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

	if _, err := l.svcCtx.Assets.CaptureHold(ctx, &assets.CaptureHoldRequest{RequestId: order.RequestID}); err != nil {
		l.Logger.Errorf("infinite capture failed request_id=%s: %v", order.RequestID, err)
		return l.responseInfiniteWith(order, drawn.Order)
	}
	if err := l.svcCtx.Store.Grant(ctx, order.RequestID, amount, from); err != nil {
		return nil, mapError(l.ctx, err)
	}
	order.OrderStatus, order.PaymentStatus, order.AmountFen = store.OrderStatusGranted, store.PaymentStatusPaid, amount
	return l.responseInfiniteWith(order, drawn.Order)
}

func (l *BuyLogic) abortInfinite(ctx context.Context, order *store.Order, reason string) error {
	if _, err := l.svcCtx.Assets.ReleaseHold(ctx, &assets.ReleaseHoldRequest{
		RequestId: order.RequestID, Reason: reason,
	}); err != nil && status.Code(err) != codes.NotFound && status.Code(err) != codes.FailedPrecondition {
		return err
	}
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
