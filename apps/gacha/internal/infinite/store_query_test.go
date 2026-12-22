package infinite

import (
	"fmt"
	"testing"
	"time"

	infinitepb "lucky/apps/gacha/infinite"
)

func newInfiniteTestPrize() []*infinitepb.Prize {
	return []*infinitepb.Prize{{
		PrizeIndex: 1, Name: "query-test-prize", Grade: "A", Weight: 1,
		StockMode: infinitepb.StockMode_STOCK_MODE_FINITE,
		Quantity:  5, Remaining: 5,
		PrizeKind: infinitepb.PrizeKind_PRIZE_KIND_POINTS, PointsAmount: 10,
	}}
}

func TestInfinitePoolQueriesAndUpdate(t *testing.T) {
	s := testServer(t)
	ctx := testCtx()
	name := fmt.Sprintf("query-pool-%d", time.Now().UnixNano())
	resp, err := s.CreatePool(ctx, &infinitepb.CreatePoolRequest{
		Name: name, PriceFen: 100, ConfigJson: "{}", Prizes: newInfiniteTestPrize(),
	})
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	poolID := resp.Pool.Id
	t.Cleanup(func() { cleanupInfinite(t, s, poolID) })

	detail, err := s.GetPool(ctx, &infinitepb.GetPoolRequest{PoolId: poolID})
	if err != nil {
		t.Fatalf("get pool: %v", err)
	}
	if detail.Pool.Name != name || detail.Pool.Status != infinitepb.PoolStatus_POOL_STATUS_DRAFT {
		t.Fatalf("unexpected pool: %+v", detail.Pool)
	}

	admin, err := s.ListAdminPools(ctx, &infinitepb.ListAdminPoolsRequest{
		PageSize: 100, Status: infinitepb.PoolStatus_POOL_STATUS_DRAFT,
	})
	if err != nil {
		t.Fatalf("list admin pools: %v", err)
	}
	found := false
	for _, pool := range admin.Pools {
		if pool.Id == poolID {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("draft pool %d not in admin list", poolID)
	}

	live, err := s.ListPools(ctx, &infinitepb.ListPoolsRequest{PageSize: 100})
	if err != nil {
		t.Fatalf("list pools: %v", err)
	}
	for _, pool := range live.Pools {
		if pool.Id == poolID {
			t.Fatalf("draft pool %d should not be in live list", poolID)
		}
	}

	updatedName := name + "-updated"
	updated, err := s.UpdatePool(ctx, &infinitepb.UpdatePoolRequest{
		PoolId: poolID, Name: updatedName, PriceFen: 200,
	})
	if err != nil {
		t.Fatalf("update pool: %v", err)
	}
	if updated.Pool.Name != updatedName || updated.Pool.PriceFen != 200 || updated.Pool.Version < 2 {
		t.Fatalf("unexpected updated pool: %+v", updated.Pool)
	}

	replaced, err := s.UpdatePool(ctx, &infinitepb.UpdatePoolRequest{
		PoolId: poolID,
		Prizes: []*infinitepb.Prize{{
			PrizeIndex: 2, Name: "replaced-prize", Grade: "B", Weight: 1,
			StockMode: infinitepb.StockMode_STOCK_MODE_FINITE,
			Quantity:  3, Remaining: 3,
			PrizeKind: infinitepb.PrizeKind_PRIZE_KIND_POINTS, PointsAmount: 20, GroupCode: "G1",
		}},
		Groups: []*infinitepb.PrizeGroup{{GroupCode: "G1", Name: "group-1", Weight: 1, SortOrder: 1}},
	})
	if err != nil {
		t.Fatalf("replace pool prizes: %v", err)
	}
	if len(replaced.Pool.Prizes) != 1 || replaced.Pool.Prizes[0].Name != "replaced-prize" {
		t.Fatalf("unexpected replaced prizes: %+v", replaced.Pool.Prizes)
	}
	if len(replaced.Pool.Groups) != 1 || replaced.Pool.Groups[0].GroupCode != "G1" {
		t.Fatalf("unexpected replaced groups: %+v", replaced.Pool.Groups)
	}

	if _, err := s.PublishPool(ctx, &infinitepb.PoolKeyRequest{PoolId: poolID}); err != nil {
		t.Fatalf("publish pool: %v", err)
	}
	live, err = s.ListPools(ctx, &infinitepb.ListPoolsRequest{PageSize: 100})
	if err != nil {
		t.Fatalf("list live pools: %v", err)
	}
	found = false
	for _, pool := range live.Pools {
		if pool.Id == poolID {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("published pool %d not in live list", poolID)
	}
}

func TestInfiniteDraw200Batch(t *testing.T) {
	s := testServer(t)
	ctx := testCtx()
	poolID := createInfinitePool(t, s, infinitepb.StockMode_STOCK_MODE_FINITE, 200)
	req := fmt.Sprintf("draw-200-%d", time.Now().UnixNano())
	resp, err := s.Draw(ctx, &infinitepb.DrawRequest{
		RequestId: req, PoolId: poolID, UserId: 7002, Count: 200,
		PaymentMethod: infinitepb.PaymentMethod_PAYMENT_METHOD_WALLET, EngineSeed: testSeed,
	})
	if err != nil {
		t.Fatalf("draw 200: %v", err)
	}
	if len(resp.Order.Awards) != 200 {
		t.Fatalf("expected 200 awards, got %d", len(resp.Order.Awards))
	}
	var awards, events int64
	if err := s.db.Table("infinite_awards").Where("tenant_id=1 AND request_id=?", req).Count(&awards).Error; err != nil {
		t.Fatalf("count awards: %v", err)
	}
	if awards != 200 {
		t.Fatalf("expected 200 award rows, got %d", awards)
	}
	if err := s.db.Raw(`SELECT COUNT(*) FROM kernel_effects
		WHERE tenant_id=1 AND effect_type IN ('outbox.publish', 'outbox.info')
		  AND JSON_UNQUOTE(JSON_EXTRACT(payload, '$.aggregateId'))=?`, req).Scan(&events).Error; err != nil {
		t.Fatalf("count outbox effects: %v", err)
	}
	if events != 201 {
		t.Fatalf("expected 201 outbox effects (200 prize + 1 completed), got %d", events)
	}
}

func TestInfiniteListRecordsAndStats(t *testing.T) {
	s := testServer(t)
	ctx := testCtx()
	poolID := createInfinitePool(t, s, infinitepb.StockMode_STOCK_MODE_FINITE, 5)
	req := fmt.Sprintf("records-%d", time.Now().UnixNano())
	if _, err := s.Draw(ctx, &infinitepb.DrawRequest{
		RequestId: req, PoolId: poolID, UserId: 7001, Count: 2,
		PaymentMethod: infinitepb.PaymentMethod_PAYMENT_METHOD_WALLET, EngineSeed: testSeed,
	}); err != nil {
		t.Fatalf("draw: %v", err)
	}

	records, err := s.ListRecords(ctx, &infinitepb.ListRecordsRequest{
		UserId: 7001, PoolId: poolID, PageSize: 20,
	})
	if err != nil {
		t.Fatalf("list records: %v", err)
	}
	if len(records.Records) != 1 || len(records.Records[0].Awards) != 2 {
		t.Fatalf("unexpected records: %+v", records.Records)
	}
	if records.Records[0].RequestId != req {
		t.Fatalf("unexpected request id: %s", records.Records[0].RequestId)
	}

	stats, err := s.GetPoolStats(ctx, &infinitepb.PoolStatsRequest{PoolId: poolID})
	if err != nil {
		t.Fatalf("pool stats: %v", err)
	}
	if stats.Stats == nil || stats.Stats.TotalDraws != 2 {
		t.Fatalf("unexpected stats: %+v", stats.Stats)
	}
}
