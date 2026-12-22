package logic

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	assetsclient "lucky/apps/assets/assetsClient"
	"lucky/apps/marketing/internal/store"
	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"
	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/tenantctx"

	"google.golang.org/grpc"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type fakeQuoteAssets struct {
	assetsclient.Assets
}

func (f *fakeQuoteAssets) GetWallet(_ context.Context, _ *assetsclient.GetWalletRequest, _ ...grpc.CallOption) (*assetsclient.WalletResponse, error) {
	return &assetsclient.WalletResponse{}, nil
}

func openQuoteKernelTest(t *testing.T) (*gorm.DB, *svc.ServiceContext) {
	t.Helper()
	dsn := os.Getenv("LUCKY_TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("LUCKY_TEST_MYSQL_DSN not set")
	}
	db, err := dbx.Open(dbx.Config{
		DataSource:             dsn,
		MaxOpenConns:           10,
		MaxIdleConns:           5,
		ConnMaxLifetimeSeconds: 300,
	})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	db.Logger = logger.Default.LogMode(logger.Silent)
	return db, &svc.ServiceContext{
		DB:         db,
		QuoteState: store.NewQuoteStateStore(db),
		Assets:     &fakeQuoteAssets{},
	}
}

func cleanupQuoteKernel(t *testing.T, db *gorm.DB, requestID string) {
	t.Helper()
	token := quoteToken(requestID)
	t.Cleanup(func() {
		_ = db.Exec(`DELETE FROM kernel_aggregate_events WHERE tenant_id=1 AND aggregate_type=? AND aggregate_key=?`,
			store.QuoteAggregateType, token).Error
		_ = db.Exec(`DELETE FROM kernel_aggregates WHERE tenant_id=1 AND aggregate_type=? AND aggregate_key=?`,
			store.QuoteAggregateType, token).Error
		_ = db.Exec(`DELETE FROM quote_locks WHERE tenant_id=1 AND request_id=?`, requestID).Error
	})
}

func loadQuoteKernel(t *testing.T, db *gorm.DB, requestID string) (int32, int64, int64) {
	t.Helper()
	token := quoteToken(requestID)
	var row struct {
		State   int32
		Version int64
	}
	if err := db.Raw(`SELECT state, version FROM kernel_aggregates
		WHERE tenant_id=1 AND aggregate_type=? AND aggregate_key=?`, store.QuoteAggregateType, token).
		Scan(&row).Error; err != nil {
		t.Fatalf("load quote aggregate: %v", err)
	}
	var events int64
	if err := db.Raw(`SELECT COUNT(*) FROM kernel_aggregate_events
		WHERE tenant_id=1 AND aggregate_type=? AND aggregate_key=?`, store.QuoteAggregateType, token).
		Scan(&events).Error; err != nil {
		t.Fatalf("count quote events: %v", err)
	}
	return row.State, row.Version, events
}

func TestQuoteKernelCheckoutLockCommit(t *testing.T) {
	db, svcCtx := openQuoteKernelTest(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	requestID := fmt.Sprintf("quote-kernel-commit-%d", time.Now().UnixNano())
	cleanupQuoteKernel(t, db, requestID)

	checkout, err := NewQuoteCheckoutLogic(ctx, svcCtx).QuoteCheckout(&marketing.QuoteCheckoutReq{
		RequestId: requestID, UserId: 1001, BoxId: 1000001, GrossFen: 1000,
	})
	if err != nil {
		t.Fatalf("checkout: %v", err)
	}
	state, version, events := loadQuoteKernel(t, db, requestID)
	if state != quoteStatusOpen || version != 0 || events != 0 {
		t.Fatalf("unexpected open quote kernel state=%d version=%d events=%d", state, version, events)
	}
	if _, err := NewLockQuoteLogic(ctx, svcCtx).LockQuote(&marketing.LockQuoteReq{
		RequestId: requestID, QuoteToken: checkout.QuoteToken,
	}); err != nil {
		t.Fatalf("lock: %v", err)
	}
	state, version, events = loadQuoteKernel(t, db, requestID)
	if state != quoteStatusLocked || version != 1 || events != 1 {
		t.Fatalf("unexpected locked quote kernel state=%d version=%d events=%d", state, version, events)
	}
	if _, err := NewCommitQuoteLogic(ctx, svcCtx).CommitQuote(&marketing.CommitQuoteReq{
		QuoteToken: checkout.QuoteToken,
	}); err != nil {
		t.Fatalf("commit: %v", err)
	}
	state, version, events = loadQuoteKernel(t, db, requestID)
	if state != quoteStatusUsed || version != 2 || events != 2 {
		t.Fatalf("unexpected used quote kernel state=%d version=%d events=%d", state, version, events)
	}
	// USED 后释放是幂等 no-op，不应改写内核聚合。
	if resp, err := NewReleaseQuoteLogic(ctx, svcCtx).ReleaseQuote(&marketing.ReleaseQuoteReq{
		RequestId: requestID, QuoteToken: checkout.QuoteToken,
	}); err != nil || resp.GetStatus() != "USED" {
		t.Fatalf("release used quote: resp=%+v err=%v", resp, err)
	}
	state, version, events = loadQuoteKernel(t, db, requestID)
	if state != quoteStatusUsed || version != 2 || events != 2 {
		t.Fatalf("used quote changed after release state=%d version=%d events=%d", state, version, events)
	}
}

func TestQuoteKernelReleaseAndReopen(t *testing.T) {
	db, svcCtx := openQuoteKernelTest(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	requestID := fmt.Sprintf("quote-kernel-release-%d", time.Now().UnixNano())
	cleanupQuoteKernel(t, db, requestID)

	checkout, err := NewQuoteCheckoutLogic(ctx, svcCtx).QuoteCheckout(&marketing.QuoteCheckoutReq{
		RequestId: requestID, UserId: 1002, BoxId: 1000001, GrossFen: 2000,
	})
	if err != nil {
		t.Fatalf("checkout: %v", err)
	}
	if _, err := NewLockQuoteLogic(ctx, svcCtx).LockQuote(&marketing.LockQuoteReq{
		RequestId: requestID, QuoteToken: checkout.QuoteToken,
	}); err != nil {
		t.Fatalf("lock: %v", err)
	}
	if resp, err := NewReleaseQuoteLogic(ctx, svcCtx).ReleaseQuote(&marketing.ReleaseQuoteReq{
		RequestId: requestID, QuoteToken: checkout.QuoteToken,
	}); err != nil || resp.GetStatus() != "RELEASED" {
		t.Fatalf("release quote: resp=%+v err=%v", resp, err)
	}
	state, version, events := loadQuoteKernel(t, db, requestID)
	if state != quoteStatusReleased || version != 2 || events != 2 {
		t.Fatalf("unexpected released quote kernel state=%d version=%d events=%d", state, version, events)
	}
	// 同一 request_id 重新报价会把 RELEASED 报价重置为 OPEN。
	if _, err := NewQuoteCheckoutLogic(ctx, svcCtx).QuoteCheckout(&marketing.QuoteCheckoutReq{
		RequestId: requestID, UserId: 1002, BoxId: 1000001, GrossFen: 2000,
	}); err != nil {
		t.Fatalf("recheckout: %v", err)
	}
	state, version, events = loadQuoteKernel(t, db, requestID)
	if state != quoteStatusOpen || version != 3 || events != 3 {
		t.Fatalf("unexpected reopened quote kernel state=%d version=%d events=%d", state, version, events)
	}
}
