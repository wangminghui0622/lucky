package store

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/fnv"
	"strings"
	"time"

	"gorm.io/gorm"
)

const (
	orderCreated  = 0
	orderReserved = 1
	orderPaying   = 2
	orderPaid     = 3
	orderDrawn    = 4
	orderGranted  = 5
	orderClosed   = 6
	orderExpired  = 7
	orderRefunded = 8
	orderFailed   = 9
)

func (s *Store) Reserve(ctx context.Context, in ReserveInput) (*Order, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	in.RequestID = strings.TrimSpace(in.RequestID)
	if in.RequestID == "" || len(in.RequestID) > 64 {
		return nil, fmt.Errorf("%w: request_id is required (1..64)", ErrInvalid)
	}
	if in.PoolID <= 0 || in.UserID <= 0 {
		return nil, fmt.Errorf("%w: pool_id and user_id are required", ErrInvalid)
	}
	if in.Count < 1 || in.Count > 100 {
		return nil, fmt.Errorf("%w: count must be 1..100", ErrInvalid)
	}
	if in.PaymentMethod < 1 || in.PaymentMethod > 4 {
		return nil, fmt.Errorf("%w: invalid payment_method", ErrInvalid)
	}
	if in.EngineSeed == "" {
		return nil, fmt.Errorf("%w: engine_seed is required", ErrInvalid)
	}
	if len(in.EngineSeed) != 64 {
		return nil, fmt.Errorf("%w: engine_seed must be 64 hex characters", ErrInvalid)
	}
	if _, err := hex.DecodeString(in.EngineSeed); err != nil {
		return nil, fmt.Errorf("%w: engine_seed must be 64 hex characters", ErrInvalid)
	}

	if existing, err := s.loadOrder(ctx, s.db, tenant, in.RequestID, false); err == nil {
		return s.checkExistingOrder(ctx, tenant, existing, in)
	} else if !errors.Is(err, ErrNotFound) {
		return nil, err
	}

	hash := requestHash(in.UserID, in.PoolID, in.Count, in.PaymentMethod)
	expireAt := in.ExpireAt
	if expireAt.IsZero() {
		expireAt = time.Now().Add(5 * time.Minute)
	}
	var out *Order
	pool, err := s.loadPool(ctx, s.db, tenant, in.PoolID, false)
	if err != nil {
		return nil, err
	}
	if pool.Status == poolSoldOut {
		return nil, ErrSoldOut
	}
	if pool.Status != poolLive {
		return nil, fmt.Errorf("%w: pool is not live", ErrConflict)
	}
	if pool.BucketCount <= 0 {
		return nil, fmt.Errorf("%w: invalid bucket_count", ErrInvalid)
	}
	start := bucketStart(pool.BucketCount, in.RequestID)
	// 每次尝试只锁一个桶：桶满就回滚重试下一个桶，避免事务持有多个桶行锁导致死锁/锁等待超时。
	for i := int32(0); i < pool.BucketCount; i++ {
		bucketNo := (start + i) % pool.BucketCount
		err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			p, err := s.loadPool(ctx, tx, tenant, in.PoolID, false)
			if err != nil {
				return err
			}
			if p.Status == poolSoldOut {
				return ErrSoldOut
			}
			if p.Status != poolLive {
				return fmt.Errorf("%w: pool is not live", ErrConflict)
			}
			if err := reserveBucketAt(ctx, tx, tenant, p.ID, bucketNo, in.Count); err != nil {
				return err
			}
			amount := p.PriceFen * int64(in.Count)
			order := Order{
				RequestID:     in.RequestID,
				RequestHash:   hash,
				PoolID:        in.PoolID,
				UserID:        in.UserID,
				Count:         in.Count,
				AmountFen:     amount,
				PaymentMethod: in.PaymentMethod,
				Status:        orderReserved,
				BucketNo:      bucketNo,
				EngineSeed:    in.EngineSeed,
				ExpireAt:      &expireAt,
			}
			if err := tx.Exec(`INSERT INTO gashapon_orders
			(tenant_id, request_id, request_hash, pool_id, user_id, count, amount_fen, payment_method,
			 status, ticket_start, ticket_end, bucket_no, payment_id, engine_seed, expire_at, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 0, 0, ?, '', ?, ?, NOW(), NOW())`,
				tenant, order.RequestID, order.RequestHash, order.PoolID, order.UserID, order.Count,
				order.AmountFen, order.PaymentMethod, order.Status, order.BucketNo, order.EngineSeed, expireAt).Error; err != nil {
				return err
			}
			if err := tx.Raw("SELECT LAST_INSERT_ID()").Scan(&order.ID).Error; err != nil {
				return err
			}
			out = &order
			return nil
		})
		if err == nil {
			break
		}
		if errors.Is(err, errBucketFull) {
			continue
		}
		// A concurrent request with the same idempotency key may have won the insert.
		if existing, e := s.loadOrder(ctx, s.db, tenant, in.RequestID, false); e == nil {
			return s.checkExistingOrder(ctx, tenant, existing, in)
		}
		return nil, err
	}
	if out == nil {
		return nil, ErrSoldOut
	}
	if full, err := s.GetOrder(ctx, out.RequestID, out.UserID); err == nil {
		return full, nil
	}
	out.RemainingTickets, _ = s.remainingTickets(ctx, s.db, tenant, out.PoolID)
	return out, nil
}

