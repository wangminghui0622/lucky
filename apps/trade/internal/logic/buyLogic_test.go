package logic

import (
	"testing"

	"lucky/apps/trade/internal/store"
	"lucky/apps/trade/trade"
)

func TestValidateOrderParams(t *testing.T) {
	wallet := trade.PaymentMethod_PAYMENT_METHOD_WALLET
	base := &store.Order{
		RequestID: "req-1", UserID: 100, PoolID: 1000001, Mode: 1,
		Count: 2, PaymentMethod: int32(wallet),
	}
	cases := []struct {
		name   string
		order  *store.Order
		userID int64
		poolID int64
		count  int32
		method trade.PaymentMethod
		ok     bool
	}{
		{name: "same gashapon", order: base, userID: 100, poolID: 1000001, count: 2, method: wallet, ok: true},
		{name: "same infinite", order: &store.Order{
			RequestID: "req-2", UserID: 100, PoolID: 2000001, Mode: 2, Count: 2, PaymentMethod: int32(wallet),
		}, userID: 100, poolID: 2000001, count: 2, method: wallet, ok: true},
		{name: "user mismatch", order: base, userID: 101, poolID: 1000001, count: 2, method: wallet},
		{name: "pool mismatch", order: base, userID: 100, poolID: 1000002, count: 2, method: wallet},
		{name: "count mismatch", order: base, userID: 100, poolID: 1000001, count: 3, method: wallet},
		{name: "payment mismatch", order: base, userID: 100, poolID: 1000001, count: 2, method: trade.PaymentMethod_PAYMENT_METHOD_ALIPAY},
		{name: "mode mismatch", order: &store.Order{
			RequestID: "req-3", UserID: 100, PoolID: 1000001, Mode: 2, Count: 2, PaymentMethod: int32(wallet),
		}, userID: 100, poolID: 1000001, count: 2, method: wallet},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateOrderParams(tc.order, tc.userID, tc.poolID, tc.count, tc.method, 0, false)
			if tc.ok && err != nil {
				t.Fatalf("expected ok, got %v", err)
			}
			if !tc.ok && err == nil {
				t.Fatal("expected conflict error")
			}
		})
	}
}
