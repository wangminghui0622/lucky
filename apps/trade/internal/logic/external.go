package logic

import (
	"context"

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

type paymentFlow struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func newPaymentFlow(ctx context.Context, svcCtx *svc.ServiceContext) *paymentFlow {
	return &paymentFlow{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// sync 主动查单：支付确认后完成抽奖。GetOrder 轮询和支付回调都会走到这里，保证幂等。
func (f *paymentFlow) sync(order *store.Order) (*store.Order, error) {
	if order == nil {
		return nil, status.Error(codes.NotFound, "order not found")
	}
	if order.PaymentMethod == int32(trade.PaymentMethod_PAYMENT_METHOD_WALLET) || order.OrderStatus >= 5 {
		return order, nil
	}
	if order.PaymentMethod < int32(trade.PaymentMethod_PAYMENT_METHOD_ALIPAY) ||
		order.PaymentMethod > int32(trade.PaymentMethod_PAYMENT_METHOD_BANK_CARD) {
		return order, nil
	}
	tenant, err := tenantID(f.ctx)
	if err != nil {
		return nil, err
	}
	ctx := tenantctx.Outgoing(f.ctx, tenant)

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
	if order.Mode == 3 {
		return f.syncInfinitePaid(ctx, order)
	}

	if order.OrderStatus < 4 {
		if _, err := f.svcCtx.Gacha.Draw(ctx, &gacha.DrawRequest{RequestId: order.RequestID, UserId: order.UserID}); err != nil {
			_ = f.svcCtx.Store.Update(f.ctx, order.RequestID, order.AmountFen, 1, 9, order.PaymentID)
			_ = f.svcCtx.Store.AddLog(f.ctx, order.RequestID, order.OrderStatus, 9, "draw failed after payment")
			return nil, err
		}
		if err := f.svcCtx.Store.Update(f.ctx, order.RequestID, order.AmountFen, 2, 4, order.PaymentID); err != nil {
			return nil, mapError(f.ctx, err)
		}
	}
	if err := f.svcCtx.Store.Update(f.ctx, order.RequestID, order.AmountFen, 2, 5, order.PaymentID); err != nil {
		return nil, mapError(f.ctx, err)
	}
	_ = f.svcCtx.Store.AddLog(f.ctx, order.RequestID, order.OrderStatus, 5, "external payment granted")

	updated, err := f.svcCtx.Store.Get(f.ctx, order.RequestID)
	if err != nil {
		return nil, mapError(f.ctx, err)
	}
	return updated, nil
}

func (f *paymentFlow) syncInfinitePaid(ctx context.Context, order *store.Order) (*store.Order, error) {
	from := order.OrderStatus
	if order.OrderStatus < 4 {
		if _, err := f.svcCtx.Gacha.Infinite().Draw(ctx, &infinitepb.DrawRequest{
			RequestId: order.RequestID, PoolId: order.PoolID, UserId: order.UserID, Count: order.Count,
			PaymentMethod: infinitepb.PaymentMethod(order.PaymentMethod), PaymentId: order.PaymentID,
		}); err != nil {
			refund, refundErr := f.svcCtx.Assets.Refund(ctx, &assets.RefundRequest{
				RequestId: order.RequestID, PaymentId: order.PaymentID,
				AmountFen: order.AmountFen, Reason: "infinite draw failed after payment",
			})
			if refundErr == nil && refund.Refund != nil {
				_ = f.svcCtx.Store.Update(f.ctx, order.RequestID, order.AmountFen, 4, 8, order.PaymentID)
				_ = f.svcCtx.Store.AddLog(f.ctx, order.RequestID, from, 8, "infinite draw failed, payment refunded")
			} else {
				_ = f.svcCtx.Store.Update(f.ctx, order.RequestID, order.AmountFen, 2, 9, order.PaymentID)
				_ = f.svcCtx.Store.AddLog(f.ctx, order.RequestID, from, 9, "infinite draw failed after payment")
				f.Logger.Errorf("infinite draw failed and refund failed request_id=%s draw=%v refund=%v",
					order.RequestID, err, refundErr)
			}
			return nil, err
		}
		if err := f.svcCtx.Store.Update(f.ctx, order.RequestID, order.AmountFen, 2, 4, order.PaymentID); err != nil {
			return nil, mapError(f.ctx, err)
		}
	}
	if err := f.svcCtx.Store.Update(f.ctx, order.RequestID, order.AmountFen, 2, 5, order.PaymentID); err != nil {
		return nil, mapError(f.ctx, err)
	}
	_ = f.svcCtx.Store.AddLog(f.ctx, order.RequestID, from, 5, "infinite external payment granted")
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
	if order.Mode == 3 {
		if synced.OrderStatus == 4 || synced.OrderStatus == 5 {
			resp, err := NewBuyLogic(f.ctx, f.svcCtx).responseInfinite(synced)
			if err != nil {
				return nil, err
			}
			return &trade.OrderResponse{Order: resp.Order}, nil
		}
		return &trade.OrderResponse{Order: toTradeOrder(synced)}, nil
	}
	ctx := tenantctx.Outgoing(f.ctx, mustTenant(f.ctx))
	g, _ := f.svcCtx.Gacha.GetOrder(ctx, &gacha.GetOrderRequest{RequestId: synced.RequestID, UserId: synced.UserID})
	var gOrder *gacha.Order
	if g != nil {
		gOrder = g.Order
	}
	return &trade.OrderResponse{Order: toOrder(synced, gOrder)}, nil
}
