package logic

import "testing"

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
