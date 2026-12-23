package logic

import (
	"fmt"
	"testing"

	"lucky/apps/assets/assets"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestPaymentProviderSupportsChannel(t *testing.T) {
	cases := []struct {
		provider, channel int32
		want              bool
	}{
		{1, 1, true},
		{2, 2, true},
		{1, 2, false},
		{2, 1, false},
		{3, 1, false},
		{3, 2, false},
	}
	for _, tc := range cases {
		if got := paymentProviderSupportsChannel(tc.provider, tc.channel); got != tc.want {
			t.Fatalf("supports(%d,%d)=%v want %v", tc.provider, tc.channel, got, tc.want)
		}
	}
}

func TestSelectPaymentRouteCandidateWeightedDeterministic(t *testing.T) {
	candidates := []paymentRouteCandidate{
		{ID: 1, Provider: 2, MerchantAccountID: "a", Priority: 1, Weight: 100, Enabled: true},
		{ID: 2, Provider: 2, MerchantAccountID: "b", Priority: 1, Weight: 300, Enabled: true},
		{ID: 3, Provider: 2, MerchantAccountID: "c", Priority: 2, Weight: 10000, Enabled: true},
		{ID: 4, Provider: 2, MerchantAccountID: "disabled", Priority: 0, Weight: 10000, Enabled: false},
		{ID: 5, Provider: 1, MerchantAccountID: "wrong-channel", Priority: 0, Weight: 10000, Enabled: true},
	}
	counts := map[string]int{}
	for i := 0; i < 400; i++ {
		requestID := fmt.Sprintf("order-%d", i)
		first, err := selectPaymentRouteCandidate(1, 0, "", 2, candidates, requestID)
		if err != nil {
			t.Fatalf("select %s: %v", requestID, err)
		}
		second, err := selectPaymentRouteCandidate(1, 0, "", 2, candidates, requestID)
		if err != nil {
			t.Fatalf("reselect %s: %v", requestID, err)
		}
		if first.ID != second.ID {
			t.Fatalf("selection not deterministic for %s: %d != %d", requestID, first.ID, second.ID)
		}
		if first.Priority != 1 {
			t.Fatalf("priority %d selected for %s", first.Priority, requestID)
		}
		if first.MerchantAccountID != "a" && first.MerchantAccountID != "b" {
			t.Fatalf("unexpected merchant %q for %s", first.MerchantAccountID, requestID)
		}
		counts[first.MerchantAccountID]++
	}
	if counts["a"] == 0 || counts["b"] == 0 {
		t.Fatalf("weighted selection did not distribute: %+v", counts)
	}
	if counts["a"] > counts["b"] {
		t.Fatalf("heavier candidate should win more often: %+v", counts)
	}
}

func TestSelectPaymentRouteCandidatePinned(t *testing.T) {
	candidates := []paymentRouteCandidate{
		{ID: 1, Provider: 2, MerchantAccountID: "m1", Priority: 1, Weight: 100, Enabled: true},
		{ID: 2, Provider: 2, MerchantAccountID: "m2", Priority: 2, Weight: 100, Enabled: true},
		{ID: 3, Provider: 2, MerchantAccountID: "disabled", Priority: 0, Weight: 100, Enabled: false},
	}
	got, err := selectPaymentRouteCandidate(2, 2, "m2", 2, candidates, "order-1")
	if err != nil || got.ID != 2 {
		t.Fatalf("pinned select got=%+v err=%v", got, err)
	}
	if _, err := selectPaymentRouteCandidate(2, 2, "missing", 2, candidates, "order-1"); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("pinned missing want FailedPrecondition got %v", err)
	}
	if _, err := selectPaymentRouteCandidate(2, 2, "disabled", 2, candidates, "order-1"); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("pinned disabled want FailedPrecondition got %v", err)
	}
	if _, err := selectPaymentRouteCandidate(9, 0, "", 2, candidates, "order-1"); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("bad mode want FailedPrecondition got %v", err)
	}
}

