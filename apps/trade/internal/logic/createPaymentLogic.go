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
	if _, err := tenantID(l.ctx); err != nil {
		return nil, err
	}
	// 请求参数由 gateway 的 .api 统一校验；trade 只处理业务不变量和幂等。
	// 统一幂等校验：吉祥赏/无限赏、所有外部支付方式共用，必须在分支前完成。
	if existing, err := l.svcCtx.Store.Get(l.ctx, in.RequestId); err == nil {
		if verr := validatePaymentOrder(existing, in); verr != nil {
			return nil, verr
		}
		return l.resume(existing)
	} else if !errors.Is(err, store.ErrNotFound) {
		return nil, mapError(l.ctx, err)
	}
	return l.createPayment(in)
}

// createPayment 创建新的外部支付单；调用方必须已完成 request_id 参数校验。
func (l *CreatePaymentLogic) createPayment(in *trade.CreatePaymentRequest) (*trade.CreatePaymentResponse, error) {
	tenant, err := tenantID(l.ctx)
	if err != nil {
		return nil, err
	}
	ctx := tenantctx.Outgoing(l.ctx, tenant)
	if isInfinitePool(in.PoolId) {
		return l.createInfinitePayment(ctx, in)
	}
	return l.createGashaponPayment(ctx, in)
}

