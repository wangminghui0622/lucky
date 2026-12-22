package worker

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"lucky/apps/assets/assets"
	"lucky/apps/assets/assetsClient"
	gachaclient "lucky/apps/gacha/gachaClient"
	"lucky/apps/marketing/marketingClient"
	"lucky/apps/trade/internal/store"
	"lucky/apps/trade/internal/svc"
	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/saga"
	"lucky/pkg/utils/tenantctx"

	"google.golang.org/grpc"
	"gorm.io/gorm/logger"
)

type fakeExpiryAssets struct {
	assetsClient.Assets
	released []string
	captured []string
	refunds  []*assetsClient.RefundRequest
}

func (f *fakeExpiryAssets) ReleaseHold(_ context.Context, in *assetsClient.ReleaseHoldRequest, _ ...grpc.CallOption) (*assetsClient.ReleaseHoldResponse, error) {
	f.released = append(f.released, in.GetRequestId())
	return &assetsClient.ReleaseHoldResponse{}, nil
}

func (f *fakeExpiryAssets) CaptureHold(_ context.Context, in *assetsClient.CaptureHoldRequest, _ ...grpc.CallOption) (*assetsClient.CaptureHoldResponse, error) {
	f.captured = append(f.captured, in.GetRequestId())
	return &assetsClient.CaptureHoldResponse{}, nil
}

func (f *fakeExpiryAssets) Refund(_ context.Context, in *assetsClient.RefundRequest, _ ...grpc.CallOption) (*assetsClient.RefundResponse, error) {
	f.refunds = append(f.refunds, in)
	return &assetsClient.RefundResponse{Refund: &assetsClient.RefundOrder{
		RequestId: in.GetRequestId(), PaymentId: in.GetPaymentId(), AmountFen: in.GetAmountFen(),
		Status: assets.RefundStatus_REFUND_STATUS_SUCCEEDED,
	}}, nil
}

type fakeExpiryMarketing struct {
	marketingClient.Marketing
	released  []string
	committed []string
}

func (f *fakeExpiryMarketing) ReleaseQuote(_ context.Context, in *marketingClient.ReleaseQuoteReq, _ ...grpc.CallOption) (*marketingClient.ReleaseQuoteResp, error) {
	f.released = append(f.released, in.GetRequestId())
	return &marketingClient.ReleaseQuoteResp{}, nil
}

func (f *fakeExpiryMarketing) CommitQuote(_ context.Context, in *marketingClient.CommitQuoteReq, _ ...grpc.CallOption) (*marketingClient.CommitQuoteResp, error) {
	f.committed = append(f.committed, in.GetQuoteToken())
	return &marketingClient.CommitQuoteResp{}, nil
}

type fakeExpiryGacha struct {
	gachaclient.GachaWithInfinite
	released []string
}

func (f *fakeExpiryGacha) Release(_ context.Context, in *gachaclient.ReleaseRequest, _ ...grpc.CallOption) (*gachaclient.ReleaseResponse, error) {
	f.released = append(f.released, in.GetRequestId())
	return &gachaclient.ReleaseResponse{}, nil
}

func TestExpireExternalOrderUsesSaga(t *testing.T) {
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
	assets := &fakeExpiryAssets{}
	marketing := &fakeExpiryMarketing{}
	gacha := &fakeExpiryGacha{}
	svcCtx := &svc.ServiceContext{
		DB: db, Store: store.New(db),
		Assets: assets, Marketing: marketing, Gacha: gacha,
	}
	ctx := tenantctx.WithTenant(context.Background(), 1)
	requestID := fmt.Sprintf("trade-saga-expire-%d", time.Now().UnixNano())
	t.Cleanup(func() {
		_ = db.Exec(`DELETE FROM saga_instances WHERE tenant_id=? AND saga_type=? AND saga_key=?`, 1, sagaTypeExternalExpiry, requestID).Error
		_ = db.Exec(`DELETE FROM kernel_aggregate_events WHERE tenant_id=? AND aggregate_key=?`, 1, requestID).Error
		_ = db.Exec(`DELETE FROM kernel_aggregates WHERE tenant_id=? AND aggregate_key=?`, 1, requestID).Error
		_ = db.Where("tenant_id = ? AND request_id = ?", 1, requestID).Delete(&store.OrderStateLog{}).Error
		_ = db.Where("tenant_id = ? AND request_id = ?", 1, requestID).Delete(&store.Order{}).Error
	})
	order, err := svcCtx.Store.Create(ctx, requestID, "key-exp", "hash-exp", 1001, 1000001, store.ModeGashapon, 1,
		100, 2, 0, false, "{}", "{}", strings.Repeat("e", 64), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	if err := svcCtx.Store.SaveQuote(ctx, requestID, store.QuoteContext{QuoteToken: "quote-exp"}); err != nil {
		t.Fatalf("save quote: %v", err)
	}
	order, err = svcCtx.Store.Get(ctx, requestID)
	if err != nil {
		t.Fatalf("reload order: %v", err)
	}
	expireExternalOrder(ctx, svcCtx, order, newExpirySagaRunner(svcCtx))

	got, err := svcCtx.Store.Get(ctx, requestID)
	if err != nil {
		t.Fatalf("load order: %v", err)
	}
	if got.OrderStatus != store.OrderStatusExpired {
		t.Fatalf("order status = %d, want expired(%d)", got.OrderStatus, store.OrderStatusExpired)
	}
	if len(assets.released) != 2 || len(marketing.released) != 1 || len(gacha.released) != 1 {
		t.Fatalf("unexpected releases assets=%v marketing=%v gacha=%v", assets.released, marketing.released, gacha.released)
	}
	var inst saga.Instance
	if err := db.Where("tenant_id=? AND saga_type=? AND saga_key=?", 1, sagaTypeExternalExpiry, requestID).First(&inst).Error; err != nil {
		t.Fatalf("load saga: %v", err)
	}
	if inst.State != saga.StateCompleted || inst.StepIndex != 4 {
		t.Fatalf("unexpected saga instance: %+v", inst)
	}
}
