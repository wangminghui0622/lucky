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
	tenant, err := tenantID(l.ctx)
	if err != nil {
		return nil, err
	}
	if in.RequestId == "" || in.UserId <= 0 || in.PoolId <= 0 || in.Count < 1 || in.Count > 100 {
		return nil, status.Error(codes.InvalidArgument, "invalid buy request")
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
		if existing.OrderStatus == 4 && existing.PaymentStatus != 2 {
			_ = l.capture(l.ctx, tenant, in.RequestId, existing.AmountFen)
			existing, _ = l.svcCtx.Store.Get(l.ctx, in.RequestId)
		}
		return l.response(existing)
	} else if !errors.Is(err, store.ErrNotFound) {
		return nil, mapError(l.ctx, err)
	}

	expireAt := time.Now().Add(5 * time.Minute)
	order, err := l.svcCtx.Store.Create(l.ctx, in.RequestId, requestHash(in.UserId, in.PoolId, in.Count, int32(in.PaymentMethod)),
		in.UserId, in.PoolId, 1, in.Count, 0, int32(in.PaymentMethod), expireAt)
	if err != nil {
		if existing, e := l.svcCtx.Store.Get(l.ctx, in.RequestId); e == nil {
			return l.response(existing)
		}
		return nil, mapError(l.ctx, err)
	}
	ctx := tenantctx.Outgoing(l.ctx, tenant)

	// Eligibility and risk checks must run before creating/reserving capacity.
	if _, err := l.svcCtx.Base.EvaluatePolicy(ctx, &base.EvaluatePolicyReq{
		RequestId: in.RequestId, UserId: in.UserId, BoxId: in.PoolId, Scene: "DRAW",
	}); err != nil {
		_ = l.fail(ctx, order, "eligibility check failed")
		return nil, err
	}
	if _, err := l.svcCtx.Base.RiskEvaluate(ctx, &base.RiskEvaluateReq{
		RequestId: in.RequestId, UserId: in.UserId, BoxId: in.PoolId, Scene: "DRAW",
	}); err != nil {
		_ = l.fail(ctx, order, "risk check failed")
		return nil, err
	}

	reserve, err := l.svcCtx.Gacha.Reserve(ctx, &gacha.ReserveRequest{
		RequestId: in.RequestId, PoolId: in.PoolId, UserId: in.UserId,
		Count: in.Count, PaymentMethod: gacha.PaymentMethod(in.PaymentMethod),
		ExpireAt: expireAt.Unix(),
	})
	if err != nil {
		_ = l.fail(ctx, order, "reserve failed")
		return nil, err
	}
	amount := reserve.Order.AmountFen
	if err := l.svcCtx.Store.Update(l.ctx, in.RequestId, amount, 1, 1, ""); err != nil {
		return nil, mapError(l.ctx, err)
	}

	if _, err := l.svcCtx.Assets.Hold(ctx, &assets.HoldRequest{
		RequestId: in.RequestId, UserId: in.UserId, WalletKind: assets.WalletKind_WALLET_KIND_CASH,
		AmountFen: amount, BizType: "trade", BizId: in.RequestId,
	}); err != nil {
		_, _ = l.svcCtx.Gacha.Release(ctx, &gacha.ReleaseRequest{RequestId: in.RequestId, Reason: "hold failed"})
		_ = l.fail(ctx, order, "wallet hold failed")
		return nil, err
	}
	if err := l.svcCtx.Store.Update(l.ctx, in.RequestId, amount, 1, 2, ""); err != nil {
		return nil, mapError(l.ctx, err)
	}

	if _, err := l.svcCtx.Gacha.Draw(ctx, &gacha.DrawRequest{RequestId: in.RequestId, UserId: in.UserId}); err != nil {
		_, _ = l.svcCtx.Assets.ReleaseHold(ctx, &assets.ReleaseHoldRequest{RequestId: in.RequestId, Reason: "draw failed"})
		_, _ = l.svcCtx.Gacha.Release(ctx, &gacha.ReleaseRequest{RequestId: in.RequestId, Reason: "draw failed"})
		_ = l.fail(ctx, order, "draw failed")
		return nil, err
	}
	if err := l.svcCtx.Store.Update(l.ctx, in.RequestId, amount, 1, 4, ""); err != nil {
		return nil, mapError(l.ctx, err)
	}

	if err := l.capture(ctx, tenant, in.RequestId, amount); err != nil {
		// The draw already succeeded. Leave the order in DRAWN/PAYING so a retry can capture again.
		logx.WithContext(ctx).Errorf("capture failed request_id=%s: %v", in.RequestId, err)
		updated, _ := l.svcCtx.Store.Get(l.ctx, in.RequestId)
		if updated != nil {
			return l.response(updated)
		}
		return nil, status.Error(codes.Internal, "capture failed")
	}
	updated, err := l.svcCtx.Store.Get(l.ctx, in.RequestId)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	_ = l.svcCtx.Store.AddLog(l.ctx, in.RequestId, 0, 5, "wallet purchase granted")
	return l.response(updated)
}

func (l *BuyLogic) capture(ctx context.Context, tenant int64, requestID string, amount int64) error {
	ctx = tenantctx.Outgoing(ctx, tenant)
	if _, err := l.svcCtx.Assets.CaptureHold(ctx, &assets.CaptureHoldRequest{RequestId: requestID}); err != nil {
		return err
	}
	return l.svcCtx.Store.Update(l.ctx, requestID, amount, 2, 5, "")
}

func (l *BuyLogic) fail(ctx context.Context, order *store.Order, reason string) error {
	_ = l.svcCtx.Store.Update(l.ctx, order.RequestID, order.AmountFen, 0, 9, "")
	_ = l.svcCtx.Store.AddLog(l.ctx, order.RequestID, order.OrderStatus, 9, reason)
	return nil
}

func (l *BuyLogic) response(order *store.Order) (*trade.BuyResponse, error) {
	if order == nil {
		return nil, status.Error(codes.NotFound, "order not found")
	}
	ctx := tenantctx.Outgoing(l.ctx, mustTenant(l.ctx))
	g, _ := l.svcCtx.Gacha.GetOrder(ctx, &gacha.GetOrderRequest{RequestId: order.RequestID, UserId: order.UserID})
	var gOrder *gacha.Order
	if g != nil {
		gOrder = g.Order
	}
	return &trade.BuyResponse{Order: toOrder(order, gOrder)}, nil
}

func mustTenant(ctx context.Context) int64 {
	id, _ := tenantID(ctx)
	return id
}

func requestHash(userID, poolID int64, count, method int32) string {
	return fmt.Sprintf("%d:%d:%d:%d", userID, poolID, count, method)
}
