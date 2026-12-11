package store

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"

	"lucky/pkg/utils/tenantctx"
)

// TestStoreSoakReserveDraw 是可选的长稳测试：
//
//	LUCKY_SOAK=1 go test ./apps/gacha/internal/store -run TestStoreSoakReserveDraw -v
func TestStoreSoakReserveDraw(t *testing.T) {
	if os.Getenv("LUCKY_SOAK") == "" {
		t.Skip("set LUCKY_SOAK=1 to run soak test")
	}
	s := testStore(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	pool := newTestPool(t, s, 2000, 4, false)

	draw := func(i int) {
		req := fmt.Sprintf("soak-%d-%d", time.Now().UnixNano(), i)
		if _, err := s.Reserve(ctx, ReserveInput{
			RequestID: req, PoolID: pool.ID, UserID: int64(1000 + i%50), Count: 1,
			PaymentMethod: 1, EngineSeed: testEngineSeed,
		}); err != nil {
			t.Fatalf("reserve %d: %v", i, err)
		}
		if _, _, err := s.Draw(ctx, DrawInput{RequestID: req, UserID: int64(1000 + i%50)}); err != nil {
			t.Fatalf("draw %d: %v", i, err)
		}
	}

	for i := 0; i < 10; i++ {
		draw(i)
	}
	runtime.GC()
	time.Sleep(200 * time.Millisecond)
	runtime.GC()
	baseGoroutines := runtime.NumGoroutine()
	var before runtime.MemStats
	runtime.ReadMemStats(&before)

	const iterations = 500
	for i := 10; i < 10+iterations; i++ {
		draw(i)
	}

	runtime.GC()
	time.Sleep(300 * time.Millisecond)
	runtime.GC()
	afterGoroutines := runtime.NumGoroutine()
	var after runtime.MemStats
	runtime.ReadMemStats(&after)

	if afterGoroutines > baseGoroutines+10 {
		t.Fatalf("goroutines grew from %d to %d", baseGoroutines, afterGoroutines)
	}
	growth := int64(after.HeapAlloc) - int64(before.HeapAlloc)
	if growth > 64<<20 {
		t.Fatalf("heap grew by %d bytes", growth)
	}
	batches := 0
	s.ticketBatches.Range(func(_, _ any) bool {
		batches++
		return true
	})
	if batches > 1 {
		t.Fatalf("ticket batch cache grew to %d entries", batches)
	}
	t.Logf("soak ok: iterations=%d goroutines=%d->%d heap_growth=%dB batches=%d",
		iterations, baseGoroutines, afterGoroutines, growth, batches)
}
