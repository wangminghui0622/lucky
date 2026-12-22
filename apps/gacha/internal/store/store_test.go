package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/tenantctx"

	"gorm.io/gorm/logger"
)

const testEngineSeed = "1111111111111111111111111111111111111111111111111111111111111111"

func testStore(t *testing.T) *Store {
	t.Helper()
	dsn := os.Getenv("LUCKY_TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("LUCKY_TEST_MYSQL_DSN not set")
	}
	db, err := dbx.Open(dbx.Config{
		DataSource:             dsn,
		MaxOpenConns:           50,
		MaxIdleConns:           20,
		ConnMaxLifetimeSeconds: 300,
	})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	db.Logger = logger.Default.LogMode(logger.Silent)
	return New(db)
}

func testPrizes(total int64, withSpecial bool) []PrizeInput {
	prizes := []PrizeInput{{
		PrizeIndex: 11,
		Name:       "谢谢参与",
		Grade:      "N",
		Weight:     1,
		Quantity:   int32(total),
		PrizeKind:  0,
	}}
	if withSpecial {
		prizes = append(prizes,
			PrizeInput{PrizeIndex: 1, Name: "LAST", Grade: "SP", Weight: 0, Quantity: 1, PrizeKind: 1, CashFen: 100, SpecialKind: 1},
			PrizeInput{PrizeIndex: 2, Name: "MVP", Grade: "SP", Weight: 0, Quantity: 1, PrizeKind: 1, CashFen: 50, SpecialKind: 3},
		)
	}
	return prizes
}

func newTestPool(t *testing.T, s *Store, total int64, buckets int32, special bool) *Pool {
	t.Helper()
	name := fmt.Sprintf("m1-test-%d", time.Now().UnixNano())
	p, err := s.CreatePool(tenantctx.WithTenant(context.Background(), 1), CreatePoolInput{
		Name:         name,
		TotalTickets: total,
		PriceFen:     100,
		BucketCount:  buckets,
		ConfigJSON:   "{}",
		Prizes:       testPrizes(total, special),
	})
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	t.Cleanup(func() { cleanupPool(t, s, p.ID) })
	p, err = s.PublishPool(tenantctx.WithTenant(context.Background(), 1), p.ID)
	if err != nil {
		t.Fatalf("publish pool: %v", err)
	}
	return p
}

func cleanupPool(t *testing.T, s *Store, poolID int64) {
	t.Helper()
	ctx := tenantctx.WithTenant(context.Background(), 1)
	_ = s.db.WithContext(ctx).Exec("DELETE FROM gashapon_outbox_events WHERE tenant_id = 1 AND aggregate_id IN (SELECT request_id FROM gashapon_orders WHERE tenant_id = 1 AND pool_id = ?)", poolID).Error
	_ = s.db.WithContext(ctx).Exec(`DELETE ka FROM kernel_aggregates ka
		JOIN kernel_effects ke ON ke.tenant_id=ka.tenant_id AND ke.aggregate_id=ka.id
		WHERE ke.tenant_id=1 AND ke.effect_type IN ('outbox.publish', 'outbox.info')
		  AND JSON_UNQUOTE(JSON_EXTRACT(ke.payload, '$.aggregateId')) IN
		      (SELECT request_id FROM gashapon_orders WHERE tenant_id=1 AND pool_id=?)`, poolID).Error
	_ = s.db.WithContext(ctx).Exec(`DELETE FROM kernel_effects
		WHERE tenant_id=1 AND effect_type IN ('outbox.publish', 'outbox.info')
		  AND JSON_UNQUOTE(JSON_EXTRACT(payload, '$.aggregateId')) IN
		      (SELECT request_id FROM gashapon_orders WHERE tenant_id=1 AND pool_id=?)`, poolID).Error
	for _, q := range []string{
		"DELETE FROM game_session_transitions WHERE tenant_id = 1 AND mode = 'gashapon' AND request_id IN (SELECT request_id FROM gashapon_orders WHERE tenant_id = 1 AND pool_id = ?)",
		"DELETE FROM game_sessions WHERE tenant_id = 1 AND mode = 'gashapon' AND request_id IN (SELECT request_id FROM gashapon_orders WHERE tenant_id = 1 AND pool_id = ?)",
		"DELETE FROM gashapon_awards WHERE tenant_id = 1 AND pool_id = ?",
		"DELETE FROM gashapon_records WHERE tenant_id = 1 AND pool_id = ?",
		"DELETE FROM gashapon_participations WHERE tenant_id = 1 AND pool_id = ?",
		"DELETE FROM gashapon_participants WHERE tenant_id = 1 AND pool_id = ?",
		"DELETE FROM gashapon_order_buckets WHERE tenant_id = 1 AND pool_id = ?",
		"DELETE FROM gashapon_buckets WHERE tenant_id = 1 AND pool_id = ?",
		"DELETE FROM gashapon_orders WHERE tenant_id = 1 AND pool_id = ?",
		"DELETE FROM gashapon_prizes WHERE tenant_id = 1 AND pool_id = ?",
		"DELETE FROM gashapon_prize_counters WHERE tenant_id = 1 AND pool_id = ?",
		"DELETE FROM gashapon_pools WHERE tenant_id = 1 AND id = ?",
	} {
		_ = s.db.WithContext(ctx).Exec(q, poolID).Error
	}
}

