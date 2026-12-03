package drawengine

import (
	"bytes"
	"testing"
)

func fixture() (string, uint64, uint64, []byte, uint32, []Entry) {
	return "draw-1", 9, 3, bytes.Repeat([]byte{0x11}, 32), 4, []Entry{
		{EntryID: 1, Weight: 10, Remaining: 2},
		{EntryID: 2, Weight: 1, Remaining: 2},
	}
}

func TestDrawDeterministic(t *testing.T) {
	requestID, poolID, version, seed, count, entries := fixture()
	a, err := Draw(requestID, poolID, version, seed, count, entries, false)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Draw(requestID, poolID, version, seed, count, entries, false)
	if err != nil {
		t.Fatal(err)
	}
	if a.AuditHash != b.AuditHash {
		t.Fatalf("audit hash mismatch: %s != %s", a.AuditHash, b.AuditHash)
	}
	if len(a.Outcomes) != int(count) {
		t.Fatalf("outcome count = %d, want %d", len(a.Outcomes), count)
	}
	for i := range a.Outcomes {
		if a.Outcomes[i] != b.Outcomes[i] {
			t.Fatalf("outcome %d mismatch: %+v != %+v", i, a.Outcomes[i], b.Outcomes[i])
		}
	}
}

func TestFixedWeightIgnoresStock(t *testing.T) {
	requestID, poolID, version, seed, _, entries := fixture()
	count := uint32(1)
	a, err := Draw(requestID, poolID, version, seed, count, entries, false)
	if err != nil {
		t.Fatal(err)
	}
	more := append([]Entry(nil), entries...)
	more[0].Remaining = 10000
	b, err := Draw(requestID, poolID, version, seed, count, more, false)
	if err != nil {
		t.Fatal(err)
	}
	for i := range a.Outcomes {
		if a.Outcomes[i].EntryID != b.Outcomes[i].EntryID {
			t.Fatalf("fixed weight changed with stock at %d", i)
		}
	}
	if a.AuditHash == b.AuditHash {
		t.Fatal("audit hash should include stock")
	}
}

func TestQuantityWeightedIgnoresWeight(t *testing.T) {
	requestID, poolID, version, seed, count, entries := fixture()
	a, err := Draw(requestID, poolID, version, seed, count, entries, true)
	if err != nil {
		t.Fatal(err)
	}
	more := append([]Entry(nil), entries...)
	more[0].Weight = 999999
	b, err := Draw(requestID, poolID, version, seed, count, more, true)
	if err != nil {
		t.Fatal(err)
	}
	for i := range a.Outcomes {
		if a.Outcomes[i].EntryID != b.Outcomes[i].EntryID {
			t.Fatalf("quantity weighted changed with weight at %d", i)
		}
	}
}

func TestDuplicateEntry(t *testing.T) {
	_, err := Draw("r", 1, 1, bytes.Repeat([]byte{1}, 32), 1, []Entry{
		{EntryID: 1, Weight: 1, Remaining: 1},
		{EntryID: 1, Weight: 1, Remaining: 1},
	}, false)
	if err != ErrDuplicateEntry {
		t.Fatalf("err = %v, want duplicate entry", err)
	}
}

func TestRequestSeed(t *testing.T) {
	seed := RequestSeed("req-1")
	if len(seed) != 32 {
		t.Fatalf("seed len = %d", len(seed))
	}
	if !bytes.Equal(seed, RequestSeed("req-1")) {
		t.Fatal("request seed must be stable")
	}
}
