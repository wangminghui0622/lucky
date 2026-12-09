package match

import (
	"testing"

	matchpb "lucky/apps/gacha/match"
)

func TestToPoolParsesEligibilityBindings(t *testing.T) {
	pool := toPool(poolRow{
		ID: 42, Name: "pool", ConfigJSON: `{"eligibilityBindings":[
			{"scene":"DISCOVER","policyId":1,"policyVersion":2},
			{"scene":"VIEW","policyId":3,"policyVersion":4},
			{"scene":"DRAW","policyId":5,"policyVersion":6}
		]}`,
	}, nil)
	if len(pool.EligibilityBindings) != 3 {
		t.Fatalf("bindings = %d, want 3", len(pool.EligibilityBindings))
	}
	want := []*matchpb.EligibilityBinding{
		{Scene: "DISCOVER", PolicyId: 1, PolicyVersion: 2},
		{Scene: "VIEW", PolicyId: 3, PolicyVersion: 4},
		{Scene: "DRAW", PolicyId: 5, PolicyVersion: 6},
	}
	for i, binding := range pool.EligibilityBindings {
		if binding.Scene != want[i].Scene || binding.PolicyId != want[i].PolicyId || binding.PolicyVersion != want[i].PolicyVersion {
			t.Fatalf("binding %d = %+v, want %+v", i, binding, want[i])
		}
	}
}

func TestToPoolWithoutEligibilityBindings(t *testing.T) {
	pool := toPool(poolRow{ID: 43, Name: "pool", ConfigJSON: `{}`}, nil)
	if len(pool.EligibilityBindings) != 0 {
		t.Fatalf("bindings = %d, want 0", len(pool.EligibilityBindings))
	}
}
