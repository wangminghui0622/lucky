package tenantctx

import (
	"context"
	"testing"
)

func TestWithTenant(t *testing.T) {
	ctx := WithTenant(context.Background(), 42)
	id, err := FromContext(ctx)
	if err != nil || id != 42 {
		t.Fatalf("id=%d err=%v", id, err)
	}
	if _, err := FromContext(context.Background()); err == nil {
		t.Fatal("expected missing tenant error")
	}
}
