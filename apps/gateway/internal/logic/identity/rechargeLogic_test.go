package identity

import (
	"testing"
	"time"

	"lucky/apps/assets/assets"
)

func TestNormalizeRechargeRequestID(t *testing.T) {
	got, err := normalizeRechargeRequestID("550e8400-e29b-41d4-a716-446655440000", "")
	if err != nil {
		t.Fatalf("normalize uuid: %v", err)
	}
	if got != "550e8400e29b41d4a716446655440000" {
		t.Fatalf("unexpected normalized id %q", got)
	}
	body, err := normalizeRechargeRequestID("", "RC_CUSTOM_01")
	if err != nil || body != "RC_CUSTOM_01" {
		t.Fatalf("body request id = %q err=%v", body, err)
	}
	generated, err := normalizeRechargeRequestID("", "")
	if err != nil || len(generated) != 34 || generated[:2] != "RC" {
		t.Fatalf("generated request id = %q err=%v", generated, err)
	}
	if _, err := normalizeRechargeRequestID("bad key", ""); err == nil {
		t.Fatal("expected invalid request id to fail")
	}
	long := ""
	for i := 0; i < 61; i++ {
		long += "a"
	}
	if _, err := normalizeRechargeRequestID(long, ""); err == nil {
		t.Fatal("expected overly long request id to fail")
	}
}

func TestRechargePaymentMetadataAndStatus(t *testing.T) {
	payment := &assets.PaymentOrder{
		RequestId: "RC1",
		Metadata:  `{"biz":"miniapp_recharge","requestId":"RC1","userId":9,"amountFen":100}`,
		Status:    assets.PaymentStatus_PAYMENT_STATUS_PAID,
	}
	if PaymentBiz(payment.Metadata) != "miniapp_recharge" || !IsRechargePayment(payment) {
		t.Fatal("expected recharge payment metadata to be recognized")
	}
	if IsRechargePayment(&assets.PaymentOrder{Metadata: `{"biz":"gacha"}`}) {
		t.Fatal("gacha payment must not be treated as recharge")
	}
	if status, paid := rechargeOrderStatus(payment); status != "paid" || !paid {
		t.Fatalf("paid status = %s/%v", status, paid)
	}
	expired := &assets.PaymentOrder{
		Status: assets.PaymentStatus_PAYMENT_STATUS_CREATED, ExpireAt: time.Now().Add(-time.Minute).Unix(),
	}
	if status, paid := rechargeOrderStatus(expired); status != "canceled" || paid {
		t.Fatalf("expired status = %s/%v", status, paid)
	}
}