func (s *Store) checkExistingOrder(ctx context.Context, tenant int64, existing *Order, in ReserveInput) (*Order, error) {
	if existing.UserID != in.UserID || existing.PoolID != in.PoolID ||
		existing.Count != in.Count || existing.PaymentMethod != in.PaymentMethod ||
		(existing.EngineSeed != "" && in.EngineSeed != "" && existing.EngineSeed != in.EngineSeed) {
		return nil, fmt.Errorf("%w: request_id already used with different parameters", ErrConflict)
	}
	existing.RemainingTickets, _ = s.remainingTickets(ctx, s.db, tenant, existing.PoolID)
	existing.Awards, _ = s.loadAwards(ctx, s.db, tenant, existing.RequestID, existing.UserID)
	return existing, nil
}

var errBucketFull = errors.New("bucket full")

func bucketStart(bucketCount int32, requestID string) int32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(requestID))
	return int32(h.Sum32() % uint32(bucketCount))
}

func reserveBucketAt(ctx context.Context, tx *gorm.DB, tenant, poolID int64, bucketNo, count int32) error {
	res := tx.WithContext(ctx).Exec(`UPDATE gashapon_buckets
		SET remaining = remaining - ?
		WHERE tenant_id = ? AND pool_id = ? AND bucket_no = ? AND remaining >= ?`,
		count, tenant, poolID, bucketNo, count)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errBucketFull
	}
	return nil
}

func (s *Store) Release(ctx context.Context, requestID, reason string) (bool, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return false, err
	}
	requestID = strings.TrimSpace(requestID)
	if requestID == "" {
		return false, fmt.Errorf("%w: request_id is required", ErrInvalid)
	}
	released := false
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		order, err := s.loadOrder(ctx, tx, tenant, requestID, true)
		if err != nil {
			return err
		}
		switch order.Status {
		case orderDrawn, orderGranted:
			return fmt.Errorf("%w: order already drawn", ErrConflict)
		case orderClosed, orderExpired, orderFailed, orderRefunded:
			released = true
			return nil
		case orderCreated, orderReserved:
			// allowed
		default:
			return fmt.Errorf("%w: order status cannot be released", ErrConflict)
		}
		if order.BucketNo >= 0 {
			if err := tx.Exec(`UPDATE gashapon_buckets
				SET remaining = LEAST(remaining + ?, total)
				WHERE tenant_id = ? AND pool_id = ? AND bucket_no = ?`,
				order.Count, tenant, order.PoolID, order.BucketNo).Error; err != nil {
				return err
			}
		}
		if err := tx.Exec("UPDATE gashapon_orders SET status=?, updated_at=NOW() WHERE tenant_id=? AND id=?",
			orderClosed, tenant, order.ID).Error; err != nil {
			return err
		}
		released = true
		return nil
	})
	return released, err
}

func (s *Store) GetOrder(ctx context.Context, requestID string, userID int64) (*Order, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	order, err := s.loadOrder(ctx, s.db, tenant, requestID, false)
	if err != nil {
		return nil, err
	}
	if userID > 0 && order.UserID != userID {
		return nil, ErrForbidden
	}
	order.Awards, err = s.loadAwards(ctx, s.db, tenant, order.RequestID, order.UserID)
	if err != nil {
		return nil, err
	}
	order.RemainingTickets, _ = s.remainingTickets(ctx, s.db, tenant, order.PoolID)
	return order, nil
}