func TestStoreReserveDrawRelease(t *testing.T) {
	s := testStore(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	pool := newTestPool(t, s, 10, 2, false)

	req := fmt.Sprintf("test-draw-%d", time.Now().UnixNano())
	if _, err := s.Reserve(ctx, ReserveInput{
		RequestID: req + "-noseed", PoolID: pool.ID, UserID: 1001, Count: 1, PaymentMethod: 1,
	}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("reserve without engine_seed should be invalid, got %v", err)
	}
	order, err := s.Reserve(ctx, ReserveInput{
		RequestID: req, PoolID: pool.ID, UserID: 1001, Count: 1, PaymentMethod: 1, EngineSeed: testEngineSeed,
	})
	if err != nil {
		t.Fatalf("reserve: %v", err)
	}
	if order.Status != orderReserved || order.AmountFen != 100 || order.RemainingTickets != 9 {
		t.Fatalf("unexpected order: %+v", order)
	}
	again, err := s.Reserve(ctx, ReserveInput{
		RequestID: req, PoolID: pool.ID, UserID: 1001, Count: 1, PaymentMethod: 1, EngineSeed: testEngineSeed,
	})
	if err != nil {
		t.Fatalf("reserve idempotent: %v", err)
	}
	if again.ID != order.ID {
		t.Fatalf("reserve idempotency failed: %d != %d", again.ID, order.ID)
	}

	drawn, awards, err := s.Draw(ctx, DrawInput{RequestID: req, UserID: 1001, PaymentID: "pay-1"})
	if err != nil {
		t.Fatalf("draw: %v", err)
	}
	if drawn.Status != orderDrawn || drawn.TicketEnd-drawn.TicketStart+1 != 1 || drawn.TicketStart < 1 {
		t.Fatalf("unexpected draw order: %+v", drawn)
	}
	if len(awards) != 1 {
		t.Fatalf("expected 1 award, got %d", len(awards))
	}
	var session struct {
		State   int32
		Version int64
	}
	if err := s.db.Raw(`SELECT state, version FROM gacha_play.game_sessions
		WHERE tenant_id=1 AND mode='gashapon' AND request_id=?`, req).Scan(&session).Error; err != nil {
		t.Fatalf("load gashapon session projection: %v", err)
	}
	if session.State != orderDrawn || session.Version != 2 {
		t.Fatalf("unexpected gashapon session projection: %+v", session)
	}
	var drawTransitions int64
	if err := s.db.Raw(`SELECT COUNT(*) FROM gacha_play.game_session_transitions
		WHERE tenant_id=1 AND mode='gashapon' AND request_id=?`, req).Scan(&drawTransitions).Error; err != nil {
		t.Fatalf("count draw transitions: %v", err)
	}
	if drawTransitions != 1 {
		t.Fatalf("expected 1 draw transition, got %d", drawTransitions)
	}
	if err := s.db.Exec(`UPDATE game_sessions SET state=? WHERE tenant_id=1 AND mode='gashapon' AND request_id=?`,
		orderReserved, req).Error; err != nil {
		t.Fatalf("corrupt projection: %v", err)
	}
	changed, err := s.ResyncGashaponSession(ctx, req, orderReserved)
	if err != nil || !changed {
		t.Fatalf("resync projection: changed=%v err=%v", changed, err)
	}
	if err := s.db.Raw(`SELECT state FROM gacha_play.game_sessions
		WHERE tenant_id=1 AND mode='gashapon' AND request_id=?`, req).Scan(&session.State).Error; err != nil {
		t.Fatalf("reload projection: %v", err)
	}
	if session.State != orderDrawn {
		t.Fatalf("expected projection repaired to DRAWN, got %d", session.State)
	}
	changed, err = s.ResyncGashaponSession(ctx, req, orderDrawn)
	if err != nil || changed {
		t.Fatalf("resync should be no-op when states match: changed=%v err=%v", changed, err)
	}
	var next int64
	if err := s.db.Raw("SELECT ticket_next FROM gashapon_pools WHERE tenant_id=1 AND id=?",
		pool.ID).Scan(&next).Error; err != nil {
		t.Fatal(err)
	}
	if next != drawn.TicketEnd+1 {
		t.Fatalf("expected pool ticket_next=%d, got %d", drawn.TicketEnd+1, next)
	}

	drawn2, awards2, err := s.Draw(ctx, DrawInput{RequestID: req, UserID: 1001})
	if err != nil {
		t.Fatalf("draw idempotent: %v", err)
	}
	if drawn2.TicketStart != drawn.TicketStart || len(awards2) != 1 {
		t.Fatalf("draw idempotency failed: %+v awards=%d", drawn2, len(awards2))
	}
	if err := s.db.Raw("SELECT ticket_next FROM gashapon_pools WHERE tenant_id=1 AND id=?",
		pool.ID).Scan(&next).Error; err != nil {
		t.Fatal(err)
	}
	if next != drawn.TicketEnd+1 {
		t.Fatalf("idempotent draw allocated tickets, next=%d", next)
	}
	if _, err := s.Release(ctx, req, "test"); !errors.Is(err, ErrConflict) {
		t.Fatalf("release after draw should conflict, got %v", err)
	}

	req2 := fmt.Sprintf("test-release-%d", time.Now().UnixNano())
	order2, err := s.Reserve(ctx, ReserveInput{
		RequestID: req2, PoolID: pool.ID, UserID: 1002, Count: 1, PaymentMethod: 1, EngineSeed: testEngineSeed,
	})
	if err != nil {
		t.Fatalf("reserve 2: %v", err)
	}
	if order2.RemainingTickets != 8 {
		t.Fatalf("expected remaining=8, got %d", order2.RemainingTickets)
	}
	released, err := s.Release(ctx, req2, "test")
	if err != nil || !released {
		t.Fatalf("release: %v %v", released, err)
	}
	var releasedSession struct {
		State   int32
		Version int64
	}
	if err := s.db.Raw(`SELECT state, version FROM gacha_play.game_sessions
		WHERE tenant_id=1 AND mode='gashapon' AND request_id=?`, req2).Scan(&releasedSession).Error; err != nil {
		t.Fatalf("load released session projection: %v", err)
	}
	if releasedSession.State != orderClosed || releasedSession.Version != 2 {
		t.Fatalf("unexpected released session projection: %+v", releasedSession)
	}
	var releaseTransitions int64
	if err := s.db.Raw(`SELECT COUNT(*) FROM gacha_play.game_session_transitions
		WHERE tenant_id=1 AND mode='gashapon' AND request_id=?`, req2).Scan(&releaseTransitions).Error; err != nil {
		t.Fatalf("count release transitions: %v", err)
	}
	if releaseTransitions != 1 {
		t.Fatalf("expected 1 release transition, got %d", releaseTransitions)
	}
	p, err := s.GetPool(ctx, pool.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if p.RemainingTickets != 9 {
		t.Fatalf("expected remaining=9 after release, got %d", p.RemainingTickets)
	}

	records, err := s.ListRecords(ctx, 1001, pool.ID, 0, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || len(records[0].Awards) != 1 {
		t.Fatalf("unexpected records: %+v", records)
	}
}

func TestStoreDraw200WithLargePayload(t *testing.T) {
	s := testStore(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	const total = 300
	pool, err := s.CreatePool(ctx, CreatePoolInput{
		Name:         fmt.Sprintf("draw200-%d", time.Now().UnixNano()),
		TotalTickets: total,
		PriceFen:     1000,
		BucketCount:  2,
		ConfigJSON:   "{}",
		Prizes: []PrizeInput{{
			PrizeIndex: 1,
			Name:       "200抽测试奖",
			Grade:      "A",
			Weight:     1,
			Quantity:   total,
			PrizeKind:  1,
			CashFen:    1,
			ImageURL:   "http://example.test/" + strings.Repeat("x", 300) + ".png",
		}},
	})
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	t.Cleanup(func() { cleanupPool(t, s, pool.ID) })
	if _, err := s.PublishPool(ctx, pool.ID); err != nil {
		t.Fatalf("publish pool: %v", err)
	}

	req := fmt.Sprintf("draw200-%d", time.Now().UnixNano())
	if _, err := s.Reserve(ctx, ReserveInput{
		RequestID: req, PoolID: pool.ID, UserID: 9001, Count: 200,
		PaymentMethod: 1, EngineSeed: testEngineSeed,
	}); err != nil {
		t.Fatalf("reserve 200: %v", err)
	}
	drawn, awards, err := s.Draw(ctx, DrawInput{RequestID: req, UserID: 9001})
	if err != nil {
		t.Fatalf("draw 200: %v", err)
	}
	if drawn.Count != 200 || len(awards) != 200 {
		t.Fatalf("unexpected 200 draw result: count=%d awards=%d", drawn.Count, len(awards))
	}
	if drawn.TicketEnd-drawn.TicketStart+1 != 200 {
		t.Fatalf("unexpected ticket range: %d..%d", drawn.TicketStart, drawn.TicketEnd)
	}
	var payloadLen int
	if err := s.db.Raw(`SELECT CHAR_LENGTH(payload) FROM kernel_effects
		WHERE tenant_id=1 AND effect_type='outbox.info' AND aggregate_key=?`, "draw.completed:"+req).Scan(&payloadLen).Error; err != nil {
		t.Fatalf("load outbox payload length: %v", err)
	}
	if payloadLen <= 65535 {
		t.Fatalf("expected large outbox payload, got %d bytes", payloadLen)
	}
}

func TestStoreLastAndMVP(t *testing.T) {
	s := testStore(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	pool := newTestPool(t, s, 2, 1, true)

	req := fmt.Sprintf("test-last-%d", time.Now().UnixNano())
	if _, err := s.Reserve(ctx, ReserveInput{
		RequestID: req, PoolID: pool.ID, UserID: 2001, Count: 2, PaymentMethod: 1, EngineSeed: testEngineSeed,
	}); err != nil {
		t.Fatalf("reserve: %v", err)
	}
	order, awards, err := s.Draw(ctx, DrawInput{RequestID: req, UserID: 2001})
	if err != nil {
		t.Fatalf("draw: %v", err)
	}
	if order.TicketStart != 1 || order.TicketEnd != 2 {
		t.Fatalf("unexpected tickets: %+v", order)
	}
	var last, mvp bool
	for _, a := range awards {
		if a.SpecialKind == specialLast {
			last = true
		}
		if a.SpecialKind == specialMVP {
			mvp = true
		}
	}
	if !last {
		t.Fatalf("LAST award missing: %+v", awards)
	}
	if !mvp {
		t.Fatalf("MVP award missing: %+v", awards)
	}
	if len(awards) != 4 {
		t.Fatalf("expected 4 awards (2 regular + LAST + MVP), got %d", len(awards))
	}
}

func TestStoreConcurrentReserveNoOversell(t *testing.T) {
	s := testStore(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	pool := newTestPool(t, s, 1000, 10, false)

	const n = 1000
	success := make([]string, n)
	errs := make(chan error, n)
	var wg sync.WaitGroup
	start := time.Now()
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			req := fmt.Sprintf("test-conc-%d-%d", time.Now().UnixNano(), i)
			_, err := s.Reserve(ctx, ReserveInput{
				RequestID: req, PoolID: pool.ID, UserID: int64(10000 + i), Count: 1, PaymentMethod: 1, EngineSeed: testEngineSeed,
			})
			if err != nil {
				errs <- err
				return
			}
			success[i] = req
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("reserve failed: %v", err)
	}
	t.Logf("1000 reserves in %s", time.Since(start))

	p, err := s.GetPool(ctx, pool.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if p.RemainingTickets != 0 {
		t.Fatalf("oversell/undersell: remaining=%d", p.RemainingTickets)
	}
	var orderCount int64
	if err := s.db.Raw("SELECT COUNT(*) FROM gashapon_orders WHERE pool_id=?", pool.ID).Scan(&orderCount).Error; err != nil {
		t.Fatal(err)
	}
	if orderCount != n {
		t.Fatalf("expected %d orders, got %d", n, orderCount)
	}

	for i := 0; i < 100; i++ {
		if success[i] == "" {
			t.Fatalf("missing success id at %d", i)
		}
		released, err := s.Release(ctx, success[i], "concurrency test")
		if err != nil || !released {
			t.Fatalf("release %s: %v %v", success[i], released, err)
		}
	}
	p, err = s.GetPool(ctx, pool.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if p.RemainingTickets != 100 {
		t.Fatalf("expected remaining=100 after 100 releases, got %d", p.RemainingTickets)
	}
}

func TestStorePrizeCounterInventory(t *testing.T) {
	s := testStore(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	pool, err := s.CreatePool(ctx, CreatePoolInput{
		Name:         fmt.Sprintf("counter-test-%d", time.Now().UnixNano()),
		TotalTickets: 2,
		PriceFen:     100,
		BucketCount:  10,
		ConfigJSON:   "{}",
		Prizes: []PrizeInput{
			{PrizeIndex: 1, Name: "PRIZE A", Grade: "A", Weight: 1, Quantity: 1, PrizeKind: 1, CashFen: 100},
			{PrizeIndex: 2, Name: "PRIZE B", Grade: "B", Weight: 1, Quantity: 1, PrizeKind: 1, CashFen: 50},
		},
	})
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	t.Cleanup(func() { cleanupPool(t, s, pool.ID) })
	if _, err := s.PublishPool(ctx, pool.ID); err != nil {
		t.Fatalf("publish pool: %v", err)
	}

	counts := map[int32]int{}
	for i := 0; i < 2; i++ {
		req := fmt.Sprintf("counter-%d-%d", time.Now().UnixNano(), i)
		if _, err := s.Reserve(ctx, ReserveInput{RequestID: req, PoolID: pool.ID, UserID: 3001, Count: 1, PaymentMethod: 1, EngineSeed: testEngineSeed}); err != nil {
			t.Fatalf("reserve %d: %v", i, err)
		}
		_, awards, err := s.Draw(ctx, DrawInput{RequestID: req, UserID: 3001})
		if err != nil {
			t.Fatalf("draw %d: %v", i, err)
		}
		if len(awards) != 1 {
			t.Fatalf("draw %d awards=%d", i, len(awards))
		}
		counts[awards[0].PrizeIndex]++
	}
	// 两个奖品各 1 个库存，2 次抽奖必须各命中一次，不能超发。
	if counts[1] != 1 || counts[2] != 1 {
		t.Fatalf("unexpected prize counts: %+v", counts)
	}

	var remaining int64
	if err := s.db.Raw(`SELECT COALESCE(SUM(remaining),0) FROM gashapon_prize_counters
		WHERE tenant_id=1 AND pool_id=?`, pool.ID).Scan(&remaining).Error; err != nil {
		t.Fatal(err)
	}
	if remaining != 0 {
		t.Fatalf("expected 0 remaining counters, got %d", remaining)
	}
	var shards int64
	if err := s.db.Raw(`SELECT COUNT(*) FROM gashapon_prize_counters
		WHERE tenant_id=1 AND pool_id=?`, pool.ID).Scan(&shards).Error; err != nil {
		t.Fatal(err)
	}
	if shards != 20 {
		t.Fatalf("expected 20 counter shards, got %d", shards)
	}
}

func TestStoreReserveAcrossBuckets(t *testing.T) {
	s := testStore(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	pool := newTestPool(t, s, 10, 10, false)

	// 把 10 个桶都打散成只剩 1 个，5 连抽必须跨 5 个桶拆单。
	if err := s.db.Exec(`UPDATE gashapon_buckets SET remaining = 1
		WHERE tenant_id = 1 AND pool_id = ?`, pool.ID).Error; err != nil {
		t.Fatal(err)
	}
	req := fmt.Sprintf("cross-bucket-%d", time.Now().UnixNano())
	order, err := s.Reserve(ctx, ReserveInput{
		RequestID: req, PoolID: pool.ID, UserID: 5001, Count: 5, PaymentMethod: 1, EngineSeed: testEngineSeed,
	})
	if err != nil {
		t.Fatalf("reserve across buckets: %v", err)
	}
	if order.RemainingTickets != 5 {
		t.Fatalf("expected 5 remaining tickets, got %d", order.RemainingTickets)
	}
	var allocCount, allocSum int64
	if err := s.db.Raw(`SELECT COUNT(*), COALESCE(SUM(count),0)
		FROM gashapon_order_buckets WHERE tenant_id = 1 AND order_id = ?`,
		order.ID).Row().Scan(&allocCount, &allocSum); err != nil {
		t.Fatal(err)
	}
	if allocCount != 5 || allocSum != 5 {
		t.Fatalf("unexpected allocations: rows=%d sum=%d", allocCount, allocSum)
	}
	// 总剩余 5，买 6 必须直接售罄，不能产生部分扣减。
	if _, err := s.Reserve(ctx, ReserveInput{
		RequestID: fmt.Sprintf("cross-bucket-soldout-%d", time.Now().UnixNano()),
		PoolID:    pool.ID, UserID: 5002, Count: 6, PaymentMethod: 1, EngineSeed: testEngineSeed,
	}); !errors.Is(err, ErrSoldOut) {
		t.Fatalf("expected sold out for 6 draws with 5 remaining, got %v", err)
	}

	if released, err := s.Release(ctx, req, "cross-bucket test"); err != nil || !released {
		t.Fatalf("release: %v %v", released, err)
	}
	p, err := s.GetPool(ctx, pool.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if p.RemainingTickets != 10 {
		t.Fatalf("expected 10 remaining tickets after release, got %d", p.RemainingTickets)
	}
}

func TestStoreUpdateLivePoolWithoutOrders(t *testing.T) {
	s := testStore(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	pool := newTestPool(t, s, 10, 10, false)

	updated, err := s.UpdatePool(ctx, UpdatePoolInput{
		ID:           pool.ID,
		Name:         fmt.Sprintf("live-update-%d", time.Now().UnixNano()),
		TotalTickets: 20,
		PriceFen:     200,
		BucketCount:  10,
		ConfigJSON:   "{}",
		Prizes:       testPrizes(20, false),
	})
	if err != nil {
		t.Fatalf("update live pool without orders: %v", err)
	}
	if updated.TotalTickets != 20 || updated.PriceFen != 200 {
		t.Fatalf("unexpected updated pool: %+v", updated)
	}
	var bucketTotal int64
	if err := s.db.Raw(`SELECT COALESCE(SUM(total),0) FROM gashapon_buckets
		WHERE tenant_id=1 AND pool_id=?`, pool.ID).Scan(&bucketTotal).Error; err != nil {
		t.Fatal(err)
	}
	if bucketTotal != 20 {
		t.Fatalf("expected rebuilt buckets total 20, got %d", bucketTotal)
	}

	req := fmt.Sprintf("live-update-%d", time.Now().UnixNano())
	if _, err := s.Reserve(ctx, ReserveInput{
		RequestID: req, PoolID: pool.ID, UserID: 7001, Count: 1, PaymentMethod: 1, EngineSeed: testEngineSeed,
	}); err != nil {
		t.Fatalf("reserve: %v", err)
	}
	if _, err := s.UpdatePool(ctx, UpdatePoolInput{
		ID:           pool.ID,
		Name:         "should fail",
		TotalTickets: 30,
		PriceFen:     200,
		BucketCount:  10,
		ConfigJSON:   "{}",
		Prizes:       testPrizes(30, false),
	}); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected conflict for live pool with orders, got %v", err)
	}
}

func TestStoreUpdateRetiredPoolWithoutOrders(t *testing.T) {
	s := testStore(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	pool := newTestPool(t, s, 10, 10, false)

	retired, err := s.RetirePool(ctx, pool.ID)
	if err != nil {
		t.Fatalf("retire pool: %v", err)
	}
	if retired.Status != poolSettled {
		t.Fatalf("expected settled status, got %d", retired.Status)
	}

	updated, err := s.UpdatePool(ctx, UpdatePoolInput{
		ID:           pool.ID,
		Name:         fmt.Sprintf("offline-update-%d", time.Now().UnixNano()),
		TotalTickets: 20,
		PriceFen:     200,
		BucketCount:  10,
		ConfigJSON:   "{}",
		Prizes:       testPrizes(20, false),
	})
	if err != nil {
		t.Fatalf("update retired pool without orders: %v", err)
	}
	if updated.TotalTickets != 20 || updated.PriceFen != 200 {
		t.Fatalf("unexpected updated retired pool: %+v", updated)
	}

	req := fmt.Sprintf("offline-update-%d", time.Now().UnixNano())
	poolWithOrder := newTestPool(t, s, 10, 10, false)
	if _, err := s.Reserve(ctx, ReserveInput{
		RequestID: req, PoolID: poolWithOrder.ID, UserID: 7002, Count: 1, PaymentMethod: 1, EngineSeed: testEngineSeed,
	}); err != nil {
		t.Fatalf("reserve: %v", err)
	}
	if _, err := s.RetirePool(ctx, poolWithOrder.ID); err != nil {
		t.Fatalf("retire pool with order: %v", err)
	}
	if _, err := s.UpdatePool(ctx, UpdatePoolInput{
		ID:           poolWithOrder.ID,
		Name:         "should fail offline",
		TotalTickets: 30,
		PriceFen:     200,
		BucketCount:  10,
		ConfigJSON:   "{}",
		Prizes:       testPrizes(30, false),
	}); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected conflict for retired pool with orders, got %v", err)
	}
}

func TestStoreOpenBox(t *testing.T) {
	s := testStore(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	now := time.Now().UnixNano()
	templateID := int64(9901)
	for _, q := range []string{
		"DELETE FROM box_open_records WHERE tenant_id=1 AND box_item_id IN (SELECT id FROM user_warehouse_items WHERE source_key=?)",
		"DELETE FROM user_warehouse_items WHERE tenant_id=1 AND source_key LIKE ?",
		"DELETE FROM box_drop_items WHERE tenant_id=1 AND template_id=?",
		"DELETE FROM box_templates WHERE tenant_id=1 AND id=?",
	} {
		args := []any{templateID}
		if strings.Contains(q, "source_key") {
			args = []any{fmt.Sprintf("testbox:%d:%%", now)}
		}
		_ = s.db.Exec(q, args...).Error
	}
	t.Cleanup(func() {
		_ = s.db.Exec("DELETE FROM box_open_records WHERE tenant_id=1 AND box_item_id IN (SELECT id FROM user_warehouse_items WHERE source_key LIKE ?)", fmt.Sprintf("testbox:%d:%%", now)).Error
		_ = s.db.Exec("DELETE FROM user_warehouse_items WHERE tenant_id=1 AND source_key LIKE ?", fmt.Sprintf("testbox:%d:%%", now)).Error
		_ = s.db.Exec("DELETE FROM box_drop_items WHERE tenant_id=1 AND template_id=?", templateID).Error
		_ = s.db.Exec("DELETE FROM box_templates WHERE tenant_id=1 AND id=?", templateID).Error
	})
	if err := s.db.Exec(`INSERT INTO box_templates (id, tenant_id, name, status, created_at, updated_at)
		VALUES (?, 1, 'test box', 1, NOW(), NOW())`, templateID).Error; err != nil {
		t.Fatal(err)
	}
	if err := s.db.Exec(`INSERT INTO box_drop_items
		(tenant_id, template_id, item_no, sku_id, name, weight, quantity, remaining, created_at, updated_at)
		VALUES (1, ?, 1, 7001, 'DROP ITEM', 1, -1, -1, NOW(), NOW())`, templateID).Error; err != nil {
		t.Fatal(err)
	}
	box, err := s.AddWarehouseItem(ctx, AddWarehouseItemInput{
		SourceKey:     fmt.Sprintf("testbox:%d:1", now),
		UserID:        4001,
		ItemType:      WarehouseItemBox,
		SourceType:    "test",
		BoxTemplateID: templateID,
		Name:          "TEST BOX",
	})
	if err != nil {
		t.Fatalf("add box: %v", err)
	}
	opened, item, err := s.OpenBox(ctx, 4001, box.ID, fmt.Sprintf("open-%d", now))
	if err != nil {
		t.Fatalf("open box: %v", err)
	}
	if opened.Status != WarehouseStatusOpened || item == nil || item.Name != "DROP ITEM" || item.ItemType != WarehouseItemGoods {
		t.Fatalf("unexpected open result: box=%+v item=%+v", opened, item)
	}
	retryBox, retryItem, err := s.OpenBox(ctx, 4001, box.ID, fmt.Sprintf("open-%d", now))
	if err != nil || retryBox.ID != opened.ID || retryItem.ID != item.ID {
		t.Fatalf("idempotent retry failed: %v %+v %+v", err, retryBox, retryItem)
	}
	if _, _, err := s.OpenBox(ctx, 4001, box.ID, fmt.Sprintf("open-other-%d", now)); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected conflict on second open, got %v", err)
	}

	expiredAt := time.Now().Add(-time.Minute)
	expiredBox, err := s.AddWarehouseItem(ctx, AddWarehouseItemInput{
		SourceKey:     fmt.Sprintf("testbox:%d:expired", now),
		UserID:        4001,
		ItemType:      WarehouseItemBox,
		SourceType:    "test",
		BoxTemplateID: templateID,
		Name:          "EXPIRED BOX",
		ExpiresAt:     &expiredAt,
	})
	if err != nil {
		t.Fatalf("add expired box: %v", err)
	}
	if _, _, err := s.OpenBox(ctx, 4001, expiredBox.ID, fmt.Sprintf("open-expired-%d", now)); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected expired conflict, got %v", err)
	}
	var expiredStatus int32
	if err := s.db.Raw("SELECT status FROM user_warehouse_items WHERE id=?", expiredBox.ID).Scan(&expiredStatus).Error; err != nil {
		t.Fatal(err)
	}
	if expiredStatus != WarehouseStatusExpired {
		t.Fatalf("expected expired status, got %d", expiredStatus)
	}
	if n, err := s.ExpireWarehouseBoxes(ctx, 100); err != nil || n < 0 {
		t.Fatalf("expire sweep: %d %v", n, err)
	}
}
