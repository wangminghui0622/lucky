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
	eventPrizeGrant = "prize.grant"
	batchSize       = 20
	maxAttempts     = 5
)

// Start 启动奖品履约 worker：消费 prize.grant 事件，
// 现金/积分通过 assets-rpc 幂等入账，券和实物保留失败状态等待后续履约系统接管。
func Start(svcCtx *svc.ServiceContext) {
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for range ticker.C {
			tick(svcCtx)
		}
	}()
}

func tick(svcCtx *svc.ServiceContext) {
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
			process(svcCtx, tenantID, &events[i])
		}
	}
}

func process(svcCtx *svc.ServiceContext, tenantID int64, event *store.OutboxEvent) {
	var award store.Award
	if err := json.Unmarshal([]byte(event.Payload), &award); err != nil {
		_ = svcCtx.Store.RetryOutbox(context.Background(), tenantID, event.ID, event.Attempts, "invalid payload: "+err.Error(), true)
		return
	}
	if err := fulfill(svcCtx, tenantID, &award); err != nil {
		final := event.Attempts >= maxAttempts
		logx.Errorf("fulfill request=%s unit=%d prize=%d: %v (final=%v)",
			award.RequestID, award.Unit, award.PrizeIndex, err, final)
		_ = svcCtx.Store.RetryOutbox(context.Background(), tenantID, event.ID, event.Attempts, err.Error(), final)
		return
	}
	if err := svcCtx.Store.MarkAwardGranted(context.Background(), tenantID, award.RequestID, award.Unit); err != nil {
		logx.Errorf("mark award granted request=%s unit=%d: %v", award.RequestID, award.Unit, err)
		return
	}
	if err := svcCtx.Store.CompleteOutbox(context.Background(), tenantID, event.ID); err != nil {
		logx.Errorf("complete outbox id=%d: %v", event.ID, err)
	}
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
		return fmt.Errorf("goods grant not implemented: sku=%d", award.SkuID)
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
