package logic

import (
	"testing"
	"time"
)

func TestStoredRefundStatusFromTask(t *testing.T) {
	cases := map[int32]int32{
		RefundOrderStatusPending:   1,
		RefundOrderStatusApproved:  2,
		RefundOrderStatusSuccess:   3,
		RefundOrderStatusRejected:  4,
		RefundOrderStatusException: 2,
		RefundOrderStatusManual:    2,
	}
	for taskStatus, want := range cases {
		if got := storedRefundStatusFromTask(taskStatus); got != want {
			t.Fatalf("task status %d => stored %d, want %d", taskStatus, got, want)
		}
	}
}

func TestRefundAutoApproveAt(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	primary := refundAutoConfigSnapshot{
		RemainingAmountFen: 1000, AuditLimitFen: 500, DelaySeconds: 30, AlternateCount: 0,
	}
	at := refundAutoApproveAt(primary, 500, now)
	if at == nil || at.Sub(now) != 30*time.Second {
		t.Fatalf("primary auto approve at=%v", at)
	}
	if got := refundAutoApproveAt(primary, 501, now); got != nil {
		t.Fatalf("amount above audit limit should not auto approve: %v", got)
	}
	primary.RemainingAmountFen = 499
	if got := refundAutoApproveAt(primary, 500, now); got != nil {
		t.Fatalf("insufficient remaining budget should not auto approve: %v", got)
	}
	alternate := refundAutoConfigSnapshot{
		AuditLimitFen: 500, DelaySeconds: -5, AlternateCount: 2, AlternateAmountFen: 300,
	}
	at = refundAutoApproveAt(alternate, 300, now)
	if at == nil || !at.Equal(now) {
		t.Fatalf("alternate negative delay should clamp to now: %v", at)
	}
	if got := refundAutoApproveAt(alternate, 301, now); got != nil {
		t.Fatalf("alternate amount too high should not auto approve: %v", got)
	}
}

func TestPaymentAccountType(t *testing.T) {
	cases := []struct {
		method   int32
		provider string
		want     string
	}{
		{2, "", "ALIPAY"},
		{3, "", "WECHAT"},
		{4, "", "BANK_CARD"},
		{0, "alipay", "ALIPAY"},
		{0, "wechat", "WECHAT"},
		{0, "unknown", "EXTERNAL"},
	}
	for _, tc := range cases {
		if got := paymentAccountType(tc.method, tc.provider); got != tc.want {
			t.Fatalf("paymentAccountType(%d,%q)=%q want %q", tc.method, tc.provider, got, tc.want)
		}
	}
}

func TestRefundOrderLabels(t *testing.T) {
	if normalizeRefundSource("") != "user" || normalizeRefundSource("admin") != "admin" {
		t.Fatal("unexpected refund source normalization")
	}
	if refundSourceText("admin") == "" || refundSourceText("user") == "" {
		t.Fatal("source text should not be empty")
	}
	if refundAutoModeText("primary") == "" || refundAutoModeText("alternate") == "" {
		t.Fatal("auto mode text should not be empty")
	}
	if refundBusinessTypeText("miniapp_recharge") == "miniapp_recharge" {
		t.Fatal("known business type should be localized")
	}
}
