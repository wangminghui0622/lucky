package logic

import (
	"context"
	"errors"
	"fmt"
	"time"

	"lucky/apps/assets/assets"
	"lucky/apps/base/base"
	"lucky/apps/gacha/gacha"
	"lucky/apps/trade/internal/store"
	"lucky/apps/trade/internal/svc"
	"lucky/apps/trade/trade"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type BuyLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewBuyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BuyLogic {
	return &BuyLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *BuyLogic) Buy(in *trade.BuyRequest) (*trade.BuyResponse, error) {
	if _, err := tenantID(l.ctx); err != nil {
		return nil, err
	}
	if in.RequestId == "" || in.UserId <= 0 || in.PoolId <= 0 || in.Count < 1 || in.Count > 100 {
		return nil, status.Error(codes.InvalidArgument, "invalid buy request")
	}
	if isInfinitePool(in.PoolId) {
		if in.PaymentMethod != trade.PaymentMethod_PAYMENT_METHOD_WALLET {
			resp, err := NewCreatePaymentLogic(l.ctx, l.svcCtx).CreatePayment(&trade.CreatePaymentRequest{
				RequestId: in.RequestId, UserId: in.UserId, PoolId: in.PoolId,
				Count: in.Count, Method: in.PaymentMethod,
			})
			if err != nil {
				return nil, err
			}
			return &trade.BuyResponse{Order: resp.Order, Payment: resp.Payment}, nil
		}
		return l.buyInfinite(in)
	}
	if in.PaymentMethod != trade.PaymentMethod_PAYMENT_METHOD_WALLET {
		resp, err := NewCreatePaymentLogic(l.ctx, l.svcCtx).CreatePayment(&trade.CreatePaymentRequest{
			RequestId: in.RequestId,
			UserId:    in.UserId,
			PoolId:    in.PoolId,
			Count:     in.Count,
			Method:    in.PaymentMethod,
		})
		if err != nil {
			return nil, err
		}
		return &trade.BuyResponse{Order: resp.Order, Payment: resp.Payment}, nil
	}

	if existing, err := l.svcCtx.Store.Get(l.ctx, in.RequestId); err == nil {
		if existing.UserID != in.UserId || existing.PoolID != in.PoolId || existing.Count != in.Count ||
			existing.PaymentMethod != int32(in.PaymentMethod) {
			return nil, status.Error(codes.FailedPrecondition, "request_id already used with different parameters")
		}
		return l.run(existing)
	} else if !errors.Is(err, store.ErrNotFound) {
		return nil, mapError(l.ctx, err)
	}

	expireAt := time.Now().Add(5 * time.Minute)
	order, err := l.svcCtx.Store.Create(l.ctx, in.RequestId, requestHash(in.UserId, in.PoolId, in.Count, int32(in.PaymentMethod)),
		in.UserId, in.PoolId, 1, in.Count, 0, int32(in.PaymentMethod), expireAt)
	if err != nil {
		if existing, e := l.svcCtx.Store.Get(l.ctx, in.RequestId); e == nil {
			return l.run(existing)
		}
		return nil, mapError(l.ctx, err)
	}
	return l.run(order)
}

// run 是可重入的钱包购买状态机。每一步都按 request_id 幂等，
// 超时或崩溃后可以用同一个 request_id 继续，不会重复扣款或重复发奖。
// 中间状态不单独落库，只在成功或最终失败时写一次订单状态，降低事务次数。
func (l *BuyLogic) run(order *store.Order) (*trade.BuyResponse, error) {
	tenant, err := tenantID(l.ctx)
	if err != nil {
		return nil, err
	}
	ctx := tenantctx.Outgoing(context.WithoutCancel(l.ctx), tenant)
	from := order.OrderStatus

	switch order.OrderStatus {
	case 0, 1, 2, 4:
	default:
		return l.response(order)
	}

	var gOrder *gacha.Order

	if order.OrderStatus == 0 {
		if _, err := l.svcCtx.Base.EvaluatePolicy(ctx, &base.EvaluatePolicyReq{
			RequestId: order.RequestID, UserId: order.UserID, BoxId: order.PoolID, Scene: "DRAW",
		}); err != nil {
			_ = l.fail(ctx, order, "eligibility check failed")
			return nil, err
		}
		if _, err := l.svcCtx.Base.RiskEvaluate(ctx, &base.RiskEvaluateReq{
			RequestId: order.RequestID, UserId: order.UserID, BoxId: order.PoolID, Scene: "DRAW",
		}); err != nil {
			_ = l.fail(ctx, order, "risk check failed")
			return nil, err
		}
		reserve, err := l.svcCtx.Gacha.Reserve(ctx, &gacha.ReserveRequest{
			RequestId: order.RequestID, PoolId: order.PoolID, UserId: order.UserID,
			Count: order.Count, PaymentMethod: gacha.PaymentMethod(order.PaymentMethod),
			ExpireAt: order.ExpireAt.Unix(),
		})
		if err != nil {
			if isDefinite(err) {
				_ = l.fail(ctx, order, "reserve failed")
			}
			return nil, err
		}
		if reserve.Order == nil {
			_ = l.fail(ctx, order, "reserve returned empty order")
			return nil, status.Error(codes.Internal, "reserve returned empty order")
		}
		order.AmountFen = reserve.Order.AmountFen
		order.OrderStatus, order.PaymentStatus = 1, 1
	}

	if order.OrderStatus == 1 {
		if _, err := l.svcCtx.Assets.Hold(ctx, &assets.HoldRequest{
			RequestId: order.RequestID, UserId: order.UserID, WalletKind: assets.WalletKind_WALLET_KIND_CASH,
			AmountFen: order.AmountFen, BizType: "trade", BizId: order.RequestID,
		}); err != nil {
			if isDefinite(err) {
				if abortErr := l.abort(ctx, order, "wallet hold failed"); abortErr != nil {
					return nil, abortErr
				}
			}
			return nil, err
		}
		order.OrderStatus = 2
	}

	if order.OrderStatus == 2 {
		drawn, err := l.svcCtx.Gacha.Draw(ctx, &gacha.DrawRequest{RequestId: order.RequestID, UserId: order.UserID})
		if err != nil {
			if isDefinite(err) {
				if abortErr := l.abort(ctx, order, "draw failed"); abortErr != nil {
					return nil, abortErr
				}
			}
			return nil, err
		}
		gOrder = drawn.Order
		order.OrderStatus = 4
	}

	if order.OrderStatus == 4 {
		if err := l.capture(ctx, order.RequestID); err != nil {
			// 奖品已经产生，不能回滚。下一次同 request_id 查询会继续 capture。
			l.Logger.Errorf("capture failed request_id=%s: %v", order.RequestID, err)
			return l.responseWith(order, gOrder)
		}
		if err := l.svcCtx.Store.Grant(ctx, order.RequestID, order.AmountFen, from); err != nil {
			return nil, mapError(l.ctx, err)
		}
		order.OrderStatus, order.PaymentStatus = 5, 2
	}
	return l.responseWith(order, gOrder)
}

func (l *BuyLogic) abort(ctx context.Context, order *store.Order, reason string) error {
	if _, err := l.svcCtx.Assets.ReleaseHold(ctx, &assets.ReleaseHoldRequest{
		RequestId: order.RequestID, Reason: reason,
	}); err != nil && status.Code(err) != codes.NotFound && status.Code(err) != codes.FailedPrecondition {
		// 释放失败时保持当前状态，等待重试，避免留下冻结资金。
		return err
	}
	if _, err := l.svcCtx.Gacha.Release(ctx, &gacha.ReleaseRequest{
		RequestId: order.RequestID, Reason: reason,
	}); err != nil && status.Code(err) != codes.NotFound && status.Code(err) != codes.FailedPrecondition {
		return err
	}
	return l.fail(ctx, order, reason)
}

func (l *BuyLogic) capture(ctx context.Context, requestID string) error {
	_, err := l.svcCtx.Assets.CaptureHold(ctx, &assets.CaptureHoldRequest{RequestId: requestID})
	return err
}

func (l *BuyLogic) fail(ctx context.Context, order *store.Order, reason string) error {
	return l.svcCtx.Store.Fail(ctx, order.RequestID, order.AmountFen, order.OrderStatus, reason)
}

func (l *BuyLogic) response(order *store.Order) (*trade.BuyResponse, error) {
	if order == nil {
		return nil, status.Error(codes.NotFound, "order not found")
	}
	tenant, err := tenantID(l.ctx)
	if err != nil {
		return nil, err
	}
	ctx := tenantctx.Outgoing(context.WithoutCancel(l.ctx), tenant)
	g, _ := l.svcCtx.Gacha.GetOrder(ctx, &gacha.GetOrderRequest{RequestId: order.RequestID, UserId: order.UserID})
	var gOrder *gacha.Order
	if g != nil {
		gOrder = g.Order
	}
	return l.responseWith(order, gOrder)
}

func (l *BuyLogic) responseWith(order *store.Order, gOrder *gacha.Order) (*trade.BuyResponse, error) {
	if gOrder == nil && order.OrderStatus >= 4 {
		tenant, err := tenantID(l.ctx)
		if err == nil {
			ctx := tenantctx.Outgoing(context.WithoutCancel(l.ctx), tenant)
			if g, e := l.svcCtx.Gacha.GetOrder(ctx, &gacha.GetOrderRequest{RequestId: order.RequestID, UserId: order.UserID}); e == nil {
				gOrder = g.Order
			}
		}
	}
	return &trade.BuyResponse{Order: toOrder(order, gOrder)}, nil
}

func isDefinite(err error) bool {
	switch status.Code(err) {
	case codes.InvalidArgument, codes.NotFound, codes.FailedPrecondition,
		codes.ResourceExhausted, codes.PermissionDenied, codes.AlreadyExists:
		return true
	default:
		return false
	}
}

func mustTenant(ctx context.Context) int64 {
	id, _ := tenantID(ctx)
	return id
}

func requestHash(userID, poolID int64, count, method int32) string {
	return fmt.Sprintf("%d:%d:%d:%d", userID, poolID, count, method)
}
