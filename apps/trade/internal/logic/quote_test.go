package logic

import (
	"strings"
	"testing"

	"lucky/apps/trade/internal/store"
	"lucky/apps/trade/trade"
)

func TestQuoteRequestID(t *testing.T) {
	short := strings.Repeat("a", 62)
	if got := QuoteRequestID(short); got != short {
		t.Fatalf("short request id changed: %q", got)
	}
	long := strings.Repeat("b", 64)
	first := QuoteRequestID(long)
	second := QuoteRequestID(long)
	if first != second {
		t.Fatalf("quote request id is not deterministic: %q != %q", first, second)
	}
	if len(first) != marketingQuoteRequestMaxLen {
		t.Fatalf("quote request id length = %d, want %d", len(first), marketingQuoteRequestMaxLen)
	}
	if len("q_"+first) > 64 {
		t.Fatalf("quote token exceeds 64 chars: %d", len("q_"+first))
	}
}

func TestLoyaltyHoldID(t *testing.T) {
	short := "req-1"
	if got := LoyaltyHoldID(short); got != short+":p" {
		t.Fatalf("short loyalty hold id = %q", got)
	}
	long := strings.Repeat("c", 64)
	got := LoyaltyHoldID(long)
	if len(got) > 64 || got == "" || got == long+":p" {
		t.Fatalf("long loyalty hold id = %q (len %d)", got, len(got))
	}
}

func TestValidateQuoteContext(t *testing.T) {
	wallet := &store.Order{
		PaymentMethod:    int32(trade.PaymentMethod_PAYMENT_METHOD_WALLET),
		UserCouponID:     11,
		UseLoyaltyOffset: false,
	}
	valid := &store.QuoteContext{
		GrossFen: 1000, CouponDiscountFen: 200, PayableFen: 800,
		CashFen: 800, CouponNo: "uc_1", UserCouponID: 11,
	}
	if err := validateQuoteContext(valid, 1000, wallet); err != nil {
		t.Fatalf("valid quote rejected: %v", err)
	}
	loyalty := &store.QuoteContext{
		GrossFen: 1000, PayableFen: 1000, CashFen: 800, LoyaltyFen: 200,
		LoyaltyPointsDebit: 20, UseLoyaltyOffset: true,
	}
	walletLoyalty := *wallet
	walletLoyalty.UserCouponID = 0
	walletLoyalty.UseLoyaltyOffset = true
	if err := validateQuoteContext(loyalty, 1000, &walletLoyalty); err != nil {
		t.Fatalf("valid loyalty quote rejected: %v", err)
	}
	bad := *valid
	bad.PayableFen = 700
	if err := validateQuoteContext(&bad, 1000, wallet); err == nil {
		t.Fatal("expected amount mismatch")
	}
	unexpectedCoupon := &store.QuoteContext{
		GrossFen: 1000, CouponDiscountFen: 200, PayableFen: 800, CashFen: 800,
		CouponNo: "uc_1",
	}
	noCoupon := &store.Order{PaymentMethod: wallet.PaymentMethod}
	if err := validateQuoteContext(unexpectedCoupon, 1000, noCoupon); err == nil {
		t.Fatal("expected unexpected coupon error")
	}
	external := walletLoyalty
	external.PaymentMethod = int32(trade.PaymentMethod_PAYMENT_METHOD_ALIPAY)
	if err := validateQuoteContext(loyalty, 1000, &external); err == nil {
		t.Fatal("expected external loyalty error")
	}
}
