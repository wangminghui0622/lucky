package middleware

import "testing"

func TestNormalizeRequestID(t *testing.T) {
	if got := normalizeRequestID("abc-123_4.5:6"); got != "abc-123_4.5:6" {
		t.Fatalf("valid id changed: %s", got)
	}
	for _, raw := range []string{"", "   ", "bad id", "bad\nid", "bad/id"} {
		got := normalizeRequestID(raw)
		if got == "" || got == raw || len(got) != 36 {
			t.Fatalf("invalid id %q => %q, want generated uuid", raw, got)
		}
	}
}
