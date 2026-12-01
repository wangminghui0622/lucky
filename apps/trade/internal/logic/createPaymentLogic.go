package logic

import (
	"context"
	"errors"
	"time"

	"lucky/apps/assets/assets"
	"lucky/apps/base/base"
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
	tenant, err := tenantID(l.ctx)
	if err != nil {
		return nil, err
	}
	if in.RequestId == "" || in.UserId <= 0 || in.PoolId <= 0 || in.Count < 1 || in.Count > 100 {
		return nil, status.Error(codes.InvalidArgument, "invalid payment request")
	}
	if in.Method < trade.PaymentMethod_PAYMENT_METHOD_ALIPAY || in.Method > trade.PaymentMethod_PAYMENT_METHOD_BANK_CARD {
		return nil, status.Error(codes.InvalidArgument, "invalid payment method")
	}
	if isInfinitePool(in.PoolId) {
		return l.createInfinitePayment(tenantctx.Outgoing(l.ctx, tenant), tenant, in)
	}
	if existing, err := l.svcCtx.Store.Get(l.ctx, in.RequestId); err == nil {
		if existing.UserID != in.UserId || existing.PoolID != in.PoolId || existing.Count != in.Count ||
			existing.PaymentMethod != int32(in.Method) {
			return nil, status.Error(codes.FailedPrecondition, "request_id already used with different parameters")
		}
		return l.response(existing)
	} else if !errors.Is(err, store.ErrNotFound) {
		return nil, mapError(l.ctx, err)
	}

	expireAt := time.Now().Add(15 * time.Minute)
	order, err := l.svcCtx.Store.Create(l.ctx, in.RequestId,
		requestHash(in.UserId, in.PoolId, in.Count, int32(in.Method)),
		in.UserId, in.PoolId, 2, in.Count, 0, int32(in.Method), expireAt)
	if err != nil {
		if existing, e := l.svcCtx.Store.Get(l.ctx, in.RequestId); e == nil {
			return l.response(existing)
		}
		return nil, mapError(l.ctx, err)
	}
	ctx := tenantctx.Outgoing(l.ctx, tenant)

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
		Count: in.Count, PaymentMethod: gacha.PaymentMethod(in.Method),
		ExpireAt: expireAt.Unix(),
	})
	if err != nil {
		_ = l.fail(ctx, order, "reserve failed")
		return nil, err
	}
	amount := reserve.Order.AmountFen

	payment, err := l.svcCtx.Assets.CreatePayment(ctx, &assets.CreatePaymentRequest{
		RequestId: in.RequestId,
		UserId:    in.UserId,
		AmountFen: amount,
		Method:    assets.PaymentMethod(in.Method),
		Subject:   "gacha purchase",
		ExpireAt:  expireAt.Unix(),
	})
	if err != nil {
		_, _ = l.svcCtx.Gacha.Release(ctx, &gacha.ReleaseRequest{RequestId: in.RequestId, Reason: "create payment failed"})
		_ = l.fail(ctx, order, "create payment failed")
		return nil, err
	}
	if err := l.svcCtx.Store.Update(l.ctx, in.RequestId, amount, 1, 2, in.RequestId); err != nil {
		return nil, mapError(l.ctx, err)
	}
	_ = l.svcCtx.Store.AddLog(l.ctx, in.RequestId, 1, 2, "external payment created")

	updated, err := l.svcCtx.Store.Get(l.ctx, in.RequestId)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	g, _ := l.svcCtx.Gacha.GetOrder(ctx, &gacha.GetOrderRequest{RequestId: in.RequestId, UserId: in.UserId})
	var gOrder *gacha.Order
	if g != nil {
		gOrder = g.Order
	}
	return &trade.CreatePaymentResponse{
		Order:   toOrder(updated, gOrder),
		Payment: toPaymentInfo(payment.Payment),
	}, nil
}

