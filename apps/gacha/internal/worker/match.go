package worker

import (
	"context"
	"fmt"

	"lucky/apps/assets/assets"
	"lucky/apps/gacha/internal/store"
	"lucky/apps/gacha/internal/svc"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

const (
	matchEventPrizeGrant = "match.prize.grant"
	matchBatchSize       = 20
	matchMaxAttempts     = 5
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

func tickMatch(svcCtx *svc.ServiceContext) {
	ctx := context.Background()
	var tenantIDs []int64
	if err := svcCtx.DB.WithContext(ctx).Raw(`SELECT DISTINCT tenant_id FROM match_outbox_events
		WHERE event_type=?
		  AND (
			(status=0 AND next_at<=NOW())
			OR (status=1 AND updated_at < DATE_SUB(NOW(), INTERVAL 5 MINUTE))
		  )`, matchEventPrizeGrant).Scan(&tenantIDs).Error; err != nil {
		logx.Errorf("match outbox tenants: %v", err)
		return
	}
	for _, tenantID := range tenantIDs {
		events := claimMatchOutbox(svcCtx, tenantID)
		for i := range events {
			if err := processMatchEvent(svcCtx, tenantID, &events[i], dbMatchOps(svcCtx.Store)); err != nil {
				logx.Errorf("process match outbox id=%d: %v", events[i].ID, err)
			}
		}
	}
}

func claimMatchOutbox(svcCtx *svc.ServiceContext, tenantID int64) []matchOutboxEvent {
	ctx := context.Background()
	var events []matchOutboxEvent
	err := svcCtx.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// processing 超时回收：与另外两种玩法保持一致。
		if err := tx.Exec(`UPDATE match_outbox_events
			SET status = 0, next_at = NOW()
			WHERE tenant_id = ? AND event_type = ? AND status = 1
			  AND updated_at < DATE_SUB(NOW(), INTERVAL 5 MINUTE)`, tenantID, matchEventPrizeGrant).Error; err != nil {
			return err
		}
		rows, err := tx.Raw(`SELECT id, tenant_id, aggregate_id, event_type, payload, attempts
			FROM match_outbox_events
			WHERE tenant_id=? AND status=0 AND event_type=? AND next_at<=NOW()
			ORDER BY id LIMIT ? FOR UPDATE SKIP LOCKED`, tenantID, matchEventPrizeGrant, matchBatchSize).Rows()
		if err != nil {
			return err
		}
		for rows.Next() {
			var event matchOutboxEvent
			if err := rows.Scan(&event.ID, &event.TenantID, &event.AggregateID, &event.EventType, &event.Payload, &event.Attempts); err != nil {
				rows.Close()
				return err
			}
			events = append(events, event)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		if len(events) == 0 {
			return nil
		}
		ids := make([]int64, 0, len(events))
		for _, event := range events {
			ids = append(ids, event.ID)
		}
		return tx.Exec(`UPDATE match_outbox_events
			SET status=1, attempts=attempts+1, updated_at=NOW()
			WHERE tenant_id=? AND id IN ?`, tenantID, ids).Error
	})
	if err != nil {
		logx.Errorf("claim match outbox tenant=%d: %v", tenantID, err)
		return nil
	}
	return events
}

func processMatchEvent(svcCtx *svc.ServiceContext, tenantID int64, event *matchOutboxEvent, ops outboxOps) error {
	ctx := context.Background()
	var awards []matchAward
	if err := svcCtx.DB.WithContext(ctx).Raw(`SELECT a.id, a.request_id, a.user_id, a.pool_id, a.prize_index, a.prize_kind,
		a.cash_fen, a.points_amount, a.coupon_template_no, a.sku_id, COALESCE(p.name, '') AS name,
		COALESCE(p.image_url, '') AS image_url
		FROM match_awards a
		LEFT JOIN match_prizes p ON p.tenant_id=a.tenant_id AND p.pool_id=a.pool_id AND p.prize_index=a.prize_index
		WHERE a.tenant_id=? AND a.request_id=? AND a.grant_status=0`, tenantID, event.AggregateID).
		Scan(&awards).Error; err != nil {
		final := event.Attempts+1 >= matchMaxAttempts
		logx.Errorf("match load awards request=%s: %v (final=%v)", event.AggregateID, err, final)
		reason := "load match awards: " + err.Error()
		ops.deadLetterIfFinal(ctx, final, reason)
		return ops.retry(ctx, tenantID, event.ID, event.Attempts, reason, final)
	}
	for i := range awards {
		if err := fulfillMatchAward(svcCtx, tenantID, &awards[i]); err != nil {
			final := event.Attempts+1 >= matchMaxAttempts
			logx.Errorf("match fulfill request=%s: %v (final=%v)", event.AggregateID, err, final)
			ops.deadLetterIfFinal(ctx, final, err.Error())
			return ops.retry(ctx, tenantID, event.ID, event.Attempts, err.Error(), final)
		}
		if err := svcCtx.DB.WithContext(ctx).Exec(`UPDATE match_awards SET grant_status=1, granted_at=NOW()
			WHERE tenant_id=? AND id=?`, tenantID, awards[i].ID).Error; err != nil {
			final := event.Attempts+1 >= matchMaxAttempts
			logx.Errorf("mark match award request=%s: %v (final=%v)", event.AggregateID, err, final)
			reason := "mark match award: " + err.Error()
			ops.deadLetterIfFinal(ctx, final, reason)
			return ops.retry(ctx, tenantID, event.ID, event.Attempts, reason, final)
		}
	}
	if err := svcCtx.DB.WithContext(ctx).Exec(`UPDATE match_settlements SET status=1, updated_at=NOW()
		WHERE tenant_id=? AND session_id=(SELECT id FROM match_sessions WHERE tenant_id=? AND request_id=? LIMIT 1)`,
		tenantID, tenantID, event.AggregateID).Error; err != nil {
		final := event.Attempts+1 >= matchMaxAttempts
		reason := "mark match settlement: " + err.Error()
		logx.Errorf("mark match settlement request=%s: %v (final=%v)", event.AggregateID, err, final)
		ops.deadLetterIfFinal(ctx, final, reason)
		return ops.retry(ctx, tenantID, event.ID, event.Attempts, reason, final)
	}
	return ops.complete(ctx, tenantID, event.ID)
}

func fulfillMatchAward(svcCtx *svc.ServiceContext, tenantID int64, award *matchAward) error {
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
			RequestId:  fmt.Sprintf("match-grant:%s:%d", award.RequestID, award.PrizeIndex),
			UserId:     award.UserID,
			WalletKind: walletKind,
			AmountFen:  amount,
			BizType:    "match_prize",
			BizId:      award.RequestID,
			Remark:     award.Name,
		})
		return err
	case 3:
		return fmt.Errorf("coupon grant not implemented: template=%s", award.CouponTemplateNo)
	case 4:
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
