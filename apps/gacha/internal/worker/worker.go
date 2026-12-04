package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"lucky/apps/assets/assets"
	"lucky/apps/gacha/internal/store"
	"lucky/apps/gacha/internal/svc"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
)

const (
	eventPrizeGrant         = "prize.grant"
	eventInfinitePrizeGrant = "infinite.prize.grant"
	batchSize               = 20
	maxAttempts             = 5
	outboxRetention         = 30 * 24 * time.Hour
	outboxCleanupInterval   = 6 * time.Hour
)

// Start 启动奖品履约 worker。
//
// Kafka.Enabled=true 时使用 Kafka 作为 outbox 传输层；否则保留原来的 DB 轮询模式。
// 两种模式共用同一套履约、幂等和重试逻辑。
func Start(svcCtx *svc.ServiceContext) {
	if svcCtx.Config.Kafka.IsEnabled() {
		if err := startKafka(svcCtx); err != nil {
			logx.Errorf("start kafka outbox worker: %v", err)
			panic(err)
		}
		go expireLoop(svcCtx)
		go cleanupLoop(svcCtx)
		return
	}
	startDBWorker(svcCtx)
}

func startDBWorker(svcCtx *svc.ServiceContext) {
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for range ticker.C {
			tick(svcCtx)
		}
	}()
	go expireLoop(svcCtx)
	go cleanupLoop(svcCtx)
}

func expireLoop(svcCtx *svc.ServiceContext) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		if n, err := svcCtx.Store.ExpireWarehouseBoxes(context.Background(), 500); err != nil {
			logx.Errorf("expire warehouse boxes: %v", err)
		} else if n > 0 {
			logx.Infof("expired %d warehouse boxes", n)
		}
		<-ticker.C
	}
}

// cleanupLoop 定期删除超过保留期的 outbox 事件。启动后先跑一次，
// 之后每 6 小时清理一次；只删信息类和已终态的履约事件。
func cleanupLoop(svcCtx *svc.ServiceContext) {
	run := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		cutoff := time.Now().Add(-outboxRetention)
		n, err := svcCtx.Store.CleanupOutbox(ctx, cutoff, 1000, 50)
		if err != nil {
			logx.Errorf("cleanup outbox: %v", err)
			return
		}
		if n > 0 {
			logx.Infof("cleaned %d expired outbox events", n)
		}
	}
	run()
	ticker := time.NewTicker(outboxCleanupInterval)
	defer ticker.Stop()
	for range ticker.C {
		run()
	}
}

func tick(svcCtx *svc.ServiceContext) {
	tickGashapon(svcCtx)
	tickInfinite(svcCtx)
	tickMatch(svcCtx)
}

func tickGashapon(svcCtx *svc.ServiceContext) {
	ctx := context.Background()
	tenants, err := svcCtx.Store.OutboxTenants(ctx)
	if err != nil {
		logx.Errorf("outbox tenants: %v", err)
		return
	}
	for _, tenantID := range tenants {
		events, err := svcCtx.Store.ClaimOutbox(ctx, tenantID, eventPrizeGrant, batchSize)
		if err != nil {
			logx.Errorf("claim outbox tenant=%d: %v", tenantID, err)
			continue
		}
		for i := range events {
			if err := process(svcCtx, tenantID, &events[i], dbGashaponOps(svcCtx.Store)); err != nil {
				logx.Errorf("process outbox id=%d: %v", events[i].ID, err)
			}
		}
	}
}

func process(svcCtx *svc.ServiceContext, tenantID int64, event *store.OutboxEvent, ops outboxOps) error {
	var award store.Award
	if err := json.Unmarshal([]byte(event.Payload), &award); err != nil {
		reason := "invalid payload: " + err.Error()
		ops.deadLetterIfFinal(context.Background(), true, reason)
		return ops.retry(context.Background(), tenantID, event.ID, event.Attempts, reason, true)
	}
	if err := fulfill(svcCtx, tenantID, &award); err != nil {
		final := event.Attempts+1 >= maxAttempts
		logx.Errorf("fulfill request=%s unit=%d prize=%d: %v (final=%v)",
			award.RequestID, award.Unit, award.PrizeIndex, err, final)
		ops.deadLetterIfFinal(context.Background(), final, err.Error())
		return ops.retry(context.Background(), tenantID, event.ID, event.Attempts, err.Error(), final)
	}
	if err := svcCtx.Store.MarkAwardGranted(context.Background(), tenantID, award.RequestID, award.Unit); err != nil {
		return fmt.Errorf("mark award granted request=%s unit=%d: %w", award.RequestID, award.Unit, err)
	}
	return ops.complete(context.Background(), tenantID, event.ID)
}

