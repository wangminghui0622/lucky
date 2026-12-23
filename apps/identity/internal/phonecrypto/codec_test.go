package phonecrypto

import (
	"bytes"
	"strings"
	"testing"
)

func TestCodecSealExactAndSearch(t *testing.T) {
	codec, err := NewFromConfig("", "", "test-v1", 1, "unit-test-secret")
	if err != nil {
		t.Fatalf("new codec: %v", err)
	}
	record, err := codec.Seal(2, 7, "+8613800123456")
	if err != nil {
		t.Fatalf("seal: %v", err)
	}
	if len(record.GramTokens) != 8 {
		t.Fatalf("gram count=%d want 8", len(record.GramTokens))
	}
	record2, err := codec.Seal(2, 8, "13800123456")
	if err != nil {
		t.Fatalf("seal second: %v", err)
	}
	if bytes.Equal(record.Ciphertext, record2.Ciphertext) || record.ExactToken != record2.ExactToken {
		t.Fatal("randomized ciphertext and stable blind index required")
	}
	exact, err := codec.Exact(2, "13800123456")
	if err != nil || exact != record.ExactToken {
		t.Fatalf("exact token mismatch err=%v", err)
	}
	opened, err := codec.Open(2, 7, record)
	if err != nil || opened != "13800123456" {
		t.Fatalf("open=%q err=%v", opened, err)
	}
	if _, err := codec.Open(2, 8, record); err == nil {
		t.Fatal("aad user binding should reject wrong user")
	}
	tokens, err := codec.SearchTokens(2, "0012")
	if err != nil || len(tokens) != 1 {
		t.Fatalf("search tokens=%d err=%v", len(tokens), err)
	}
	found := false
	for _, token := range record.GramTokens {
		if token == tokens[0] {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("search gram token not present in sealed record")
	}
	if _, err := NormalizeCNMobile("12345"); err == nil {
		t.Fatal("invalid mobile should be rejected")
	}
	if _, err := Fragment("12"); err == nil {
		t.Fatal("short fragment should be rejected")
	}
	if masked := "13800123456"; !strings.Contains(masked[:3]+"****"+masked[7:], "****") {
		t.Fatal("mask expectation")
	}
}
