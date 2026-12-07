package logic

import (
	"encoding/json"

	"lucky/apps/trade/internal/store"
)

type gachaPaymentMeta struct {
	Biz                string `json:"biz"`
	RequestId          string `json:"requestId"`
	UserId             int64  `json:"userId"`
	PoolId             int64  `json:"poolId"`
	Mode               int32  `json:"mode"`
	Count              int32  `json:"count"`
	QuoteToken         string `json:"quoteToken"`
	GrossFen           int64  `json:"grossFen"`
	CouponNo           string `json:"couponNo"`
	CouponDiscountFen  int64  `json:"couponDiscountFen"`
	LoyaltyPointsDebit int64  `json:"loyaltyPointsDebit"`
	LoyaltyFen         int64  `json:"loyaltyFen"`
	PayableFen         int64  `json:"payableFen"`
	CashFen            int64  `json:"cashFen"`
	PaymentMethod      int32  `json:"paymentMethod"`
}

// paymentMetadata 把报价快照写入 assets.payment_orders.metadata_json，
// 支付单详情、查单和对账都能看到优惠前金额、优惠券、积分和实付构成。
func paymentMetadata(order *store.Order, biz string) string {
	if order == nil {
		return "{}"
	}
	raw, _ := json.Marshal(gachaPaymentMeta{
		Biz: biz, RequestId: order.RequestID, UserId: order.UserID, PoolId: order.PoolID,
		Mode: order.Mode, Count: order.Count, QuoteToken: order.QuoteToken,
		GrossFen: order.GrossFen, CouponNo: order.CouponNo, CouponDiscountFen: order.CouponDiscountFen,
		LoyaltyPointsDebit: order.LoyaltyPointsDebit, LoyaltyFen: order.LoyaltyFen,
		PayableFen: order.PayableFen, CashFen: order.CashFen, PaymentMethod: order.PaymentMethod,
	})
	return string(raw)
}
