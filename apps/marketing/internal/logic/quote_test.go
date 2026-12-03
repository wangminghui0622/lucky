package logic

import "testing"

func TestCouponDiscountFen(t *testing.T) {
	cases := []struct {
		name   string
		gross  int64
		kind   int32
		value  int64
		custom int64
		want   int64
	}{
		{name: "fixed", gross: 1000, kind: playerCouponKindFixedMinor, value: 500, want: 500},
		{name: "fixed cap at gross", gross: 300, kind: playerCouponKindFixedMinor, value: 500, want: 300},
		{name: "percent 50%", gross: 1000, kind: playerCouponKindPercentBps, value: 5000, want: 500},
		{name: "percent 100%", gross: 1000, kind: playerCouponKindPercentBps, value: 10000, want: 0},
		{name: "free", gross: 1000, kind: playerCouponKindFree, want: 1000},
		{name: "custom amount", gross: 1000, kind: playerCouponKindCustomMinor, value: 100, custom: 300, want: 300},
	}
	for _, tc := range cases {
		got, err := couponDiscountFen(tc.gross, tc.kind, tc.value, tc.custom)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got != tc.want {
			t.Fatalf("%s: got %d want %d", tc.name, got, tc.want)
		}
	}
}

func TestQuoteStatusName(t *testing.T) {
	if quoteStatusName(quoteStatusOpen) != "OPEN" || quoteStatusName(quoteStatusUsed) != "USED" {
		t.Fatal("unexpected quote status name")
	}
}
