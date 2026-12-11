package worker

import (
	"context"
	"encoding/json"
	"fmt"

	"lucky/apps/assets/assets"
	"lucky/apps/gacha/internal/store"
	"lucky/apps/gacha/internal/svc"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
)

const (
	// 对对碰发奖事件类型。
	matchEventPrizeGrant = "match.prize.grant"
	// 对对碰冠军收益发放事件类型（历史兼容）。
	matchEventChampionPayout = "match.champion.payout"
	// 对对碰吉王收益发放事件类型。
	matchEventKingReward = "match.king.reward"
	// 对对碰发奖最大重试次数，达到后进入死信。
	matchMaxAttempts = 5

	// 奖品发放状态（match_awards.grant_status）。
	matchAwardPending int32 = 0 // 0 待发放
	matchAwardGranted int32 = 1 // 1 已发放
	matchAwardFailed  int32 = 2 // 2 发放失败

	// 结算状态（match_settlements.status）。
	matchSettlementGranted int32 = 1 // 1 已发放/无需发放
	matchSettlementFailed  int32 = 2 // 2 发奖最终失败
)

type matchOutboxEvent struct {
	ID          int64
	TenantID    int64
	AggregateID string
	EventType   string
	Payload     string
	Attempts    int32
}

type matchAward struct {
	ID               int64
	RequestID        string
	UserID           int64
	PoolID           int64
	PrizeIndex       int32
	PrizeKind        int32
	CashFen          int64
	PointsAmount     int64
	CouponTemplateNo string
	SkuID            int64
	Name             string
	ImageURL         string
}

type matchChampionPayout struct {
	PayoutID  int64  `json:"payoutId"`
	UserID    int64  `json:"userId"`
	AmountFen int64  `json:"amountFen"`
	Reason    string `json:"reason"`
}

type matchKingReward struct {
	ReignID           int64  `json:"reignId"`
	UserID            int64  `json:"userId"`
	Points            int64  `json:"points"`
	RewardCentiPoints int64  `json:"rewardCentiPoints"`
	Reason            string `json:"reason"`
}

func processMatchEvent(svcCtx *svc.ServiceContext, tenantID int64, event *matchOutboxEvent, ops outboxOps) error {
	if event.EventType == matchEventChampionPayout {
		return processMatchChampionPayout(svcCtx, tenantID, event, ops)
	}
	if event.EventType == matchEventKingReward {
		return processMatchKingReward(svcCtx, tenantID, event, ops)
	}
	ctx := context.Background()
	failFinal := func() {
		if err := markMatchSettlementFailed(ctx, svcCtx, tenantID, event.AggregateID); err != nil {
			logx.Errorf("mark match settlement failed request=%s: %v", event.AggregateID, err)
		}
	}
	var awards []matchAward
	if err := svcCtx.DB.WithContext(ctx).Raw(`SELECT a.id, a.request_id, a.user_id, a.pool_id, a.prize_index, a.prize_kind,
		a.cash_fen, a.points_amount, a.coupon_template_no, a.sku_id, COALESCE(p.name, '') AS name,
		COALESCE(p.image_url, '') AS image_url
		FROM match_awards a
		LEFT JOIN match_prizes p ON p.tenant_id=a.tenant_id AND p.pool_id=a.pool_id AND p.prize_index=a.prize_index
		WHERE a.tenant_id=? AND a.request_id=? AND a.grant_status=?`, tenantID, event.AggregateID, matchAwardPending).
		Scan(&awards).Error; err != nil {
		final := event.Attempts+1 >= matchMaxAttempts
		logx.Errorf("match load awards request=%s: %v (final=%v)", event.AggregateID, err, final)
		reason := "load match awards: " + err.Error()
		if final {
			failFinal()
		}
		ops.deadLetterIfFinal(ctx, final, reason)
		return ops.retry(ctx, tenantID, event.ID, event.Attempts, reason, final)
	}
	for i := range awards {
		if err := fulfillMatchAward(svcCtx, tenantID, &awards[i]); err != nil {
			final := event.Attempts+1 >= matchMaxAttempts
			logx.Errorf("match fulfill request=%s: %v (final=%v)", event.AggregateID, err, final)
			if final {
				failFinal()
			}
			ops.deadLetterIfFinal(ctx, final, err.Error())
			return ops.retry(ctx, tenantID, event.ID, event.Attempts, err.Error(), final)
		}
		if err := svcCtx.DB.WithContext(ctx).Exec(`UPDATE match_awards SET grant_status=?, granted_at=NOW()
			WHERE tenant_id=? AND id=?`, matchAwardGranted, tenantID, awards[i].ID).Error; err != nil {
			final := event.Attempts+1 >= matchMaxAttempts
			logx.Errorf("mark match award request=%s: %v (final=%v)", event.AggregateID, err, final)
			reason := "mark match award: " + err.Error()
			if final {
				failFinal()
			}
			ops.deadLetterIfFinal(ctx, final, reason)
			return ops.retry(ctx, tenantID, event.ID, event.Attempts, reason, final)
		}
	}
	if err := svcCtx.DB.WithContext(ctx).Exec(`UPDATE match_settlements SET status=?, updated_at=NOW()
		WHERE tenant_id=? AND session_id=(SELECT id FROM match_sessions WHERE tenant_id=? AND request_id=? LIMIT 1)`,
		matchSettlementGranted, tenantID, tenantID, event.AggregateID).Error; err != nil {
		final := event.Attempts+1 >= matchMaxAttempts
		reason := "mark match settlement: " + err.Error()
		logx.Errorf("mark match settlement request=%s: %v (final=%v)", event.AggregateID, err, final)
		if final {
			failFinal()
		}
		ops.deadLetterIfFinal(ctx, final, reason)
		return ops.retry(ctx, tenantID, event.ID, event.Attempts, reason, final)
	}
	return ops.complete(ctx, tenantID, event.ID)
}