func fulfill(svcCtx *svc.ServiceContext, tenantID int64, award *store.Award) error {
	if award.RequestID == "" || award.Unit <= 0 {
		return fmt.Errorf("invalid award")
	}
	var walletKind assets.WalletKind
	var amount int64
	switch award.PrizeKind {
	case 0:
		// 谢谢参与，无履约动作。
		return nil
	case 1:
		walletKind, amount = assets.WalletKind_WALLET_KIND_CASH, award.CashFen
	case 2:
		walletKind, amount = assets.WalletKind_WALLET_KIND_POINTS, award.PointsAmount
	case 3:
		return fmt.Errorf("coupon grant not implemented: template=%s", award.CouponTemplateNo)
	case 4:
		ctx := tenantctx.WithTenant(context.Background(), tenantID)
		_, err := svcCtx.Store.AddWarehouseItem(ctx, store.AddWarehouseItemInput{
			SourceKey:       fmt.Sprintf("gashapon:%s:%d", award.RequestID, award.Unit),
			UserID:          award.UserID,
			ItemType:        store.WarehouseItemGoods,
			SourceType:      "gashapon",
			SourceRequestID: award.RequestID,
			PoolID:          award.PoolID,
			PrizeIndex:      award.PrizeIndex,
			SkuID:           award.SkuID,
			Name:            award.Name,
			ImageURL:        award.ImageURL,
			Quantity:        1,
		})
		return err
	default:
		return fmt.Errorf("unknown prize kind %d", award.PrizeKind)
	}
	if amount <= 0 {
		return nil
	}
	ctx := tenantctx.Outgoing(context.Background(), tenantID)
	requestID := fmt.Sprintf("grant:%s:%d", award.RequestID, award.Unit)
	_, err := svcCtx.Assets.Credit(ctx, &assets.CreditRequest{
		RequestId:  requestID,
		UserId:     award.UserID,
		WalletKind: walletKind,
		AmountFen:  amount,
		BizType:    "gacha_prize",
		BizId:      award.RequestID,
		Remark:     award.Name,
	})
	return err
}

type infiniteGrant struct {
	RequestID        string
	PoolID           int64
	UserID           int64
	PrizeIndex       int32
	Unit             int32
	Name             string
	Grade            string
	PrizeKind        int32
	CashFen          int64
	PointsAmount     int64
	CouponTemplateNo string
	ImageURL         string
	SkuID            int64
	BoxTemplateID    int64
}

func tickInfinite(svcCtx *svc.ServiceContext) {
	ctx := context.Background()
	tenants, err := svcCtx.Store.InfiniteOutboxTenants(ctx)
	if err != nil {
		logx.Errorf("infinite outbox tenants: %v", err)
		return
	}
	for _, tenantID := range tenants {
		events, err := svcCtx.Store.ClaimInfiniteOutbox(ctx, tenantID, eventInfinitePrizeGrant, batchSize)
		if err != nil {
			logx.Errorf("claim infinite outbox tenant=%d: %v", tenantID, err)
			continue
		}
		for i := range events {
			if err := processInfinite(svcCtx, tenantID, &events[i], dbInfiniteOps(svcCtx.Store)); err != nil {
				logx.Errorf("process infinite outbox id=%d: %v", events[i].ID, err)
			}
		}
	}
}

func processInfinite(svcCtx *svc.ServiceContext, tenantID int64, event *store.InfiniteOutboxEvent, ops outboxOps) error {
	var award infiniteGrant
	if err := json.Unmarshal([]byte(event.Payload), &award); err != nil {
		reason := "invalid payload: " + err.Error()
		ops.deadLetterIfFinal(context.Background(), true, reason)
		return ops.retry(context.Background(), tenantID, event.ID, event.Attempts, reason, true)
	}
	if err := fulfillInfinite(svcCtx, tenantID, &award); err != nil {
		final := event.Attempts+1 >= maxAttempts
		logx.Errorf("infinite fulfill request=%s unit=%d prize=%d: %v (final=%v)",
			award.RequestID, award.Unit, award.PrizeIndex, err, final)
		ops.deadLetterIfFinal(context.Background(), final, err.Error())
		return ops.retry(context.Background(), tenantID, event.ID, event.Attempts, err.Error(), final)
	}
	if err := svcCtx.Store.MarkInfiniteAwardGranted(context.Background(), tenantID, award.RequestID, award.Unit); err != nil {
		return fmt.Errorf("mark infinite award granted request=%s unit=%d: %w", award.RequestID, award.Unit, err)
	}
	return ops.complete(context.Background(), tenantID, event.ID)
}

func fulfillInfinite(svcCtx *svc.ServiceContext, tenantID int64, award *infiniteGrant) error {
	if award.RequestID == "" || award.Unit <= 0 {
		return fmt.Errorf("invalid infinite award")
	}
	switch award.PrizeKind {
	case 0:
		return nil
	case 1, 2:
		walletKind := assets.WalletKind_WALLET_KIND_CASH
		amount := award.CashFen
		if award.PrizeKind == 2 {
			walletKind, amount = assets.WalletKind_WALLET_KIND_POINTS, award.PointsAmount
		}
		if amount <= 0 {
			return nil
		}
		ctx := tenantctx.Outgoing(context.Background(), tenantID)
		_, err := svcCtx.Assets.Credit(ctx, &assets.CreditRequest{
			RequestId:  fmt.Sprintf("infinite-grant:%s:%d", award.RequestID, award.Unit),
			UserId:     award.UserID,
			WalletKind: walletKind,
			AmountFen:  amount,
			BizType:    "infinite_prize",
			BizId:      award.RequestID,
			Remark:     award.Name,
		})
		return err
	case 3:
		return fmt.Errorf("coupon grant not implemented: template=%s", award.CouponTemplateNo)
	case 4:
		ctx := tenantctx.WithTenant(context.Background(), tenantID)
		_, err := svcCtx.Store.AddWarehouseItem(ctx, store.AddWarehouseItemInput{
			SourceKey:       fmt.Sprintf("infinite:%s:%d:%d", award.RequestID, award.PrizeIndex, award.Unit),
			UserID:          award.UserID,
			ItemType:        store.WarehouseItemGoods,
			SourceType:      "infinite",
			SourceRequestID: award.RequestID,
			PoolID:          award.PoolID,
			PrizeIndex:      award.PrizeIndex,
			SkuID:           award.SkuID,
			Name:            award.Name,
			ImageURL:        award.ImageURL,
			Quantity:        1,
		})
		return err
	case 5:
		// 宝箱已在 draw 事务内写入吉仓。
		return nil
	default:
		return fmt.Errorf("unknown infinite prize kind %d", award.PrizeKind)
	}
}