func TestValidatePaymentRoutePolicy(t *testing.T) {
	basePolicy := func() *assets.PaymentRoutePolicy {
		return &assets.PaymentRoutePolicy{
			PolicyId: 7, TenantId: 1, Channel: 2, Scene: 3, Mode: 1, Version: 2,
		}
	}
	baseCandidates := func() []*assets.PaymentRouteCandidate {
		return []*assets.PaymentRouteCandidate{
			{Provider: 2, MerchantAccountId: "local", Priority: 1, Weight: 100, Enabled: true},
		}
	}
	if _, err := validatePaymentRoutePolicy(basePolicy(), 2, baseCandidates()); err != nil {
		t.Fatalf("valid auto policy rejected: %v", err)
	}

	pinned := basePolicy()
	pinned.Mode = 2
	pinned.PinnedProvider = 2
	pinned.PinnedMerchantAccountId = "local"
	if _, err := validatePaymentRoutePolicy(pinned, 2, baseCandidates()); err != nil {
		t.Fatalf("valid pinned policy rejected: %v", err)
	}

	cases := []struct {
		name       string
		p          *assets.PaymentRoutePolicy
		expected   int64
		candidates []*assets.PaymentRouteCandidate
		code       codes.Code
	}{
		{
			name:       "new policy must not set version",
			p:          &assets.PaymentRoutePolicy{TenantId: 1, Channel: 2, Scene: 3, Mode: 1, Version: 1},
			expected:   1,
			candidates: baseCandidates(),
			code:       codes.InvalidArgument,
		},
		{
			name:       "update version mismatch",
			p:          basePolicy(),
			expected:   1,
			candidates: baseCandidates(),
			code:       codes.InvalidArgument,
		},
		{
			name: "auto cannot pin",
			p: func() *assets.PaymentRoutePolicy {
				p := basePolicy()
				p.PinnedProvider = 2
				return p
			}(),
			expected:   2,
			candidates: baseCandidates(),
			code:       codes.InvalidArgument,
		},
		{
			name: "wechat channel rejects alipay provider",
			p: func() *assets.PaymentRoutePolicy {
				p := basePolicy()
				p.Channel = 1
				return p
			}(),
			expected:   2,
			candidates: baseCandidates(),
			code:       codes.InvalidArgument,
		},
		{
			name:     "candidate id must be zero",
			p:        basePolicy(),
			expected: 2,
			candidates: []*assets.PaymentRouteCandidate{
				{CandidateId: 1, Provider: 2, MerchantAccountId: "local", Priority: 1, Weight: 100, Enabled: true},
			},
			code: codes.InvalidArgument,
		},
		{
			name:     "duplicate candidate",
			p:        basePolicy(),
			expected: 2,
			candidates: []*assets.PaymentRouteCandidate{
				{Provider: 2, MerchantAccountId: "local", Priority: 1, Weight: 100, Enabled: true},
				{Provider: 2, MerchantAccountId: "local", Priority: 2, Weight: 100, Enabled: false},
			},
			code: codes.InvalidArgument,
		},
		{
			name:     "no enabled candidate",
			p:        basePolicy(),
			expected: 2,
			candidates: []*assets.PaymentRouteCandidate{
				{Provider: 2, MerchantAccountId: "local", Priority: 1, Weight: 100, Enabled: false},
			},
			code: codes.InvalidArgument,
		},
		{
			name:     "pinned candidate must be enabled",
			p:        pinned,
			expected: 2,
			candidates: []*assets.PaymentRouteCandidate{
				{Provider: 2, MerchantAccountId: "local", Priority: 1, Weight: 100, Enabled: false},
				{Provider: 2, MerchantAccountId: "other", Priority: 1, Weight: 100, Enabled: true},
			},
			code: codes.InvalidArgument,
		},
		{
			name:     "weight above limit",
			p:        basePolicy(),
			expected: 2,
			candidates: []*assets.PaymentRouteCandidate{
				{Provider: 2, MerchantAccountId: "local", Priority: 1, Weight: 10001, Enabled: true},
			},
			code: codes.InvalidArgument,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := validatePaymentRoutePolicy(tc.p, tc.expected, tc.candidates)
			if status.Code(err) != tc.code {
				t.Fatalf("got %v want code %s", err, tc.code)
			}
		})
	}
}
