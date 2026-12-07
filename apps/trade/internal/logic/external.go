package logic

import (
	"context"
	"strconv"
	"time"

	"lucky/apps/assets/assets"
	"lucky/apps/gacha/gacha"
	infinitepb "lucky/apps/gacha/infinite"
	"lucky/apps/trade/internal/store"
	"lucky/apps/trade/internal/svc"
	"lucky/apps/trade/trade"
	"lucky/pkg/utils/tenantctx"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (f *paymentFlow) lockSync(requestID string) (func(), error) {
	tenant, err := tenantID(f.ctx)
	if err != nil {
		return nil, err
	}
	key := "trade:pay:sync:lock:" + strconv.FormatInt(tenant, 10) + ":" + requestID
	token := uuid.NewString()
	deadline := time.Now().Add(10 * time.Second)
	for {
		ok, err := f.svcCtx.Redis.SetNX(f.ctx, key, token, 60*time.Second).Result()
		if err != nil {
			return nil, status.Error(codes.Unavailable, "acquire payment sync lock failed")
		}
		if ok {
			return func() {
				const script = `if redis.call("get", KEYS[1]) == ARGV[1] then return redis.call("del", KEYS[1]) else return 0 end`
				_, _ = f.svcCtx.Redis.Eval(context.Background(), script, []string{key}, token).Result()
			}, nil
		}
		if time.Now().After(deadline) {
			return nil, status.Error(codes.Aborted, "same payment is still syncing, retry")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

type paymentFlow struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func newPaymentFlow(ctx context.Context, svcCtx *svc.ServiceContext) *paymentFlow {
	return &paymentFlow{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// sync 主动查单：先向 assets 确认支付状态，支付成功后再执行发放。
// GetOrder 轮询走这里；支付回调已经确认过支付，直接走 grantPaid，避免重复查单。
func (f *paymentFlow) sync(order *store.Order) (*store.Order, error) {
	if !needsExternalSync(order) {
		return order, nil
	}
	tenant, err := tenantID(f.ctx)
	if err != nil {
		return nil, err
	}
	ctx := tenantctx.Outgoing(f.ctx, tenant)
	if order.PaymentID == "" && cashPaid(order) == 0 && order.OrderStatus >= store.OrderStatusPaying {
		return f.grantPaid(ctx, order)
	}
	payment, err := f.svcCtx.Assets.GetPayment(ctx, &assets.GetPaymentRequest{RequestId: order.RequestID})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return order, nil
		}
		return nil, err
	}
	if payment.Payment == nil || payment.Payment.Status != assets.PaymentStatus_PAYMENT_STATUS_PAID {
		return order, nil
	}
	return f.grantPaid(ctx, order)
}

// confirmPaid 供支付回调使用：调用方已完成渠道验签与支付单落库，不重复回查 assets。
func (f *paymentFlow) confirmPaid(order *store.Order) (*store.Order, error) {
	if !needsExternalSync(order) {
		return order, nil
	}
	tenant, err := tenantID(f.ctx)
	if err != nil {
		return nil, err
	}
	return f.grantPaid(tenantctx.Outgoing(f.ctx, tenant), order)
}

func needsExternalSync(order *store.Order) bool {
	if order == nil {
		return false
	}
	if order.PaymentMethod == int32(trade.PaymentMethod_PAYMENT_METHOD_WALLET) || order.OrderStatus >= store.OrderStatusGranted {
		return false
	}
	return order.PaymentMethod >= int32(trade.PaymentMethod_PAYMENT_METHOD_ALIPAY) &&
		order.PaymentMethod <= int32(trade.PaymentMethod_PAYMENT_METHOD_BANK_CARD)
}

// grantPaid 串行执行抽奖与状态落库；重复回调会等锁后读回已发放订单。
func (f *paymentFlow) grantPaid(ctx context.Context, order *store.Order) (*store.Order, error) {
	if order == nil {
		return nil, status.Error(codes.NotFound, "order not found")
	}
	unlock, err := f.lockSync(order.RequestID)
	if err != nil {
		return nil, err
	}
	defer unlock()
	fresh, err := f.svcCtx.Store.Get(f.ctx, order.RequestID)
	if err != nil {
		return nil, mapError(f.ctx, err)
	}
	order = fresh
	if order.OrderStatus >= store.OrderStatusGranted {
		return order, nil
	}
	switch order.OrderStatus {
	case store.OrderStatusFailed, store.OrderStatusRefunded, store.OrderStatusClosed, store.OrderStatusExpired:
		return order, nil
	}
	if order.Mode == store.ModeInfinite {
		return f.syncInfinitePaid(ctx, order)
	}

	if order.OrderStatus < store.OrderStatusDrawn {
		// server_v2 在支付成功后才扣库存；这里同样在 Draw 前才 Reserve。
		if err := f.reserveGashaponPaid(ctx, order); err != nil {
			if isDefinite(err) {
				f.refundGashaponPaid(ctx, order, "gashapon reserve failed after payment")
			}
			return nil, err
		}
		if _, err := f.svcCtx.Gacha.Draw(ctx, &gacha.DrawRequest{RequestId: order.RequestID, UserId: order.UserID}); err != nil {
			if isDefinite(err) {
				_, _ = f.svcCtx.Gacha.Release(ctx, &gacha.ReleaseRequest{RequestId: order.RequestID, Reason: "draw failed after payment"})
				f.refundGashaponPaid(ctx, order, "gashapon draw failed after payment")
			}
			return nil, err
		}
		if err := f.svcCtx.Store.Update(f.ctx, order.RequestID, order.AmountFen, store.PaymentStatusPaid, store.OrderStatusDrawn, order.PaymentID); err != nil {
			return nil, mapError(f.ctx, err)
		}
	}
	if err := commitMarketingQuote(ctx, f.svcCtx, order.QuoteToken); err != nil {
		// 奖品已产生，保留 DRAWN，等待恢复任务或查单重试提交报价。
		return nil, err
	}
	if err := f.svcCtx.Store.Update(f.ctx, order.RequestID, order.AmountFen, store.PaymentStatusPaid, store.OrderStatusGranted, order.PaymentID); err != nil {
		return nil, mapError(f.ctx, err)
	}
	_ = f.svcCtx.Store.AddLog(f.ctx, order.RequestID, order.OrderStatus, store.OrderStatusGranted, "external payment granted")

	updated, err := f.svcCtx.Store.Get(f.ctx, order.RequestID)
	if err != nil {
		return nil, mapError(f.ctx, err)
	}
	return updated, nil
}

// reserveGashaponPaid 在外部支付确认后、Draw 之前预占吉祥赏库存。
// server_v2 不在创建支付单时占库存，只有支付成功后才进入扣库存/开奖阶段。
func (f *paymentFlow) reserveGashaponPaid(ctx context.Context, order *store.Order) error {
	reserve, err := f.svcCtx.Gacha.Reserve(ctx, &gacha.ReserveRequest{
		RequestId: order.RequestID, PoolId: order.PoolID, UserId: order.UserID,
		Count: order.Count, PaymentMethod: gacha.PaymentMethod(order.PaymentMethod),
		ExpireAt: order.ExpireAt.Unix(), EngineSeed: order.EngineSeed,
	})
	if err != nil {
		return err
	}
	if reserve.Order == nil {
		return status.Error(codes.Internal, "reserve returned empty order")
	}
	if reserve.Order.AmountFen != grossAmount(order) {
		_, _ = f.svcCtx.Gacha.Release(ctx, &gacha.ReleaseRequest{RequestId: order.RequestID, Reason: "pool price changed"})
		return status.Error(codes.FailedPrecondition, "pool price changed after payment")
	}
	return nil
}

// cashPaid 返回订单实际支付的外部现金金额。
func cashPaid(order *store.Order) int64 {
	if order.QuoteToken != "" {
		return order.CashFen
	}
	return order.AmountFen
}

// grossAmount 返回优惠前的赏池金额。
func grossAmount(order *store.Order) int64 {
	if order.GrossFen > 0 {
		return order.GrossFen
	}
	return order.AmountFen
}

// refundGashaponPaid 在支付成功但后续预占/开奖确定失败时退款并释放库存和报价。
// 退款失败时保留订单状态，交给恢复任务继续重试，避免钱未退而券被释放。
func (f *paymentFlow) refundGashaponPaid(ctx context.Context, order *store.Order, reason string) {
	from := order.OrderStatus
	_, _ = f.svcCtx.Gacha.Release(ctx, &gacha.ReleaseRequest{RequestId: order.RequestID, Reason: reason})
	cash := cashPaid(order)
	if cash == 0 {
		_ = releaseMarketingQuote(ctx, f.svcCtx, order.RequestID, order.QuoteToken)
		_ = f.svcCtx.Store.Update(f.ctx, order.RequestID, order.AmountFen, store.PaymentStatusClosed, store.OrderStatusFailed, order.PaymentID)
		_ = f.svcCtx.Store.AddLog(f.ctx, order.RequestID, from, store.OrderStatusFailed, reason)
		return
	}
	refund, err := f.svcCtx.Assets.Refund(ctx, &assets.RefundRequest{
		RequestId: order.RequestID, PaymentId: order.PaymentID,
		AmountFen: cash, Reason: reason,
	})
	if err == nil && refund.Refund != nil {
		_ = releaseMarketingQuote(ctx, f.svcCtx, order.RequestID, order.QuoteToken)
		_ = f.svcCtx.Store.Update(f.ctx, order.RequestID, order.AmountFen, store.PaymentStatusRefunded, store.OrderStatusRefunded, order.PaymentID)
		_ = f.svcCtx.Store.AddLog(f.ctx, order.RequestID, from, store.OrderStatusRefunded, reason+", payment refunded")
		return
	}
	f.Logger.Errorf("gashapon draw failed and refund failed request_id=%s refund=%v", order.RequestID, err)
}

func (f *paymentFlow) syncInfinitePaid(ctx context.Context, order *store.Order) (*store.Order, error) {
	from := order.OrderStatus
	if order.OrderStatus < store.OrderStatusDrawn {
		if _, err := f.svcCtx.Gacha.Infinite().Draw(ctx, &infinitepb.DrawRequest{
			RequestId: order.RequestID, PoolId: order.PoolID, UserId: order.UserID, Count: order.Count,
			PaymentMethod: infinitepb.PaymentMethod(order.PaymentMethod), PaymentId: order.PaymentID,
			EngineSeed: order.EngineSeed,
		}); err != nil {
			cash := cashPaid(order)
			if cash == 0 {
				_ = releaseMarketingQuote(ctx, f.svcCtx, order.RequestID, order.QuoteToken)
				_ = f.svcCtx.Store.Update(f.ctx, order.RequestID, order.AmountFen, store.PaymentStatusClosed, store.OrderStatusFailed, order.PaymentID)
				_ = f.svcCtx.Store.AddLog(f.ctx, order.RequestID, from, store.OrderStatusFailed, "infinite draw failed")
				return nil, err
			}
			refund, refundErr := f.svcCtx.Assets.Refund(ctx, &assets.RefundRequest{
				RequestId: order.RequestID, PaymentId: order.PaymentID,
				AmountFen: cash, Reason: "infinite draw failed after payment",
			})
			if refundErr == nil && refund.Refund != nil {
				_ = releaseMarketingQuote(ctx, f.svcCtx, order.RequestID, order.QuoteToken)
				_ = f.svcCtx.Store.Update(f.ctx, order.RequestID, order.AmountFen, store.PaymentStatusRefunded, store.OrderStatusRefunded, order.PaymentID)
				_ = f.svcCtx.Store.AddLog(f.ctx, order.RequestID, from, store.OrderStatusRefunded, "infinite draw failed, payment refunded")
			} else {
				f.Logger.Errorf("infinite draw failed and refund failed request_id=%s draw=%v refund=%v",
					order.RequestID, err, refundErr)
			}
			return nil, err
		}
		if err := f.svcCtx.Store.Update(f.ctx, order.RequestID, order.AmountFen, store.PaymentStatusPaid, store.OrderStatusDrawn, order.PaymentID); err != nil {
			return nil, mapError(f.ctx, err)
		}
	}
	if err := commitMarketingQuote(ctx, f.svcCtx, order.QuoteToken); err != nil {
		return nil, err
	}
	if err := f.svcCtx.Store.Update(f.ctx, order.RequestID, order.AmountFen, store.PaymentStatusPaid, store.OrderStatusGranted, order.PaymentID); err != nil {
		return nil, mapError(f.ctx, err)
	}
	_ = f.svcCtx.Store.AddLog(f.ctx, order.RequestID, from, store.OrderStatusGranted, "infinite external payment granted")
	updated, err := f.svcCtx.Store.Get(f.ctx, order.RequestID)
	if err != nil {
		return nil, mapError(f.ctx, err)
	}
	return updated, nil
}

func (f *paymentFlow) response(order *store.Order) (*trade.OrderResponse, error) {
	synced, err := f.sync(order)
	if err != nil {
		return nil, err
	}
	return f.buildResponse(synced)
}

func (f *paymentFlow) buildResponse(order *store.Order) (*trade.OrderResponse, error) {
	if order.Mode == store.ModeInfinite {
		if order.OrderStatus == store.OrderStatusDrawn || order.OrderStatus == store.OrderStatusGranted {
			resp, err := NewBuyLogic(f.ctx, f.svcCtx).responseInfinite(order)
			if err != nil {
				return nil, err
			}
			return &trade.OrderResponse{Order: resp.Order}, nil
		}
		return &trade.OrderResponse{Order: toTradeOrder(order)}, nil
	}
	ctx := tenantctx.Outgoing(f.ctx, mustTenant(f.ctx))
	g, _ := f.svcCtx.Gacha.GetOrder(ctx, &gacha.GetOrderRequest{RequestId: order.RequestID, UserId: order.UserID})
	var gOrder *gacha.Order
	if g != nil {
		gOrder = g.Order
	}
	return &trade.OrderResponse{Order: toOrder(order, gOrder)}, nil
}
