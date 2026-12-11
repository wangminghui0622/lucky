package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"lucky/pkg/utils/kafka"
	"lucky/pkg/utils/tenantctx"

	"gorm.io/gorm"
)

type Store struct {
	db            *gorm.DB
	ticketBatches sync.Map
}

func New(db *gorm.DB) *Store {
	return &Store{db: db}
}

func (s *Store) DB() *gorm.DB {
	return s.db
}

func tenantID(ctx context.Context) (int64, error) {
	id, err := tenantctx.FromContext(ctx)
	if err != nil || id <= 0 {
		return 0, ErrUnauthenticated
	}
	return id, nil
}

func requestHash(userID, poolID int64, count, method int32) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d:%d:%d:%d", userID, poolID, count, method)))
	return hex.EncodeToString(sum[:])
}

func (s *Store) remainingTickets(ctx context.Context, tx *gorm.DB, tenantID, poolID int64) (int64, error) {
	var n int64
	err := tx.WithContext(ctx).
		Raw("SELECT COALESCE(SUM(remaining),0) FROM gashapon_buckets WHERE tenant_id = ? AND pool_id = ?", tenantID, poolID).
		Scan(&n).Error
	return n, err
}

func (s *Store) loadPool(ctx context.Context, tx *gorm.DB, tenantID, poolID int64, forUpdate bool) (*Pool, error) {
	q := `SELECT id, name, status, total_tickets, price_fen, bucket_count, ticket_next, config_json, version,
		published_at, created_at, updated_at
		FROM gashapon_pools WHERE tenant_id = ? AND id = ?`
	if forUpdate {
		q += " FOR UPDATE"
	}
	var p Pool
	res := tx.WithContext(ctx).Raw(q, tenantID, poolID).Scan(&p)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 || p.ID == 0 {
		return nil, ErrNotFound
	}
	return &p, nil
}

func (s *Store) loadPrizes(ctx context.Context, tx *gorm.DB, tenantID, poolID int64) ([]Prize, error) {
	var prizes []Prize
	err := tx.WithContext(ctx).Raw(`SELECT p.id, p.pool_id, p.prize_index, p.name, p.grade, p.weight,
		p.quantity,
		CASE WHEN p.special_kind <> 0 THEN p.remaining ELSE (
			SELECT COALESCE(SUM(c.remaining),0) FROM gashapon_prize_counters c
			WHERE c.tenant_id = p.tenant_id AND c.pool_id = p.pool_id
			  AND c.prize_index = p.prize_index
		) END AS remaining,
		p.prize_kind, p.cash_fen, p.points_amount,
		p.coupon_template_no, p.sku_id, p.image_url, p.special_kind, p.stage_order, p.target_value
		FROM gashapon_prizes p WHERE p.tenant_id = ? AND p.pool_id = ? ORDER BY p.prize_index`,
		tenantID, poolID).Scan(&prizes).Error
	return prizes, err
}

func (s *Store) loadOrder(ctx context.Context, tx *gorm.DB, tenantID int64, requestID string, forUpdate bool) (*Order, error) {
	// game_sessions.state 是状态事实源；gashapon_orders.status 仅作为历史兼容回退。
	q := `SELECT o.id, o.request_id, o.request_hash, o.pool_id, o.user_id, o.count, o.amount_fen,
		o.payment_method, COALESCE(gs.state, o.status) AS status, o.ticket_start, o.ticket_end, o.bucket_no,
		o.payment_id, o.engine_seed, o.expire_at, o.created_at, o.updated_at
		FROM gashapon_orders o
		LEFT JOIN game_sessions gs
		  ON gs.tenant_id=o.tenant_id AND gs.mode='gashapon' AND gs.request_id=o.request_id
		WHERE o.tenant_id = ? AND o.request_id = ?`
	if forUpdate {
		q += " FOR UPDATE"
	}
	var o Order
	res := tx.WithContext(ctx).Raw(q, tenantID, requestID).Scan(&o)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 || o.ID == 0 {
		return nil, ErrNotFound
	}
	return &o, nil
}

