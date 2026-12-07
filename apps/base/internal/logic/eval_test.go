package logic

import "testing"

func TestEligibilityExpression(t *testing.T) {
	facts := map[string]any{
		"user_level": int64(3),
		"user_tags":  []string{"new", "vip"},
		"amount_fen": int64(1200),
	}
	cases := []struct {
		expr string
		want bool
	}{
		{`facts.user_level >= 3`, true},
		{`facts.user_level < 3`, false},
		{`has(facts.user_tags, "vip")`, true},
		{`has(facts.user_tags, "svip")`, false},
		{`facts.amount_fen == 1200`, true},
		{`facts.user_level >= 3 && has(facts.user_tags, "vip")`, true},
		{`facts.user_level < 3 || facts.amount_fen >= 1000`, true},
		{`facts.user_level in [1, 2, 3]`, true},
		{`facts.user_level in [4, 5]`, false},
	}
	for _, tc := range cases {
		got, err := evalEligibilityExpression(tc.expr, facts)
		if err != nil {
			t.Fatalf("%s: %v", tc.expr, err)
		}
		if got != tc.want {
			t.Fatalf("%s: got %v want %v", tc.expr, got, tc.want)
		}
	}
}

func TestEligibilityBoolExpression(t *testing.T) {
	facts := map[string]any{
		"risk_allowed": true,
		"risk_denied":  false,
		"user_level":   int64(3),
	}
	cases := []struct {
		expr string
		want bool
	}{
		{`facts.risk_allowed == true`, true},
		{`facts.risk_allowed != false`, true},
		{`facts.risk_denied == false`, true},
		{`facts.risk_denied == true`, false},
		{`facts.risk_allowed == true && facts.user_level >= 3`, true},
	}
	for _, tc := range cases {
		got, err := evalEligibilityExpression(tc.expr, facts)
		if err != nil {
			t.Fatalf("%s: %v", tc.expr, err)
		}
		if got != tc.want {
			t.Fatalf("%s: got %v want %v", tc.expr, got, tc.want)
		}
	}
	if _, err := evalEligibilityExpression(`facts.risk_allowed == 1`, facts); err == nil {
		t.Fatal("bool fact should not compare with number")
	}
}

func TestEligibilityExpressionMissingFact(t *testing.T) {
	if _, err := evalEligibilityExpression(`facts.user_level >= 3`, map[string]any{}); err == nil {
		t.Fatal("expected missing fact error")
	}
}

func TestRiskRule(t *testing.T) {
	facts := map[string]any{
		"amount_fen": int64(12000),
		"user_id":    int64(1000012),
		"box_id":     int64(1000001),
	}
	if hit, err := evalRiskRule(riskRuleEvalRow{FactKey: "amount_fen", Op: "gte", ExpectedValue: "10000"}, facts); err != nil || !hit {
		t.Fatalf("amount gte: hit=%v err=%v", hit, err)
	}
	if hit, err := evalRiskRule(riskRuleEvalRow{FactKey: "user_id", Op: "eq", ExpectedValue: "1000012"}, facts); err != nil || !hit {
		t.Fatalf("user eq: hit=%v err=%v", hit, err)
	}
	if hit, err := evalRiskRule(riskRuleEvalRow{FactKey: "box_id", Op: "in", ExpectedValue: "1000001,1000002"}, facts); err != nil || !hit {
		t.Fatalf("box in: hit=%v err=%v", hit, err)
	}
	if hit, err := evalRiskRule(riskRuleEvalRow{FactKey: "amount_fen", Op: "lte", ExpectedValue: "100"}, facts); err != nil || hit {
		t.Fatalf("amount lte: hit=%v err=%v", hit, err)
	}
}
