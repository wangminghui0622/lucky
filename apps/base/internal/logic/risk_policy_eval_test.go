package logic

import (
	"testing"

	"lucky/apps/base/base"
)

func TestCanaryBucketStable(t *testing.T) {
	first, ok := canaryBucket("DRAW", "salt-1", 100, 0)
	if !ok {
		t.Fatal("expected user bucket")
	}
	second, _ := canaryBucket("DRAW", "salt-1", 100, 0)
	if first != second {
		t.Fatalf("bucket changed: %d != %d", first, second)
	}
	otherScene, _ := canaryBucket("VIEW", "salt-1", 100, 0)
	otherSalt, _ := canaryBucket("DRAW", "salt-2", 100, 0)
	if first == otherScene && first == otherSalt {
		t.Fatal("scene/salt should affect bucket")
	}
	if _, ok := canaryBucket("DRAW", "salt-1", 0, 0); ok {
		t.Fatal("zero subject must not be eligible")
	}
}

func TestRiskDecisionIDAndHash(t *testing.T) {
	baseInput := riskInput{RequestID: "req-1", SceneCode: "DRAW", TenantID: 1, UserID: 7, DeviceID: 9, NumericFeatures: map[string]int64{"a": 1}, Context: map[string]string{}}
	id := riskDecisionID(baseInput)
	if id == "" || id == riskDecisionID(riskInput{RequestID: "req-2", SceneCode: "DRAW", TenantID: 1, UserID: 7, DeviceID: 9}) {
		t.Fatal("decision id should depend on request id")
	}
	hash := riskRequestHash(baseInput)
	baseInput.NumericFeatures["a"] = 2
	if hash == riskRequestHash(baseInput) {
		t.Fatal("request hash should change with features")
	}
}

func TestRiskFactMapping(t *testing.T) {
	cases := []struct {
		action  base.RiskDecisionAction
		allowed bool
		trust   string
	}{
		{base.RiskDecisionAction_RISK_DECISION_ACTION_ALLOW, true, "trusted"},
		{base.RiskDecisionAction_RISK_DECISION_ACTION_OBSERVE, true, "observed"},
		{base.RiskDecisionAction_RISK_DECISION_ACTION_CHALLENGE, false, "challenged"},
		{base.RiskDecisionAction_RISK_DECISION_ACTION_LIMIT, false, "limited"},
		{base.RiskDecisionAction_RISK_DECISION_ACTION_REVIEW, false, "review"},
		{base.RiskDecisionAction_RISK_DECISION_ACTION_DENY, false, "denied"},
		{base.RiskDecisionAction_RISK_DECISION_ACTION_UNSPECIFIED, false, "unknown"},
	}
	for _, tc := range cases {
		if got := riskActionAllowed(tc.action); got != tc.allowed {
			t.Fatalf("riskActionAllowed(%v)=%v, want %v", tc.action, got, tc.allowed)
		}
		if got := riskTrustLevel(tc.action); got != tc.trust {
			t.Fatalf("riskTrustLevel(%v)=%q, want %q", tc.action, got, tc.trust)
		}
	}
}
