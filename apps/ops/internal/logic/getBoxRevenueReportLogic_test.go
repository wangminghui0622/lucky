package logic

import "testing"

func TestBuildBoxRevenueRows(t *testing.T) {
	rows := buildBoxRevenueRows("gashapon", []boxRevenuePoolRow{{
		PoolID: 1000001, ProjectName: "demo", TotalTickets: 500, UnitPriceFen: 100,
		DrawCount: 4, TotalConsumptionFen: 400, IssuedCostFen: 100000, RemainingCostFen: 12079200,
	}})
	if len(rows) != 1 {
		t.Fatalf("rows=%d", len(rows))
	}
	row := rows[0]
	if row.DrawRatioBps != 80 || row.PendingConsumptionFen != 49600 ||
		row.RevenueFen != -99600 || row.RevenueRateBps != -2490000 {
		t.Fatalf("unexpected row: %+v", row)
	}

	infinite := buildBoxRevenueRows("infinite", []boxRevenuePoolRow{{
		PoolID: 2000001, DrawCount: 10, TotalConsumptionFen: 1000, IssuedCostFen: 400,
	}})
	if len(infinite) != 1 || infinite[0].PendingConsumptionFen != 0 ||
		infinite[0].RevenueFen != 600 || infinite[0].RevenueRateBps != 6000 {
		t.Fatalf("unexpected infinite row: %+v", infinite)
	}
}

func TestBoxRevenueWelfare(t *testing.T) {
	cases := []struct {
		raw  string
		want bool
	}{
		{`{"isWelfare":true}`, true},
		{`{"isWelfare":false}`, false},
		{`{"tags":["福利"]}`, true},
		{`{"tags":["新品"]}`, false},
		{`{}`, false},
		{`not-json`, false},
	}
	for _, tc := range cases {
		if got := boxRevenueWelfare(tc.raw); got != tc.want {
			t.Fatalf("boxRevenueWelfare(%q)=%v, want %v", tc.raw, got, tc.want)
		}
	}
}
