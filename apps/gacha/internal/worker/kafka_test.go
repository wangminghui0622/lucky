package worker

import (
	"encoding/json"
	"testing"
)

func TestOutboxEnvelopeRoundTrip(t *testing.T) {
	envelope := outboxEnvelope{
		Source:      kafkaSourceGashapon,
		EventID:     42,
		TenantID:    1,
		EventKey:    "prize.grant:req-1:1",
		AggregateID: "req-1",
		EventType:   eventPrizeGrant,
		Attempts:    2,
		Payload:     json.RawMessage(`{"RequestID":"req-1","Unit":1}`),
	}
	body, err := json.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	var decoded outboxEnvelope
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Source != envelope.Source || decoded.EventID != envelope.EventID ||
		decoded.TenantID != envelope.TenantID || decoded.Attempts != envelope.Attempts {
		t.Fatalf("decoded = %+v", decoded)
	}
	if string(decoded.Payload) != string(envelope.Payload) {
		t.Fatalf("payload = %s", decoded.Payload)
	}
}

func TestValidEventType(t *testing.T) {
	tests := []struct {
		source    string
		eventType string
		want      bool
	}{
		{kafkaSourceGashapon, eventPrizeGrant, true},
		{kafkaSourceInfinite, eventInfinitePrizeGrant, true},
		{kafkaSourceMatch, matchEventPrizeGrant, true},
		{kafkaSourceGashapon, eventInfinitePrizeGrant, false},
		{"unknown", eventPrizeGrant, false},
	}
	for _, test := range tests {
		if got := validEventType(test.source, test.eventType); got != test.want {
			t.Fatalf("%s/%s: got %v, want %v", test.source, test.eventType, got, test.want)
		}
	}
}
