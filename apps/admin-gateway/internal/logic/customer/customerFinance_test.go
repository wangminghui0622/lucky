package customer

import "testing"

func TestParseYuanToFen(t *testing.T) {
	cases := []struct {
		raw    string
		want   int64
		hasErr bool
	}{
		{"1", 100, false},
		{"1.2", 120, false},
		{"1.23", 123, false},
		{" 1,234.5 ", 123450, false},
		{"0.01", 1, false},
		{"0", 0, true},
		{"-1", 0, true},
		{"1.234", 0, true},
		{"abc", 0, true},
		{"", 0, true},
	}
	for _, tc := range cases {
		got, err := parseYuanToFen(tc.raw)
		if tc.hasErr {
			if err == nil {
				t.Fatalf("parseYuanToFen(%q) expected error, got %d", tc.raw, got)
			}
			continue
		}
		if err != nil {
			t.Fatalf("parseYuanToFen(%q) unexpected error: %v", tc.raw, err)
		}
		if got != tc.want {
			t.Fatalf("parseYuanToFen(%q) = %d, want %d", tc.raw, got, tc.want)
		}
	}
}

func TestParsePositiveInteger(t *testing.T) {
	if got, err := parsePositiveInteger("1,000"); err != nil || got != 1000 {
		t.Fatalf("parsePositiveInteger(1,000) = %d, %v", got, err)
	}
	if _, err := parsePositiveInteger("0"); err == nil {
		t.Fatal("expected zero to be rejected")
	}
	if _, err := parsePositiveInteger("1.5"); err == nil {
		t.Fatal("expected decimal to be rejected")
	}
}

func TestWalletBalanceText(t *testing.T) {
	if got := walletBalanceText(1, 1000000); got != "10000.00" {
		t.Fatalf("cash balance = %q", got)
	}
	if got := walletBalanceText(2, 1500); got != "1500" {
		t.Fatalf("bonus balance = %q", got)
	}
	if got := walletBalanceText(1, 123); got != "1.23" {
		t.Fatalf("cash balance = %q", got)
	}
}
