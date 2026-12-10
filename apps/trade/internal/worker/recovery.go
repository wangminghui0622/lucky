package worker

import (
	"context"
	"time"

	"lucky/apps/assets/assets"
	"lucky/apps/gacha/gacha"
	"lucky/apps/marketing/marketing"
	"lucky/apps/trade/internal/logic"
	"lucky/apps/trade/internal/store"
	"lucky/apps/trade/internal/svc"
	"lucky/apps/trade/trade"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
)

// recoveryInterval 是外部支付订单恢复扫描间隔。
const recoveryInterval = 30 * time.Second

// startRecovery 定期扫描已支付但未完成的外部支付订单，并按 server_v2 的
// 支付后开奖 / 失败退款逻辑继续推进。钱包订单仍由同一 request_id 的客户端重试恢复。
func startRecovery(ctx context.Context, svcCtx *svc.ServiceContext) {
	ticker := time.NewTicker(recoveryInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			recoverExternalOrders(ctx, svcCtx)
			recoverWalletOrders(ctx, svcCtx)
		}
	}
}

// recoverWalletOrders 扫描长时间停留在中间态的钱包订单（以及外部零现金订单），
// 按同一状态机继续开奖/发奖，过期未开奖则释放冻结资金和库存。
func recoverWalletOrders(ctx context.Context, svcCtx *svc.ServiceContext) {
	var orders []store.Order
	err := svcCtx.DB.WithContext(ctx).Table("orders").
		Select("id, tenant_id, request_id, expire_at").
		Where("order_status IN (?, ?, ?, ?)",
			store.OrderStatusCreated, store.OrderStatusReserved, store.OrderStatusPaying, store.OrderStatusPaid).
		Where("updated_at < DATE_SUB(NOW(), INTERVAL 2 MINUTE)").
		Where("(payment_method = ? OR (cash_fen = 0 AND payment_id = ''))", int32(trade.PaymentMethod_PAYMENT_METHOD_WALLET)).
		Order("id").
		Limit(100).
		Scan(&orders).Error
	if err != nil {
		logx.WithContext(ctx).Errorf("trade wallet recovery scan failed: %v", err)
		return
	}
	for i := range orders {
		order := &orders[i]
		orderCtx := tenantctx.WithTenant(ctx, order.TenantID)
		var err error
		if !order.ExpireAt.IsZero() && time.Now().After(order.ExpireAt) && store.IsOrderBeforeDrawn(order.OrderStatus) {
			err = logic.ExpireWalletOrder(orderCtx, svcCtx, order.RequestID, "wallet order expired")
		} else {
			err = logic.RecoverWalletOrder(orderCtx, svcCtx, order.RequestID)
		}
		if err != nil {
			logx.WithContext(orderCtx).Errorf("trade wallet recovery request_id=%s: %v", order.RequestID, err)
		}
	}
}

func recoverExternalOrders(ctx context.Context, svcCtx *svc.ServiceContext) {
	var orders []store.Order
	err := svcCtx.DB.WithContext(ctx).Table("orders").
		Select(`id, tenant_id, request_id, idempotency_key, user_id, pool_id, mode, count,
			amount_fen, quote_token, gross_fen, user_coupon_id, coupon_no, coupon_discount_fen,
			use_loyalty_offset, loyalty_points_debit, loyalty_fen, payable_fen, cash_fen,
			eligibility_facts_json, risk_input_json,
			payment_method, payment_status, order_status, payment_id, engine_seed, expire_at, created_at, updated_at`).
		Where("payment_method >= ? AND order_status IN (?, ?, ?, ?, ?) AND payment_id <> ''",
			int32(trade.PaymentMethod_PAYMENT_METHOD_ALIPAY),
			store.OrderStatusCreated, store.OrderStatusReserved, store.OrderStatusPaying,
			store.OrderStatusPaid, store.OrderStatusDrawn).
		Where("updated_at < DATE_SUB(NOW(), INTERVAL 2 MINUTE)").
		Order("id").
		Limit(100).
		Scan(&orders).Error
	if err != nil {
		logx.WithContext(ctx).Errorf("trade recovery scan failed: %v", err)
		return
	}
	for i := range orders {
		order := &orders[i]
		orderCtx := tenantctx.WithTenant(ctx, order.TenantID)
		payment, err := svcCtx.Assets.GetPayment(orderCtx, &assets.GetPaymentRequest{RequestId: order.RequestID})
		if err != nil {
			logx.WithContext(orderCtx).Errorf("trade recovery get payment request_id=%s: %v", order.RequestID, err)
			continue
		}
		if payment.Payment == nil {
			continue
		}
		switch payment.Payment.Status {
		case assets.PaymentStatus_PAYMENT_STATUS_PAID:
			if _, err := logic.NewConfirmPaymentLogic(orderCtx, svcCtx).ConfirmPayment(&trade.ConfirmPaymentRequest{
				RequestId: order.RequestID, PaymentId: order.PaymentID,
			}); err != nil {
				logx.WithContext(orderCtx).Errorf("trade recovery confirm payment request_id=%s: %v", order.RequestID, err)
			}
		case assets.PaymentStatus_PAYMENT_STATUS_FAILED, assets.PaymentStatus_PAYMENT_STATUS_CLOSED:
			expireExternalOrder(orderCtx, svcCtx, order)
		}
	}
}

func expireExternalOrder(ctx context.Context, svcCtx *svc.ServiceContext, order *store.Order) {
	if !store.IsOrderBeforeDrawn(order.OrderStatus) {
		return
	}
	_, _ = svcCtx.Assets.ReleaseHold(ctx, &assets.ReleaseHoldRequest{RequestId: order.RequestID, Reason: "external payment expired"})
	_, _ = svcCtx.Assets.ReleaseHold(ctx, &assets.ReleaseHoldRequest{RequestId: logic.LoyaltyHoldID(order.RequestID), Reason: "external payment expired"})
	_, _ = svcCtx.Marketing.ReleaseQuote(ctx, &marketing.ReleaseQuoteReq{RequestId: logic.QuoteRequestID(order.RequestID), QuoteToken: order.QuoteToken})
	_, _ = svcCtx.Gacha.Release(ctx, &gacha.ReleaseRequest{RequestId: order.RequestID, Reason: "external payment expired"})
	if err := svcCtx.Store.Update(ctx, order.RequestID, order.AmountFen, store.PaymentStatusClosed, store.OrderStatusExpired, order.PaymentID); err != nil {
		logx.WithContext(ctx).Errorf("trade recovery expire order request_id=%s: %v", order.RequestID, err)
		return
	}
	_ = svcCtx.Store.AddLog(ctx, order.RequestID, order.OrderStatus, store.OrderStatusExpired, "external payment expired")
}
