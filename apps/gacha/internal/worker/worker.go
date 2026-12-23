package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"lucky/apps/assets/assets"
	"lucky/apps/gacha/internal/match"
	"lucky/apps/gacha/internal/store"
	"lucky/apps/gacha/internal/svc"
	marketingclient "lucky/apps/marketing/marketingClient"
	"lucky/pkg/utils/gamekit"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
)

const (
	// 发奖事件类型。
	eventPrizeGrant         = "prize.grant"          // 吉祥赏发奖
	eventInfinitePrizeGrant = "infinite.prize.grant" // 无限赏发奖

	// 单批最多认领的 outbox 条数。
	batchSize = 20
	// 业务消费最大重试次数，达到后进入死信。
	maxAttempts = 5
	// 已完成的 outbox 事件保留 30 天。
	outboxRetention = 30 * 24 * time.Hour
	// 会话迁移历史保留 180 天，供后台审计和排障。
	transitionRetention = 180 * 24 * time.Hour
	// outbox 清理任务执行间隔。
	outboxCleanupInterval = 6 * time.Hour
)

// Start 启动奖品履约 worker。
//
// 发奖 outbox 统一走 Kafka：Outbox Dispatcher -> gacha.outbox -> Consumer Group。
func Start(svcCtx *svc.ServiceContext) {
	if err := startKafka(svcCtx); err != nil {
		logx.Errorf("start kafka outbox worker: %v", err)
		panic(err)
	}
	go expireLoop(svcCtx)
	go expireOrderLoop(svcCtx)
	go expireMatchLoop(svcCtx)
	go cleanupLoop(svcCtx)
}

// expireMatchLoop 自动跳过长时间未操作的对对碰会话。
func expireMatchLoop(svcCtx *svc.ServiceContext) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for {
		n, err := match.NewServer(svcCtx.DB).ExpireStaleSessions(context.Background(), 24*60, 200)
		if err != nil {
			logx.Errorf("expire stale match sessions: %v", err)
		} else if n > 0 {
			logx.Infof("expired %d stale match sessions", n)
		}
		<-ticker.C
	}
}

// expireOrderLoop 释放超时未支付的吉祥赏预占订单，避免桶容量被永久占用。
func expireOrderLoop(svcCtx *svc.ServiceContext) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		ctx := context.Background()
		rows, err := svcCtx.Store.ListExpiredReservedOrders(ctx, 200)
		if err != nil {
			logx.Errorf("list expired reserved orders: %v", err)
		} else {
			expired := 0
			for _, row := range rows {
				tenantCtx := tenantctx.WithTenant(ctx, row.TenantID)
				ok, err := svcCtx.Store.ExpireReservedOrder(tenantCtx, row.RequestID)
				if err != nil {
					logx.Errorf("expire reserved order %s: %v", row.RequestID, err)
					continue
				}
				if ok {
					expired++
				}
			}
			if expired > 0 {
				logx.Infof("expired %d reserved gashapon orders", expired)
			}
		}
		<-ticker.C
	}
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
		transitions, err := gamekit.NewSessionStore(svcCtx.DB).
			CleanupTransitions(ctx, time.Now().Add(-transitionRetention), 1000, 50)
		if err != nil {
			logx.Errorf("cleanup game session transitions: %v", err)
			return
		}
		if transitions > 0 {
			logx.Infof("cleaned %d expired game session transitions", transitions)
		}
	}
	run()
	ticker := time.NewTicker(outboxCleanupInterval)
	defer ticker.Stop()
	for range ticker.C {
		run()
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

// grantPlayCoupon 调用营销服务发放玩法券。
// requestID 必须在同一笔奖励上保持稳定，营销服务按 coupon_no="uc_"+requestID 幂等。
func grantPlayCoupon(svcCtx *svc.ServiceContext, tenantID int64, requestID string, userID int64, templateNo string) error {
	if templateNo == "" {
		return fmt.Errorf("coupon template is required")
	}
	ctx := tenantctx.Outgoing(context.Background(), tenantID)
	_, err := svcCtx.Marketing.GrantPlayCoupon(ctx, &marketingclient.GrantPlayCouponReq{
		RequestId:  requestID,
		UserId:     userID,
		TemplateNo: templateNo,
	})
	return err
}

// 吉祥赏的发奖函数
func fulfill(svcCtx *svc.ServiceContext, tenantID int64, award *store.Award) error {
	if award.RequestID == "" || award.Unit <= 0 {
		return fmt.Errorf("invalid award")
	}
	var walletKind assets.WalletKind
	var amount int64
	switch award.PrizeKind {
	case store.PrizeKindNone:
		// 谢谢参与，无履约动作。
		return nil
	case store.PrizeKindCash:
		walletKind, amount = assets.WalletKind_WALLET_KIND_CASH, award.CashFen
	case store.PrizeKindPoints:
		walletKind, amount = assets.WalletKind_WALLET_KIND_POINTS, award.PointsAmount
	case store.PrizeKindCoupon:
		return grantPlayCoupon(svcCtx, tenantID, fmt.Sprintf("gashapon:%s:%d", award.RequestID, award.Unit), award.UserID, award.CouponTemplateNo)
	case store.PrizeKindGoods:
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

// 无限赏 发奖函数
func fulfillInfinite(svcCtx *svc.ServiceContext, tenantID int64, award *infiniteGrant) error {
	if award.RequestID == "" || award.Unit <= 0 {
		return fmt.Errorf("invalid infinite award")
	}
	switch award.PrizeKind {
	case store.PrizeKindNone:
		return nil
	case store.PrizeKindCash, store.PrizeKindPoints:
		walletKind := assets.WalletKind_WALLET_KIND_CASH
		amount := award.CashFen
		if award.PrizeKind == store.PrizeKindPoints {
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
	case store.PrizeKindCoupon:
		return grantPlayCoupon(svcCtx, tenantID,
			fmt.Sprintf("infinite:%s:%d", award.RequestID, award.Unit),
			award.UserID, award.CouponTemplateNo)
	case store.PrizeKindGoods:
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
	case store.PrizeKindBox:
		// 宝箱已在 draw 事务内写入吉仓。
		return nil
	default:
		return fmt.Errorf("unknown infinite prize kind %d", award.PrizeKind)
	}
}
