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

// 吉祥赏订单状态（game_sessions.state / gashapon_orders.status）。
const (
	orderCreated  int32 = 0 // 0 CREATED：已创建
	orderReserved int32 = 1 // 1 RESERVED：已预占库存
	orderPaying   int32 = 2 // 2 PAYING：支付处理中
	orderPaid     int32 = 3 // 3 PAID：已支付
	orderDrawn    int32 = 4 // 4 DRAWN：已开奖
	orderGranted  int32 = 5 // 5 GRANTED：已履约（当前吉祥赏订单通常停留在 DRAWN）
	orderClosed   int32 = 6 // 6 CLOSED：已关闭
	orderExpired  int32 = 7 // 7 EXPIRED：已过期
	orderRefunded int32 = 8 // 8 REFUNDED：已退款
	orderFailed   int32 = 9 // 9 FAILED：失败
)

type bucketAllocation struct {
	BucketNo int32 `gorm:"column:bucket_no"`
	Count    int32 `gorm:"column:count"`
}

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
	if in.Count < 1 || in.Count > 200 {
		return nil, fmt.Errorf("%w: count must be 1..200", ErrInvalid)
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

	// 先做一次轻量容量判断：总量不足直接售罄；存在单桶可容纳时走单桶快路径。
	var capacity struct {
		Total        int64 `gorm:"column:total"`
		MaxRemaining int64 `gorm:"column:max_remaining"`
	}
	if err := s.db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(remaining),0) AS total,
		COALESCE(MAX(remaining),0) AS max_remaining
		FROM gashapon_buckets WHERE tenant_id = ? AND pool_id = ?`,
		tenant, pool.ID).Scan(&capacity).Error; err != nil {
		return nil, err
	}
	if capacity.Total < int64(in.Count) {
		return nil, ErrSoldOut
	}

	var out *Order
	if capacity.MaxRemaining >= int64(in.Count) {
		out, err = s.reserveSingleBucket(ctx, tenant, pool, in, hash, expireAt)
		if err != nil && !errors.Is(err, errBucketFull) {
			return s.existingReserveOrError(ctx, tenant, in, err)
		}
	}
	if out == nil {
		// 单桶都放不下时，从一个短事务里按桶号升序跨桶拆单。
		out, err = s.reserveAcrossBuckets(ctx, tenant, pool, in, hash, expireAt)
		if err != nil {
			return s.existingReserveOrError(ctx, tenant, in, err)
		}
	}

	if full, err := s.GetOrder(ctx, out.RequestID, out.UserID); err == nil {
		return full, nil
	}
	out.RemainingTickets, _ = s.remainingTickets(ctx, s.db, tenant, out.PoolID)
	return out, nil
}

func (s *Store) reserveSingleBucket(
	ctx context.Context,
	tenant int64,
	pool *Pool,
	in ReserveInput,
	hash string,
	expireAt time.Time,
) (*Order, error) {
	start := bucketStart(pool.BucketCount, in.RequestID)
	// 每次尝试只锁一个桶：桶满就回滚重试下一个桶，避免事务持有多个桶行锁导致死锁/锁等待超时。
	for i := int32(0); i < pool.BucketCount; i++ {
		bucketNo := (start + i) % pool.BucketCount
		var out *Order
		err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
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
			order, err := insertOrder(ctx, tx, tenant, in, hash, p.PriceFen*int64(in.Count), bucketNo, expireAt)
			if err != nil {
				return err
			}
			out = order
			return nil
		})
		if err == nil {
			return out, nil
		}
		if errors.Is(err, errBucketFull) {
			continue
		}
		return nil, err
	}
	return nil, errBucketFull
}

func (s *Store) reserveAcrossBuckets(
	ctx context.Context,
	tenant int64,
	pool *Pool,
	in ReserveInput,
	hash string,
	expireAt time.Time,
) (*Order, error) {
	var out *Order
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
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

		// 全部桶按 bucket_no 升序加锁，保证并发跨桶分配不会互相死锁。
		var rows []struct {
			BucketNo  int32 `gorm:"column:bucket_no"`
			Remaining int64 `gorm:"column:remaining"`
		}
		if err := tx.WithContext(ctx).Raw(`SELECT bucket_no, remaining
			FROM gashapon_buckets WHERE tenant_id = ? AND pool_id = ?
			ORDER BY bucket_no FOR UPDATE`, tenant, p.ID).Scan(&rows).Error; err != nil {
			return err
		}
		var total int64
		for _, row := range rows {
			total += row.Remaining
		}
		if total < int64(in.Count) {
			return ErrSoldOut
		}

		need := int64(in.Count)
		allocs := make([]bucketAllocation, 0, 2)
		for _, row := range rows {
			if need == 0 {
				break
			}
			if row.Remaining <= 0 {
				continue
			}
			take := row.Remaining
			if take > need {
				take = need
			}
			res := tx.WithContext(ctx).Exec(`UPDATE gashapon_buckets
				SET remaining = remaining - ?
				WHERE tenant_id = ? AND pool_id = ? AND bucket_no = ? AND remaining >= ?`,
				take, tenant, p.ID, row.BucketNo, take)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected != 1 {
				return ErrConflict
			}
			allocs = append(allocs, bucketAllocation{BucketNo: row.BucketNo, Count: int32(take)})
			need -= take
		}
		if need != 0 || len(allocs) == 0 {
			return ErrSoldOut
		}

		order, err := insertOrder(ctx, tx, tenant, in, hash, p.PriceFen*int64(in.Count), allocs[0].BucketNo, expireAt)
		if err != nil {
			return err
		}
		// 单桶订单直接用 gashapon_orders.bucket_no 回补；只有真正跨桶时才写明细。
		if len(allocs) > 1 {
			for _, alloc := range allocs {
				if err := tx.WithContext(ctx).Exec(`INSERT INTO gashapon_order_buckets
					(tenant_id, order_id, pool_id, bucket_no, count, created_at)
					VALUES (?, ?, ?, ?, ?, NOW())`,
					tenant, order.ID, p.ID, alloc.BucketNo, alloc.Count).Error; err != nil {
					return err
				}
			}
		}
		out = order
		return nil
	})
	return out, err
}

func insertOrder(
	ctx context.Context,
	tx *gorm.DB,
	tenant int64,
	in ReserveInput,
	hash string,
	amountFen int64,
	bucketNo int32,
	expireAt time.Time,
) (*Order, error) {
	order := Order{
		RequestID:     in.RequestID,
		RequestHash:   hash,
		PoolID:        in.PoolID,
		UserID:        in.UserID,
		Count:         in.Count,
		AmountFen:     amountFen,
		PaymentMethod: in.PaymentMethod,
		Status:        orderReserved,
		BucketNo:      bucketNo,
		EngineSeed:    in.EngineSeed,
		ExpireAt:      &expireAt,
	}
	if err := tx.WithContext(ctx).Exec(`INSERT INTO gashapon_orders
		(tenant_id, request_id, request_hash, pool_id, user_id, count, amount_fen, payment_method,
		 status, ticket_start, ticket_end, bucket_no, payment_id, engine_seed, expire_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 0, 0, ?, '', ?, ?, NOW(), NOW())`,
		tenant, order.RequestID, order.RequestHash, order.PoolID, order.UserID, order.Count,
		order.AmountFen, order.PaymentMethod, order.Status, order.BucketNo, order.EngineSeed, expireAt).Error; err != nil {
		return nil, err
	}
	if err := tx.WithContext(ctx).Raw("SELECT LAST_INSERT_ID()").Scan(&order.ID).Error; err != nil {
		return nil, err
	}
	if err := syncGashaponSession(ctx, tx, tenant, &order, orderReserved); err != nil {
		return nil, err
	}
	return &order, nil
}

func (s *Store) existingReserveOrError(ctx context.Context, tenant int64, in ReserveInput, cause error) (*Order, error) {
	// A concurrent request with the same idempotency key may have won the insert.
	if existing, err := s.loadOrder(ctx, s.db, tenant, in.RequestID, false); err == nil {
		return s.checkExistingOrder(ctx, tenant, existing, in)
	}
	return nil, cause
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
	return s.releaseOrder(ctx, requestID, reason, orderClosed, false)
}

// ExpireReservedOrder 释放已过期且未支付的 RESERVED 订单，并迁移到 EXPIRED。
// 已支付订单不自动过期，必须走退款流程。
func (s *Store) ExpireReservedOrder(ctx context.Context, requestID string) (bool, error) {
	return s.releaseOrder(ctx, requestID, "reservation expired", orderExpired, true)
}

// ExpiredReservedOrder 是待过期的预占订单。
type ExpiredReservedOrder struct {
	TenantID  int64  `gorm:"column:tenant_id"`
	RequestID string `gorm:"column:request_id"`
}

// ListExpiredReservedOrders 返回跨租户的过期未支付预占订单，供 worker 释放容量。
func (s *Store) ListExpiredReservedOrders(ctx context.Context, limit int) ([]ExpiredReservedOrder, error) {
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	var rows []ExpiredReservedOrder
	err := s.db.WithContext(ctx).Raw(`SELECT o.tenant_id, o.request_id
		FROM gashapon_orders o
		LEFT JOIN game_sessions gs
		  ON gs.tenant_id=o.tenant_id AND gs.mode='gashapon' AND gs.request_id=o.request_id
		WHERE COALESCE(gs.state, o.status)=?
		  AND o.payment_id=''
		  AND o.expire_at IS NOT NULL
		  AND o.expire_at < ?
		ORDER BY o.id
		LIMIT ?`, orderReserved, time.Now(), limit).Scan(&rows).Error
	return rows, err
}

func (s *Store) releaseOrder(ctx context.Context, requestID, reason string, target int32, expiredOnly bool) (bool, error) {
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
		if expiredOnly {
			if order.Status != orderReserved {
				return nil
			}
			if order.PaymentID != "" {
				return fmt.Errorf("%w: order already paid", ErrConflict)
			}
			if order.ExpireAt == nil || order.ExpireAt.After(time.Now()) {
				return nil
			}
			if !CanTransitionGashaponOrder(order.Status, target) {
				return fmt.Errorf("%w: order status cannot expire", ErrConflict)
			}
		} else {
			switch order.Status {
			case orderDrawn, orderGranted:
				return fmt.Errorf("%w: order already drawn", ErrConflict)
			case orderClosed, orderExpired, orderFailed, orderRefunded:
				released = true
				return nil
			case orderCreated, orderReserved:
				if !CanTransitionGashaponOrder(order.Status, target) {
					return fmt.Errorf("%w: order status cannot be released", ErrConflict)
				}
			default:
				return fmt.Errorf("%w: order status cannot be released", ErrConflict)
			}
		}

		var allocs []bucketAllocation
		if err := tx.WithContext(ctx).Raw(`SELECT bucket_no, count
			FROM gashapon_order_buckets WHERE tenant_id = ? AND order_id = ?
			ORDER BY bucket_no`, tenant, order.ID).Scan(&allocs).Error; err != nil {
			return err
		}
		if len(allocs) == 0 && order.BucketNo >= 0 {
			// 单桶订单没有明细行，直接按订单上的主桶号回补。
			allocs = []bucketAllocation{{BucketNo: order.BucketNo, Count: order.Count}}
		}
		var restored int32
		for _, alloc := range allocs {
			if err := tx.WithContext(ctx).Exec(`UPDATE gashapon_buckets
				SET remaining = LEAST(remaining + ?, total)
				WHERE tenant_id = ? AND pool_id = ? AND bucket_no = ?`,
				alloc.Count, tenant, order.PoolID, alloc.BucketNo).Error; err != nil {
				return err
			}
			restored += alloc.Count
		}
		if len(allocs) > 0 && restored != order.Count {
			return fmt.Errorf("%w: bucket allocation count mismatch", ErrConflict)
		}
		fromStatus := order.Status
		if err := tx.Exec("UPDATE gashapon_orders SET status=?, updated_at=NOW() WHERE tenant_id=? AND id=?",
			target, tenant, order.ID).Error; err != nil {
			return err
		}
		order.Status = target
		if err := transitionGashaponSession(ctx, tx, tenant, order, fromStatus, target); err != nil {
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
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	q := `SELECT o.id, o.request_id, o.request_hash, o.pool_id, o.user_id, o.count, o.amount_fen,
		o.payment_method, COALESCE(gs.state, o.status) AS status, o.ticket_start, o.ticket_end,
		o.bucket_no, o.payment_id, o.expire_at, o.created_at, o.updated_at
		FROM gashapon_orders o
		LEFT JOIN game_sessions gs
		  ON gs.tenant_id=o.tenant_id AND gs.mode='gashapon' AND gs.request_id=o.request_id
		WHERE o.tenant_id = ? AND COALESCE(gs.state, o.status) IN (?, ?)`
	args := []any{tenant, orderDrawn, orderGranted}
	if userID > 0 {
		q += " AND o.user_id = ?"
		args = append(args, userID)
	}
	if poolID > 0 {
		q += " AND o.pool_id = ?"
		args = append(args, poolID)
	}
	q += " ORDER BY o.created_at DESC LIMIT ? OFFSET ?"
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
	q := fmt.Sprintf(`SELECT a.id, a.request_id, a.pool_id, a.user_id, a.prize_index, a.unit,
		p.name, p.grade, a.special_kind, a.prize_kind, a.cash_fen, a.points_amount,
		a.coupon_template_no, a.sku_id, a.grant_status, a.created_at
		FROM gashapon_awards a
		LEFT JOIN gashapon_prizes p
		  ON p.tenant_id = a.tenant_id AND p.pool_id = a.pool_id AND p.prize_index = a.prize_index
		WHERE a.tenant_id = ? AND a.request_id IN (%s)`, placeholders)
	if userID > 0 {
		q += " AND a.user_id = ?"
		args = append(args, userID)
	}
	q += " ORDER BY a.unit"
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
