package logic

import (
	"context"
	"time"

	"lucky/apps/assets/assets"
	"lucky/apps/gacha/gacha"
	"lucky/apps/trade/internal/store"
	"lucky/apps/trade/internal/svc"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RecoverWalletOrder 由恢复任务重入钱包订单状态机；外部零现金订单也复用该路径。
func RecoverWalletOrder(ctx context.Context, svcCtx *svc.ServiceContext, requestID string) error {
	l := NewBuyLogic(ctx, svcCtx)
	unlock, err := l.lockBuyRequest(requestID)
	if err != nil {
		return err
	}
	defer unlock()
	order, err := svcCtx.Store.Get(ctx, requestID)
	if err != nil {
		return mapError(ctx, err)
	}
	if !recoverableOrder(order) {
		return nil
	}
	if !order.ExpireAt.IsZero() && time.Now().After(order.ExpireAt) && store.IsOrderBeforeDrawn(order.OrderStatus) {
		return expireWalletOrder(ctx, l, order)
	}
	if order.Mode == store.ModeInfinite {
		_, err = l.runInfinite(order)
	} else {
		_, err = l.run(order)
	}
	return err
}

// ExpireWalletOrder 由恢复任务关闭过期的未开奖订单，释放冻结资金、报价和库存。
func ExpireWalletOrder(ctx context.Context, svcCtx *svc.ServiceContext, requestID, reason string) error {
	l := NewBuyLogic(ctx, svcCtx)
	unlock, err := l.lockBuyRequest(requestID)
	if err != nil {
		return err
	}
	defer unlock()
	order, err := svcCtx.Store.Get(ctx, requestID)
	if err != nil {
		return mapError(ctx, err)
	}
	if !recoverableOrder(order) || !store.IsOrderBeforeDrawn(order.OrderStatus) {
		return nil
	}
	if _, err := svcCtx.Assets.ReleaseHold(ctx, &assets.ReleaseHoldRequest{RequestId: order.RequestID, Reason: reason}); err != nil &&
		status.Code(err) != codes.NotFound && status.Code(err) != codes.FailedPrecondition {
		return err
	}
	if _, err := svcCtx.Assets.ReleaseHold(ctx, &assets.ReleaseHoldRequest{RequestId: LoyaltyHoldID(order.RequestID), Reason: reason}); err != nil &&
		status.Code(err) != codes.NotFound && status.Code(err) != codes.FailedPrecondition {
		return err
	}
	if err := releaseMarketingQuote(ctx, svcCtx, order.RequestID, order.QuoteToken); err != nil {
		return err
	}
	if _, err := svcCtx.Gacha.Release(ctx, &gacha.ReleaseRequest{RequestId: order.RequestID, Reason: reason}); err != nil &&
		status.Code(err) != codes.NotFound && status.Code(err) != codes.FailedPrecondition {
		return err
	}
	return l.expire(ctx, order, reason)
}

func (l *BuyLogic) expire(ctx context.Context, order *store.Order, reason string) error {
	from := order.OrderStatus
	if err := l.svcCtx.Store.Update(ctx, order.RequestID, order.AmountFen, store.PaymentStatusClosed, store.OrderStatusExpired, order.PaymentID); err != nil {
		return mapError(ctx, err)
	}
	_ = l.svcCtx.Store.AddLog(ctx, order.RequestID, from, store.OrderStatusExpired, reason)
	return nil
}

func recoverableOrder(order *store.Order) bool {
	if order == nil {
		return false
	}
	switch order.OrderStatus {
	case store.OrderStatusClosed, store.OrderStatusExpired, store.OrderStatusRefunded, store.OrderStatusFailed,
		store.OrderStatusGranted:
		return false
	}
	if order.PaymentMethod == int32(1) { // WALLET
		return true
	}
	return order.CashFen == 0 && order.PaymentID == ""
}

func expireWalletOrder(ctx context.Context, l *BuyLogic, order *store.Order) error {
	if _, err := l.svcCtx.Assets.ReleaseHold(ctx, &assets.ReleaseHoldRequest{RequestId: order.RequestID, Reason: "wallet order expired"}); err != nil &&
		status.Code(err) != codes.NotFound && status.Code(err) != codes.FailedPrecondition {
		return err
	}
	if _, err := l.svcCtx.Assets.ReleaseHold(ctx, &assets.ReleaseHoldRequest{RequestId: LoyaltyHoldID(order.RequestID), Reason: "wallet order expired"}); err != nil &&
		status.Code(err) != codes.NotFound && status.Code(err) != codes.FailedPrecondition {
		return err
	}
	if err := releaseMarketingQuote(ctx, l.svcCtx, order.RequestID, order.QuoteToken); err != nil {
		return err
	}
	if _, err := l.svcCtx.Gacha.Release(ctx, &gacha.ReleaseRequest{RequestId: order.RequestID, Reason: "wallet order expired"}); err != nil &&
		status.Code(err) != codes.NotFound && status.Code(err) != codes.FailedPrecondition {
		return err
	}
	return l.expire(ctx, order, "wallet order expired")
}