func (s *Store) loadAwards(ctx context.Context, tx *gorm.DB, tenantID int64, requestID string, userID int64) ([]Award, error) {
	q := `SELECT a.id, a.request_id, a.pool_id, a.user_id, a.prize_index, a.unit,
		p.name, p.grade, a.special_kind, a.prize_kind, a.cash_fen, a.points_amount,
		a.coupon_template_no, a.sku_id, p.image_url, a.grant_status, a.created_at
		FROM gashapon_awards a
		LEFT JOIN gashapon_prizes p
		  ON p.tenant_id = a.tenant_id AND p.pool_id = a.pool_id AND p.prize_index = a.prize_index
		WHERE a.tenant_id = ? AND a.request_id = ?`
	args := []any{tenantID, requestID}
	if userID > 0 {
		q += " AND a.user_id = ?"
		args = append(args, userID)
	}
	q += " ORDER BY a.unit"
	var awards []Award
	err := tx.WithContext(ctx).Raw(q, args...).Scan(&awards).Error
	return awards, err
}

func (s *Store) saveOutbox(ctx context.Context, tx *gorm.DB, tenantID int64, eventKey, aggregateID, eventType string, payload any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	res := tx.WithContext(ctx).Exec(`INSERT INTO gashapon_outbox_events
		(tenant_id, event_key, aggregate_id, event_type, payload, status, attempts, next_at, last_error, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, 0, NOW(), '', NOW(), NOW())
		ON DUPLICATE KEY UPDATE id=id`,
		tenantID, eventKey, aggregateID, eventType, string(b), kafka.OutboxStatusPending)
	return res.Error
}

func validatePrizes(prizes []PrizeInput, totalTickets int64) error {
	if len(prizes) == 0 {
		return fmt.Errorf("%w: at least one prize is required", ErrInvalid)
	}
	seen := make(map[int32]struct{}, len(prizes))
	stageSeen := make(map[int32]struct{})
	var regular int64
	for _, p := range prizes {
		if p.PrizeIndex <= 0 {
			return fmt.Errorf("%w: prize_index must be positive", ErrInvalid)
		}
		if _, ok := seen[p.PrizeIndex]; ok {
			return fmt.Errorf("%w: duplicate prize_index %d", ErrInvalid, p.PrizeIndex)
		}
		seen[p.PrizeIndex] = struct{}{}
		if strings.TrimSpace(p.Name) == "" {
			return fmt.Errorf("%w: prize name is required", ErrInvalid)
		}
		if p.Quantity < 0 || p.Weight < 0 {
			return fmt.Errorf("%w: prize quantity/weight must be >= 0", ErrInvalid)
		}
		if p.SpecialKind < 0 || p.SpecialKind > 3 {
			return fmt.Errorf("%w: invalid special_kind", ErrInvalid)
		}
		if p.SpecialKind > 0 {
			if p.Quantity <= 0 {
				return fmt.Errorf("%w: special prize quantity must be > 0", ErrInvalid)
			}
			// 只有 LUCKY 允许阶段序号，且阶段序号不能重复。
			if p.StageOrder > 0 {
				if p.SpecialKind != specialLucky {
					return fmt.Errorf("%w: only LUCKY prize accepts stage_order", ErrInvalid)
				}
				if _, ok := stageSeen[p.StageOrder]; ok {
					return fmt.Errorf("%w: duplicate gashapon stage_order %d", ErrInvalid, p.StageOrder)
				}
				stageSeen[p.StageOrder] = struct{}{}
			}
			continue
		}
		regular += int64(p.Quantity)
	}
	if regular != totalTickets {
		return fmt.Errorf("%w: regular prize quantity sum %d != total_tickets %d", ErrInvalid, regular, totalTickets)
	}
	return nil
}
