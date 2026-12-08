package kafka

import "testing"

func TestNotifyOutboxCoalesces(t *testing.T) {
	const key = "test-outbox-notify"
	ch := OutboxNotify(key)
	NotifyOutbox(key)
	NotifyOutbox(key)

	select {
	case <-ch:
	default:
		t.Fatal("expected one notification")
	}

	select {
	case <-ch:
		t.Fatal("expected notifications to be coalesced")
	default:
	}
}