func (s *Store) ListRecords(ctx context.Context, userID, poolID int64, offset, limit int) ([]Order, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if userID <= 0 {
		return nil, fmt.Errorf("%w: user_id is required", ErrInvalid)
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	q := `SELECT id, request_id, request_hash, pool_id, user_id, count, amount_fen,
		payment_method, status, ticket_start, ticket_end, bucket_no, payment_id,
		expire_at, created_at, updated_at
		FROM gashapon_orders WHERE tenant_id = ? AND user_id = ? AND status IN (?, ?)`
	args := []any{tenant, userID, orderDrawn, orderGranted}
	if poolID > 0 {
		q += " AND pool_id = ?"
		args = append(args, poolID)
	}
	q += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	var orders []Order
	if err := s.db.WithContext(ctx).Raw(q, args...).Scan(&orders).Error; err != nil {
		return nil, err
	}
	if len(orders) == 0 {
		return orders, nil
	}

	ids := make([]string, 0, len(orders))
	poolIDs := make(map[int64]struct{})
	for i := range orders {
		ids = append(ids, orders[i].RequestID)
		poolIDs[orders[i].PoolID] = struct{}{}
	}
	awardsByRequest, err := s.loadAwardsForRequests(ctx, tenant, ids, userID)
	if err != nil {
		return nil, err
	}
	remainingByPool, err := s.remainingTicketsByPools(ctx, tenant, poolIDs)
	if err != nil {
		return nil, err
	}
	for i := range orders {
		orders[i].Awards = awardsByRequest[orders[i].RequestID]
		orders[i].RemainingTickets = remainingByPool[orders[i].PoolID]
	}
	return orders, nil
}

func (s *Store) loadAwardsForRequests(ctx context.Context, tenant int64, requestIDs []string, userID int64) (map[string][]Award, error) {
	out := make(map[string][]Award)
	if len(requestIDs) == 0 {
		return out, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(requestIDs)), ",")
	args := make([]any, 0, len(requestIDs)+2)
	args = append(args, tenant)
	for _, id := range requestIDs {
		args = append(args, id)
	}
	args = append(args, userID)
	q := fmt.Sprintf(`SELECT a.id, a.request_id, a.pool_id, a.user_id, a.prize_index, a.unit,
		p.name, p.grade, a.special_kind, a.prize_kind, a.cash_fen, a.points_amount,
		a.coupon_template_no, a.sku_id, a.grant_status, a.created_at
		FROM gashapon_awards a
		LEFT JOIN gashapon_prizes p
		  ON p.tenant_id = a.tenant_id AND p.pool_id = a.pool_id AND p.prize_index = a.prize_index
		WHERE a.tenant_id = ? AND a.request_id IN (%s) AND a.user_id = ? ORDER BY a.unit`, placeholders)
	var awards []Award
	if err := s.db.WithContext(ctx).Raw(q, args...).Scan(&awards).Error; err != nil {
		return nil, err
	}
	for _, a := range awards {
		out[a.RequestID] = append(out[a.RequestID], a)
	}
	return out, nil
}

func (s *Store) remainingTicketsByPools(ctx context.Context, tenant int64, poolIDs map[int64]struct{}) (map[int64]int64, error) {
	out := make(map[int64]int64, len(poolIDs))
	if len(poolIDs) == 0 {
		return out, nil
	}
	ids := make([]int64, 0, len(poolIDs))
	for id := range poolIDs {
		ids = append(ids, id)
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	q := fmt.Sprintf("SELECT pool_id, COALESCE(SUM(remaining),0) AS remaining FROM gashapon_buckets WHERE tenant_id = ? AND pool_id IN (%s) GROUP BY pool_id", placeholders)
	args := make([]any, 0, len(ids)+1)
	args = append(args, tenant)
	for _, id := range ids {
		args = append(args, id)
	}
	var rows []struct {
		PoolID    int64
		Remaining int64
	}
	if err := s.db.WithContext(ctx).Raw(q, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.PoolID] = r.Remaining
	}
	return out, nil
}