func (l *CreatePaymentLogic) createGashaponPayment(ctx context.Context, in *trade.CreatePaymentRequest) (*trade.CreatePaymentResponse, error) {
	expireAt := time.Now().Add(15 * time.Minute)
	order, err := l.svcCtx.Store.Create(l.ctx, in.RequestId,
		requestHash(in.UserId, in.PoolId, in.Count, int32(in.Method)),
		in.UserId, in.PoolId, store.ModeGashapon, in.Count, 0, int32(in.Method), in.EngineSeed, expireAt)
	if err != nil {
		if existing, e := l.svcCtx.Store.Get(l.ctx, in.RequestId); e == nil {
			if verr := validateOrderParams(existing, in.UserId, in.PoolId, in.Count, in.Method); verr != nil {
				return nil, verr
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

// prepareGashaponPayment 可重入地推进“定价 -> 资格 -> 风控 -> 库存预占 -> 支付单”。
// 已存在订单（例如进程在创建支付单前崩溃）会从当前状态继续，而不是重新建单。
func (l *CreatePaymentLogic) prepareGashaponPayment(ctx context.Context, order *store.Order) (*store.Order, error) {
	if order.OrderStatus >= store.OrderStatusPaying {
		return order, nil
	}
	if order.OrderStatus == store.OrderStatusCreated {
		if _, err := l.svcCtx.Base.EvaluatePolicy(ctx, &base.EvaluatePolicyReq{
			RequestId: order.RequestID, UserId: order.UserID, BoxId: order.PoolID, Scene: "DRAW",
		}); err != nil {
			if isDefinite(err) {
				_ = l.fail(ctx, order, "eligibility check failed")
			}
			return nil, err
		}
	}
	amount, err := quoteGashaponAmount(ctx, l.svcCtx, order)
	if err != nil {
		if isDefinite(err) {
			_ = l.fail(ctx, order, "quote pool failed")
		}
		return nil, err
	}
	order.AmountFen = amount
	if _, err := l.svcCtx.Base.RiskEvaluate(ctx, &base.RiskEvaluateReq{
		RequestId: order.RequestID, UserId: order.UserID, BoxId: order.PoolID,
		Scene: "DRAW", AmountFen: amount,
	}); err != nil {
		if isDefinite(err) {
			_ = l.fail(ctx, order, "risk check failed")
		}
		return nil, err
	}
	reserve, err := l.svcCtx.Gacha.Reserve(ctx, &gacha.ReserveRequest{
		RequestId: order.RequestID, PoolId: order.PoolID, UserId: order.UserID,
		Count: order.Count, PaymentMethod: gacha.PaymentMethod(order.PaymentMethod),
		ExpireAt: order.ExpireAt.Unix(), EngineSeed: order.EngineSeed,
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
	if reserve.Order.AmountFen != amount {
		_, _ = l.svcCtx.Gacha.Release(ctx, &gacha.ReleaseRequest{RequestId: order.RequestID, Reason: "pool price changed"})
		_ = l.fail(ctx, order, "pool price changed")
		return nil, status.Error(codes.Aborted, "pool price changed, retry with a new request_id")
	}
	amount = reserve.Order.AmountFen
	order.AmountFen = amount

	payment, err := l.svcCtx.Assets.CreatePayment(ctx, &assets.CreatePaymentRequest{
		RequestId: order.RequestID,
		UserId:    order.UserID,
		AmountFen: amount,
		Method:    assets.PaymentMethod(order.PaymentMethod),
		Subject:   "gacha purchase",
		ExpireAt:  order.ExpireAt.Unix(),
	})
	if err != nil {
		if isDefinite(err) {
			_, _ = l.svcCtx.Gacha.Release(ctx, &gacha.ReleaseRequest{RequestId: order.RequestID, Reason: "create payment failed"})
			_ = l.fail(ctx, order, "create payment failed")
		}
		return nil, err
	}
	if payment.Payment == nil {
		return nil, status.Error(codes.Internal, "create payment returned empty payment")
	}
	affected, err := l.svcCtx.Store.MarkPaying(l.ctx, order.RequestID, amount, order.RequestID)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	if affected {
		_ = l.svcCtx.Store.AddLog(l.ctx, order.RequestID, store.OrderStatusReserved, store.OrderStatusPaying, "external payment created")
	}
	updated, err := l.svcCtx.Store.Get(l.ctx, order.RequestID)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return updated, nil
}

func (l *CreatePaymentLogic) createInfinitePayment(ctx context.Context, in *trade.CreatePaymentRequest) (*trade.CreatePaymentResponse, error) {
	expireAt := time.Now().Add(15 * time.Minute)
	order, err := l.svcCtx.Store.Create(l.ctx, in.RequestId,
		requestHash(in.UserId, in.PoolId, in.Count, int32(in.Method)),
		in.UserId, in.PoolId, store.ModeInfinite, in.Count, 0, int32(in.Method), in.EngineSeed, expireAt)
	if err != nil {
		if existing, e := l.svcCtx.Store.Get(l.ctx, in.RequestId); e == nil {
			if verr := validateOrderParams(existing, in.UserId, in.PoolId, in.Count, in.Method); verr != nil {
				return nil, verr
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

// prepareInfinitePayment 可重入地推进“资格 -> 风控 -> 支付单”。
func (l *CreatePaymentLogic) prepareInfinitePayment(ctx context.Context, order *store.Order) (*store.Order, error) {
	if order.OrderStatus >= store.OrderStatusPaying {
		return order, nil
	}
	if order.OrderStatus == store.OrderStatusCreated {
		if _, err := l.svcCtx.Base.EvaluatePolicy(ctx, &base.EvaluatePolicyReq{
			RequestId: order.RequestID, UserId: order.UserID, BoxId: order.PoolID, Scene: "DRAW",
		}); err != nil {
			if isDefinite(err) {
				_ = l.fail(ctx, order, "eligibility check failed")
			}
			return nil, err
		}
	}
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
	if _, err := l.svcCtx.Base.RiskEvaluate(ctx, &base.RiskEvaluateReq{
		RequestId: order.RequestID, UserId: order.UserID, BoxId: order.PoolID,
		Scene: "DRAW", AmountFen: amount,
	}); err != nil {
		if isDefinite(err) {
			_ = l.fail(ctx, order, "risk check failed")
		}
		return nil, err
	}

	payment, err := l.svcCtx.Assets.CreatePayment(ctx, &assets.CreatePaymentRequest{
		RequestId: order.RequestID,
		UserId:    order.UserID,
		AmountFen: amount,
		Method:    assets.PaymentMethod(order.PaymentMethod),
		Subject:   "infinite gacha purchase",
		ExpireAt:  order.ExpireAt.Unix(),
	})
	if err != nil {
		if isDefinite(err) {
			_ = l.fail(ctx, order, "create payment failed")
		}
		return nil, err
	}
	if payment.Payment == nil {
		return nil, status.Error(codes.Internal, "create payment returned empty payment")
	}
	affected, err := l.svcCtx.Store.MarkPaying(l.ctx, order.RequestID, amount, order.RequestID)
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
	if err := validateOrderParams(order, in.UserId, in.PoolId, in.Count, in.Method); err != nil {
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
	if order.OrderStatus <= store.OrderStatusReserved {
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
