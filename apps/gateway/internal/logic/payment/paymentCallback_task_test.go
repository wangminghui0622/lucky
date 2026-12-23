package payment

import (
	"strings"
	"testing"
)

func TestPaymentTaskSpend(t *testing.T) {
	if got := paymentTaskSpend(`{"biz":"gacha","payableFen":880,"cashFen":680}`, 680); got != 880 {
		t.Fatalf("payable spend=%d want 880", got)
	}
	if got := paymentTaskSpend(`{"biz":"match"}`, 500); got != 500 {
		t.Fatalf("fallback spend=%d want 500", got)
	}
	if got := paymentTaskSpend(`not-json`, 0); got != 0 {
		t.Fatalf("invalid metadata spend=%d want 0", got)
	}
}

func TestPaymentTaskEventID(t *testing.T) {
	if got := paymentTaskEventID("ORDER1"); got != "pay:ORDER1" {
		t.Fatalf("short event id=%q", got)
	}
	long := strings.Repeat("x", 80)
	got := paymentTaskEventID(long)
	if len(got) > 64 || !strings.HasPrefix(got, "pay:") || got == "pay:"+long {
		t.Fatalf("long event id=%q len=%d", got, len(got))
	}
	if got != paymentTaskEventID(long) {
		t.Fatal("long event id should be deterministic")
	}
}