// processMatchChampionPayout 发放旧冠军模型的历史待结算收益；
// 新吉王收益使用 match.king.reward / processMatchKingReward。
func processMatchChampionPayout(svcCtx *svc.ServiceContext, tenantID int64, event *matchOutboxEvent, ops outboxOps) error {
	var payout matchChampionPayout
	if err := json.Unmarshal([]byte(event.Payload), &payout); err != nil {
		final := event.Attempts+1 >= matchMaxAttempts
		reason := "invalid champion payout payload: " + err.Error()
		ops.deadLetterIfFinal(context.Background(), final, reason)
		return ops.retry(context.Background(), tenantID, event.ID, event.Attempts, reason, final)
	}
	ctx := tenantctx.Outgoing(context.Background(), tenantID)
	_, err := svcCtx.Assets.Credit(ctx, &assets.CreditRequest{
		RequestId:  fmt.Sprintf("match-champion:%d", payout.PayoutID),
		UserId:     payout.UserID,
		WalletKind: assets.WalletKind_WALLET_KIND_CASH,
		AmountFen:  payout.AmountFen,
		BizType:    "match_champion",
		BizId:      fmt.Sprintf("%d", payout.PayoutID),
		Remark:     payout.Reason,
	})
	if err != nil {
		final := event.Attempts+1 >= matchMaxAttempts
		if final {
			_ = svcCtx.DB.WithContext(ctx).Exec(`UPDATE match_champion_payouts SET status=2, updated_at=NOW()
				WHERE tenant_id=? AND id=? AND status=0`, tenantID, payout.PayoutID).Error
		}
		ops.deadLetterIfFinal(ctx, final, err.Error())
		return ops.retry(ctx, tenantID, event.ID, event.Attempts, err.Error(), final)
	}
	if err := svcCtx.DB.WithContext(ctx).Exec(`UPDATE match_champion_payouts SET status=1, updated_at=NOW()
		WHERE tenant_id=? AND id=? AND status=0`, tenantID, payout.PayoutID).Error; err != nil {
		final := event.Attempts+1 >= matchMaxAttempts
		ops.deadLetterIfFinal(ctx, final, err.Error())
		return ops.retry(ctx, tenantID, event.ID, event.Attempts, err.Error(), final)
	}
	return ops.complete(ctx, tenantID, event.ID)
}