func (l *CreatePaymentLogic) createInfinitePayment(ctx context.Context, tenant int64, in *trade.CreatePaymentRequest) (*trade.CreatePaymentResponse, error) {
	if existing, err := l.svcCtx.Store.Get(l.ctx, in.RequestId); err == nil {
		if existing.UserID != in.UserId || existing.PoolID != in.PoolId || existing.Count != in.Count ||
			existing.PaymentMethod != int32(in.Method) {
			return nil, status.Error(codes.FailedPrecondition, "request_id already used with different parameters")
		}
		synced, syncErr := newPaymentFlow(l.ctx, l.svcCtx).sync(existing)
		if syncErr != nil {
			return nil, syncErr
		}
		return l.infiniteResponse(ctx, synced)
	} else if !errors.Is(err, store.ErrNotFound) {
		return nil, mapError(l.ctx, err)
	}

	expireAt := time.Now().Add(15 * time.Minute)
	order, err := l.svcCtx.Store.Create(l.ctx, in.RequestId,
		requestHash(in.UserId, in.PoolId, in.Count, int32(in.Method)),
		in.UserId, in.PoolId, 3, in.Count, 0, int32(in.Method), expireAt)
	if err != nil {
		if existing, e := l.svcCtx.Store.Get(l.ctx, in.RequestId); e == nil {
			return l.infiniteResponse(ctx, existing)
		}
		return nil, mapError(l.ctx, err)
	}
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
	poolResp, err := l.svcCtx.Gacha.Infinite().GetPool(ctx, &infinitepb.GetPoolRequest{PoolId: in.PoolId})
	if err != nil {
		_ = l.fail(ctx, order, "get infinite pool failed")
		return nil, err
	}
	if poolResp.Pool == nil {
		_ = l.fail(ctx, order, "infinite pool not found")
		return nil, status.Error(codes.NotFound, "pool not found")
	}
	amount := poolResp.Pool.PriceFen * int64(in.Count)

	payment, err := l.svcCtx.Assets.CreatePayment(ctx, &assets.CreatePaymentRequest{
		RequestId: in.RequestId,
		UserId:    in.UserId,
		AmountFen: amount,
		Method:    assets.PaymentMethod(in.Method),
		Subject:   "infinite gacha purchase",
		ExpireAt:  expireAt.Unix(),
	})
	if err != nil {
		_ = l.fail(ctx, order, "create payment failed")
		return nil, err
	}
	if err := l.svcCtx.Store.Update(l.ctx, in.RequestId, amount, 1, 2, in.RequestId); err != nil {
		return nil, mapError(l.ctx, err)
	}
	_ = l.svcCtx.Store.AddLog(l.ctx, in.RequestId, 1, 2, "infinite external payment created")
	updated, err := l.svcCtx.Store.Get(l.ctx, in.RequestId)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &trade.CreatePaymentResponse{
		Order:   toTradeOrder(updated),
		Payment: toPaymentInfo(payment.Payment),
	}, nil
}

func (l *CreatePaymentLogic) infiniteResponse(ctx context.Context, order *store.Order) (*trade.CreatePaymentResponse, error) {
	var payment *assets.PaymentOrder
	if p, err := l.svcCtx.Assets.GetPayment(ctx, &assets.GetPaymentRequest{RequestId: order.RequestID}); err == nil {
		payment = p.Payment
	}
	resp := &trade.CreatePaymentResponse{Payment: toPaymentInfo(payment)}
	if order.OrderStatus == 4 || order.OrderStatus == 5 {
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

func (l *CreatePaymentLogic) response(order *store.Order) (*trade.CreatePaymentResponse, error) {
	synced, err := newPaymentFlow(l.ctx, l.svcCtx).sync(order)
	if err != nil {
		return nil, err
	}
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
	_ = l.svcCtx.Store.Update(l.ctx, order.RequestID, order.AmountFen, 0, 9, "")
	return l.svcCtx.Store.AddLog(l.ctx, order.RequestID, order.OrderStatus, 9, reason)
}
