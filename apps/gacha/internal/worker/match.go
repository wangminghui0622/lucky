package worker

import (
	"context"
	"fmt"

	"lucky/apps/assets/assets"
	"lucky/apps/gacha/internal/store"
	"lucky/apps/gacha/internal/svc"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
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
		WHERE status=0 AND event_type=?`, matchEventPrizeGrant).Scan(&tenantIDs).Error; err != nil {
		logx.Errorf("match outbox tenants: %v", err)
		return
	}
	for _, tenantID := range tenantIDs {
		events := claimMatchOutbox(svcCtx, tenantID)
		for i := range events {
			processMatchEvent(svcCtx, tenantID, &events[i])
		}
	}
}

func claimMatchOutbox(svcCtx *svc.ServiceContext, tenantID int64) []matchOutboxEvent {
	ctx := context.Background()
	var events []matchOutboxEvent
	rows, err := svcCtx.DB.WithContext(ctx).Raw(`SELECT id, tenant_id, aggregate_id, event_type, payload, attempts
		FROM match_outbox_events
		WHERE tenant_id=? AND status=0 AND event_type=? AND next_at<=NOW()
		ORDER BY id LIMIT ?`, tenantID, matchEventPrizeGrant, matchBatchSize).Rows()
	if err != nil {
		logx.Errorf("claim match outbox tenant=%d: %v", tenantID, err)
		return nil
	}
	defer rows.Close()
	for rows.Next() {
		var event matchOutboxEvent
		if err := rows.Scan(&event.ID, &event.TenantID, &event.AggregateID, &event.EventType, &event.Payload, &event.Attempts); err != nil {
			logx.Errorf("scan match outbox: %v", err)
			continue
		}
		events = append(events, event)
	}
	if len(events) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(events))
	for _, event := range events {
		ids = append(ids, event.ID)
	}
	if err := svcCtx.DB.WithContext(ctx).Exec(`UPDATE match_outbox_events SET status=1, updated_at=NOW()
		WHERE tenant_id=? AND id IN ?`, tenantID, ids).Error; err != nil {
		logx.Errorf("mark match outbox processing: %v", err)
		return nil
	}
	return events
}

func processMatchEvent(svcCtx *svc.ServiceContext, tenantID int64, event *matchOutboxEvent) {
	ctx := context.Background()
	var awards []matchAward
	if err := svcCtx.DB.WithContext(ctx).Raw(`SELECT a.id, a.request_id, a.user_id, a.pool_id, a.prize_index, a.prize_kind,
		a.cash_fen, a.points_amount, a.coupon_template_no, a.sku_id, COALESCE(p.name, '') AS name,
		COALESCE(p.image_url, '') AS image_url
		FROM match_awards a
		LEFT JOIN match_prizes p ON p.tenant_id=a.tenant_id AND p.pool_id=a.pool_id AND p.prize_index=a.prize_index
		WHERE a.tenant_id=? AND a.request_id=? AND a.grant_status=0`, tenantID, event.AggregateID).
		Scan(&awards).Error; err != nil {
		retryMatchEvent(svcCtx, tenantID, event, "load match awards: "+err.Error())
		return
	}
	for i := range awards {
		if err := fulfillMatchAward(svcCtx, tenantID, &awards[i]); err != nil {
			retryMatchEvent(svcCtx, tenantID, event, err.Error())
			return
		}
		if err := svcCtx.DB.WithContext(ctx).Exec(`UPDATE match_awards SET grant_status=1, granted_at=NOW()
			WHERE tenant_id=? AND id=?`, tenantID, awards[i].ID).Error; err != nil {
			retryMatchEvent(svcCtx, tenantID, event, "mark match award: "+err.Error())
			return
		}
	}
	if err := svcCtx.DB.WithContext(ctx).Exec(`UPDATE match_outbox_events SET status=2, updated_at=NOW()
		WHERE tenant_id=? AND id=?`, tenantID, event.ID).Error; err != nil {
		logx.Errorf("complete match outbox id=%d: %v", event.ID, err)
	}
	if err := svcCtx.DB.WithContext(ctx).Exec(`UPDATE match_settlements SET status=1, updated_at=NOW()
		WHERE tenant_id=? AND session_id=(SELECT id FROM match_sessions WHERE tenant_id=? AND request_id=? LIMIT 1)`,
		tenantID, tenantID, event.AggregateID).Error; err != nil {
		logx.Errorf("mark match settlement request=%s: %v", event.AggregateID, err)
	}
}

func retryMatchEvent(svcCtx *svc.ServiceContext, tenantID int64, event *matchOutboxEvent, reason string) {
	final := event.Attempts+1 >= matchMaxAttempts
	status := 0
	if final {
		status = 3
	}
	logx.Errorf("match fulfill request=%s: %v (final=%v)", event.AggregateID, reason, final)
	_ = svcCtx.DB.WithContext(context.Background()).Exec(`UPDATE match_outbox_events
		SET status=?, attempts=attempts+1, last_error=?, next_at=DATE_ADD(NOW(), INTERVAL 5 SECOND), updated_at=NOW()
		WHERE tenant_id=? AND id=?`, status, truncate(reason, 500), tenantID, event.ID).Error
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