// processMatchKingReward 发放吉王任期收益到吉祥值钱包。
func processMatchKingReward(svcCtx *svc.ServiceContext, tenantID int64, event *matchOutboxEvent, ops outboxOps) error {
	var reward matchKingReward
	if err := json.Unmarshal([]byte(event.Payload), &reward); err != nil {
		final := event.Attempts+1 >= matchMaxAttempts
		reason := "invalid king reward payload: " + err.Error()
		ops.deadLetterIfFinal(context.Background(), final, reason)
		return ops.retry(context.Background(), tenantID, event.ID, event.Attempts, reason, final)
	}
	ctx := tenantctx.Outgoing(context.Background(), tenantID)
	if reward.Points > 0 {
		_, err := svcCtx.Assets.Credit(ctx, &assets.CreditRequest{
			RequestId:  fmt.Sprintf("match-king:%d", reward.ReignID),
			UserId:     reward.UserID,
			WalletKind: assets.WalletKind_WALLET_KIND_FORTUNE,
			AmountFen:  reward.Points,
			BizType:    "match_king",
			BizId:      fmt.Sprintf("%d", reward.ReignID),
			Remark:     "memory match king reward",
		})
		if err != nil {
			final := event.Attempts+1 >= matchMaxAttempts
			if final {
				_ = svcCtx.DB.WithContext(ctx).Exec(`UPDATE match_king_reigns SET reward_status=2, updated_at=NOW()
					WHERE tenant_id=? AND id=? AND reward_status=0`, tenantID, reward.ReignID).Error
			}
			ops.deadLetterIfFinal(ctx, final, err.Error())
			return ops.retry(ctx, tenantID, event.ID, event.Attempts, err.Error(), final)
		}
	}
	if err := svcCtx.DB.WithContext(ctx).Exec(`UPDATE match_king_reigns SET reward_status=1, updated_at=NOW()
		WHERE tenant_id=? AND id=? AND reward_status=0`, tenantID, reward.ReignID).Error; err != nil {
		final := event.Attempts+1 >= matchMaxAttempts
		ops.deadLetterIfFinal(ctx, final, err.Error())
		return ops.retry(ctx, tenantID, event.ID, event.Attempts, err.Error(), final)
	}
	return ops.complete(ctx, tenantID, event.ID)
}

// markMatchSettlementFailed 在业务重试达到上限后落最终失败态，
// 避免 outbox 已经是 FAILED，结算和奖品却一直停留在 CREATED/PENDING。
func markMatchSettlementFailed(ctx context.Context, svcCtx *svc.ServiceContext, tenantID int64, requestID string) error {
	if err := svcCtx.DB.WithContext(ctx).Exec(`UPDATE match_settlements SET status=?, updated_at=NOW()
		WHERE tenant_id=? AND session_id=(SELECT id FROM match_sessions WHERE tenant_id=? AND request_id=? LIMIT 1)`,
		matchSettlementFailed, tenantID, tenantID, requestID).Error; err != nil {
		return err
	}
	return svcCtx.DB.WithContext(ctx).Exec(`UPDATE match_awards SET grant_status=?
		WHERE tenant_id=? AND request_id=? AND grant_status=?`,
		matchAwardFailed, tenantID, requestID, matchAwardPending).Error
}

func fulfillMatchAward(svcCtx *svc.ServiceContext, tenantID int64, award *matchAward) error {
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
			RequestId:  fmt.Sprintf("match-grant:%s:%d", award.RequestID, award.PrizeIndex),
			UserId:     award.UserID,
			WalletKind: walletKind,
			AmountFen:  amount,
			BizType:    "match_prize",
			BizId:      award.RequestID,
			Remark:     award.Name,
		})
		return err
	case store.PrizeKindCoupon:
		return grantPlayCoupon(svcCtx, tenantID,
			fmt.Sprintf("match:%s:%d", award.RequestID, award.PrizeIndex),
			award.UserID, award.CouponTemplateNo)
	case store.PrizeKindGoods:
		ctx := tenantctx.WithTenant(context.Background(), tenantID)
		_, err := svcCtx.Store.AddWarehouseItem(ctx, store.AddWarehouseItemInput{
			SourceKey:       fmt.Sprintf("match:%s:%d", award.RequestID, award.PrizeIndex),
			UserID:          award.UserID,
			ItemType:        store.WarehouseItemGoods,
			SourceType:      "match",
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
		return fmt.Errorf("unknown match prize kind %d", award.PrizeKind)
	}
}

func truncate(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	return value[:limit]
}
