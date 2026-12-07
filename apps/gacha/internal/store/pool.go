package store

import (
	"context"
	"fmt"
	"strings"

	"lucky/pkg/utils/poolconfig"

	"gorm.io/gorm"
)

// 吉祥赏池状态（gashapon_pools.status）。
const (
	poolDraft   int32 = 0 // 0 DRAFT：草稿
	poolLive    int32 = 1 // 1 LIVE：已上架
	poolSoldOut int32 = 2 // 2 SOLD_OUT：已售罄
	poolSettled int32 = 3 // 3 SETTLED：已下架/结算
	poolVoid    int32 = 4 // 4 VOID：已作废

	// poolFilterSelling 是查询伪状态：-1 表示同时查 LIVE 和 SOLD_OUT。
	poolFilterSelling int32 = -1
)

func (s *Store) GetPool(ctx context.Context, poolID int64, withPrizes bool) (*Pool, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	p, err := s.loadPool(ctx, s.db, tenant, poolID, false)
	if err != nil {
		return nil, err
	}
	if err := s.fillPool(ctx, s.db, tenant, p, withPrizes); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Store) ListPools(ctx context.Context, status int32, offset, limit int, withPrizes bool) ([]Pool, error) {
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
	q := `SELECT id, name, status, total_tickets, price_fen, bucket_count, ticket_next, config_json, version,
		published_at, created_at, updated_at FROM gashapon_pools WHERE tenant_id = ?`
	args := []any{tenant}
	switch {
	case status == poolFilterSelling:
		q += " AND status IN (?, ?)"
		args = append(args, poolLive, poolSoldOut)
	case status >= 0:
		q += " AND status = ?"
		args = append(args, status)
	}
	q += " ORDER BY id DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	var pools []Pool
	if err := s.db.WithContext(ctx).Raw(q, args...).Scan(&pools).Error; err != nil {
		return nil, err
	}
	for i := range pools {
		if err := s.fillPool(ctx, s.db, tenant, &pools[i], withPrizes); err != nil {
			return nil, err
		}
	}
	return pools, nil
}

func (s *Store) fillPool(ctx context.Context, tx *gorm.DB, tenant int64, p *Pool, withPrizes bool) error {
	remaining, err := s.remainingTickets(ctx, tx, tenant, p.ID)
	if err != nil {
		return err
	}
	p.RemainingTickets = remaining
	if withPrizes {
		prizes, err := s.loadPrizes(ctx, tx, tenant, p.ID)
		if err != nil {
			return err
		}
		p.Prizes = prizes
	}
	return nil
}

func (s *Store) CreatePool(ctx context.Context, in CreatePoolInput) (*Pool, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len([]rune(in.Name)) > 64 {
		return nil, fmt.Errorf("%w: invalid pool name", ErrInvalid)
	}
	if in.TotalTickets <= 0 || in.PriceFen <= 0 {
		return nil, fmt.Errorf("%w: total_tickets and price_fen must be > 0", ErrInvalid)
	}
	if in.BucketCount <= 0 || in.BucketCount > 256 {
		return nil, fmt.Errorf("%w: bucket_count must be 1..256", ErrInvalid)
	}
	if in.ConfigJSON == "" {
		in.ConfigJSON = "{}"
	}
	if _, _, err := poolconfig.ParseEligibilityBindings(in.ConfigJSON); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if err := validatePrizes(in.Prizes, in.TotalTickets); err != nil {
		return nil, err
	}

	var poolID int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`INSERT INTO gashapon_pools
			(tenant_id, name, status, total_tickets, price_fen, bucket_count, config_json, version, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, 1, NOW(), NOW())`,
			tenant, in.Name, poolDraft, in.TotalTickets, in.PriceFen, in.BucketCount, in.ConfigJSON).Error; err != nil {
			return err
		}
		if err := tx.Raw("SELECT LAST_INSERT_ID()").Scan(&poolID).Error; err != nil {
			return err
		}
		if poolID <= 0 {
			return fmt.Errorf("create pool: no insert id")
		}
		if err := insertPrizes(ctx, tx, tenant, poolID, in.Prizes); err != nil {
			return err
		}
		if err := insertBuckets(ctx, tx, tenant, poolID, in.TotalTickets, in.BucketCount); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetPool(ctx, poolID, true)
}

func (s *Store) UpdatePool(ctx context.Context, in UpdatePoolInput) (*Pool, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if in.ID <= 0 {
		return nil, fmt.Errorf("%w: pool_id is required", ErrInvalid)
	}
	if strings.TrimSpace(in.ConfigJSON) != "" {
		if _, _, err := poolconfig.ParseEligibilityBindings(in.ConfigJSON); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
		}
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		pool, err := s.loadPool(ctx, tx, tenant, in.ID, true)
		if err != nil {
			return err
		}
		// 已上架/已下架赏池默认只允许改名称/价格，避免重建库存影响已售票；
		// 如果该池还没有任何订单，允许完整重建一次（前端会先弹警告确认）。
		if pool.Status != poolDraft {
			if pool.Status != poolLive && pool.Status != poolSettled && pool.Status != poolSoldOut {
				return fmt.Errorf("%w: pool status does not allow update", ErrConflict)
			}
			fullAllowed := false
			if pool.Status == poolLive || pool.Status == poolSettled {
				var orderCount int64
				if err := tx.WithContext(ctx).Raw(`SELECT COUNT(*) FROM gashapon_orders
					WHERE tenant_id = ? AND pool_id = ?`, tenant, pool.ID).Scan(&orderCount).Error; err != nil {
					return err
				}
				fullAllowed = orderCount == 0
			}
			if !fullAllowed {
				if in.TotalTickets > 0 || in.BucketCount > 0 || in.ConfigJSON != "" || len(in.Prizes) > 0 {
					return fmt.Errorf("%w: live pool only allows name/price update", ErrConflict)
				}
				if in.Name != "" {
					pool.Name = strings.TrimSpace(in.Name)
					if pool.Name == "" || len([]rune(pool.Name)) > 64 {
						return fmt.Errorf("%w: invalid pool name", ErrInvalid)
					}
				}
				if in.PriceFen > 0 {
					pool.PriceFen = in.PriceFen
				}
				return tx.Exec(`UPDATE gashapon_pools SET name=?, price_fen=?, version=version+1, updated_at=NOW()
					WHERE tenant_id=? AND id=?`, pool.Name, pool.PriceFen, tenant, pool.ID).Error
			}
		}
		if in.Name != "" {
			pool.Name = strings.TrimSpace(in.Name)
			if pool.Name == "" || len([]rune(pool.Name)) > 64 {
				return fmt.Errorf("%w: invalid pool name", ErrInvalid)
			}
		}
		if in.TotalTickets > 0 {
			pool.TotalTickets = in.TotalTickets
		}
		if in.PriceFen > 0 {
			pool.PriceFen = in.PriceFen
		}
		if in.BucketCount > 0 {
			pool.BucketCount = in.BucketCount
		}
		if pool.BucketCount <= 0 || pool.BucketCount > 256 {
			return fmt.Errorf("%w: bucket_count must be 1..256", ErrInvalid)
		}
		if in.ConfigJSON != "" {
			pool.ConfigJSON = in.ConfigJSON
		}
		var existingPrizes []Prize
		if len(in.Prizes) > 0 {
			if err := validatePrizes(in.Prizes, pool.TotalTickets); err != nil {
				return err
			}
		} else {
			var err error
			existingPrizes, err = s.loadPrizes(ctx, tx, tenant, pool.ID)
			if err != nil {
				return err
			}
			var regular int64
			for _, p := range existingPrizes {
				if p.SpecialKind == 0 {
					regular += int64(p.Quantity)
				}
			}
			if regular != pool.TotalTickets {
				return fmt.Errorf("%w: regular prize quantity sum %d != total_tickets %d", ErrInvalid, regular, pool.TotalTickets)
			}
		}
		if err := tx.Exec(`UPDATE gashapon_pools SET name=?, total_tickets=?, price_fen=?,
			bucket_count=?, config_json=?, version=version+1, updated_at=NOW()
			WHERE tenant_id=? AND id=?`,
			pool.Name, pool.TotalTickets, pool.PriceFen, pool.BucketCount, pool.ConfigJSON, tenant, pool.ID).Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM gashapon_prize_counters WHERE tenant_id=? AND pool_id=?", tenant, pool.ID).Error; err != nil {
			return err
		}
		if len(in.Prizes) > 0 {
			if err := tx.Exec("DELETE FROM gashapon_prizes WHERE tenant_id=? AND pool_id=?", tenant, pool.ID).Error; err != nil {
				return err
			}
			if err := insertPrizes(ctx, tx, tenant, pool.ID, in.Prizes); err != nil {
				return err
			}
		} else {
			for _, p := range existingPrizes {
				if p.SpecialKind == 0 && p.Quantity > 0 {
					if err := insertPrizeCounters(ctx, tx, tenant, pool.ID, p.PrizeIndex, p.Quantity); err != nil {
						return err
					}
				}
			}
		}
		if err := tx.Exec("DELETE FROM gashapon_buckets WHERE tenant_id=? AND pool_id=?", tenant, pool.ID).Error; err != nil {
			return err
		}
		if err := insertBuckets(ctx, tx, tenant, pool.ID, pool.TotalTickets, pool.BucketCount); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetPool(ctx, in.ID, true)
}

func (s *Store) PublishPool(ctx context.Context, poolID int64) (*Pool, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		pool, err := s.loadPool(ctx, tx, tenant, poolID, true)
		if err != nil {
			return err
		}
		if pool.Status == poolLive {
			return nil
		}
		if pool.Status != poolDraft && pool.Status != poolSettled {
			return fmt.Errorf("%w: only DRAFT or OFFLINE pool can be published", ErrConflict)
		}
		prizes, err := s.loadPrizes(ctx, tx, tenant, poolID)
		if err != nil {
			return err
		}
		var regular int64
		for _, p := range prizes {
			if p.SpecialKind == 0 {
				regular += int64(p.Quantity)
			}
		}
		if regular != pool.TotalTickets {
			return fmt.Errorf("%w: regular prize quantity sum %d != total_tickets %d", ErrInvalid, regular, pool.TotalTickets)
		}
		var bucketTotal int64
		if err := tx.Raw("SELECT COALESCE(SUM(total),0) FROM gashapon_buckets WHERE tenant_id=? AND pool_id=?", tenant, poolID).Scan(&bucketTotal).Error; err != nil {
			return err
		}
		if bucketTotal != pool.TotalTickets {
			return fmt.Errorf("%w: bucket total %d != total_tickets %d", ErrInvalid, bucketTotal, pool.TotalTickets)
		}
		if pool.Status == poolSettled {
			remaining, err := s.remainingTickets(ctx, tx, tenant, poolID)
			if err != nil {
				return err
			}
			if remaining <= 0 {
				return fmt.Errorf("%w: no tickets remaining", ErrConflict)
			}
		}
		return tx.Exec("UPDATE gashapon_pools SET status=?, published_at=NOW(), version=version+1, updated_at=NOW() WHERE tenant_id=? AND id=?",
			poolLive, tenant, poolID).Error
	})
	if err != nil {
		return nil, err
	}
	return s.GetPool(ctx, poolID, true)
}

func (s *Store) RetirePool(ctx context.Context, poolID int64) (*Pool, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		pool, err := s.loadPool(ctx, tx, tenant, poolID, true)
		if err != nil {
			return err
		}
		if pool.Status == poolSoldOut {
			return nil
		}
		if pool.Status != poolLive {
			return fmt.Errorf("%w: only LIVE pool can be retired", ErrConflict)
		}
		return tx.Exec("UPDATE gashapon_pools SET status=?, version=version+1, updated_at=NOW() WHERE tenant_id=? AND id=?",
			poolSettled, tenant, poolID).Error
	})
	if err != nil {
		return nil, err
	}
	return s.GetPool(ctx, poolID, true)
}

func (s *Store) VoidPool(ctx context.Context, poolID int64) (*Pool, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		pool, err := s.loadPool(ctx, tx, tenant, poolID, true)
		if err != nil {
			return err
		}
		if pool.Status == poolVoid {
			return nil
		}
		// DRAFT 直接作废；LIVE 但尚未售出任何票的池也允许作废。
		// 已售票池的作废涉及退款/履约，必须走专门流程，这里拒绝。
		if pool.Status != poolDraft {
			var sold int64
			if err := tx.WithContext(ctx).Raw(
				"SELECT COALESCE(SUM(total - remaining), 0) FROM gashapon_buckets WHERE tenant_id=? AND pool_id=?",
				tenant, poolID,
			).Scan(&sold).Error; err != nil {
				return err
			}
			if pool.Status != poolLive || sold != 0 {
				return fmt.Errorf("%w: only DRAFT or unsold LIVE pool can be voided", ErrConflict)
			}
		}
		return tx.Exec("UPDATE gashapon_pools SET status=?, version=version+1, updated_at=NOW() WHERE tenant_id=? AND id=?",
			poolVoid, tenant, poolID).Error
	})
	if err != nil {
		return nil, err
	}
	return s.GetPool(ctx, poolID, true)
}

func insertPrizes(ctx context.Context, tx *gorm.DB, tenantID, poolID int64, prizes []PrizeInput) error {
	for _, p := range prizes {
		if err := tx.WithContext(ctx).Exec(`INSERT INTO gashapon_prizes
			(tenant_id, pool_id, prize_index, name, grade, weight, quantity, remaining,
			 prize_kind, cash_fen, points_amount, coupon_template_no, sku_id, image_url,
			 special_kind, stage_order, target_value, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())`,
			tenantID, poolID, p.PrizeIndex, p.Name, p.Grade, p.Weight, p.Quantity, p.Quantity,
			p.PrizeKind, p.CashFen, p.PointsAmount, p.CouponTemplateNo, p.SkuID, p.ImageURL,
			p.SpecialKind, p.StageOrder, p.TargetValue).Error; err != nil {
			return err
		}
		if p.SpecialKind == 0 && p.Quantity > 0 {
			if err := insertPrizeCounters(ctx, tx, tenantID, poolID, p.PrizeIndex, p.Quantity); err != nil {
				return err
			}
		}
	}
	return nil
}

// prizeShardCount 是每个普通奖品固定的库存分片数，用于降低热门奖品的行锁竞争。
const prizeShardCount int32 = 10

// insertPrizeCounters 为普通奖生成固定 10 个库存分片，分片不按票号/桶绑定，
// 只用于把同一个奖品的剩余数量拆到多行，降低热门奖品的行锁竞争。
func insertPrizeCounters(ctx context.Context, tx *gorm.DB, tenantID, poolID int64, prizeIndex, quantity int32) error {
	base := quantity / prizeShardCount
	rem := quantity % prizeShardCount
	values := make([]string, 0, prizeShardCount)
	args := make([]any, 0, int(prizeShardCount)*6)
	for shard := int32(0); shard < prizeShardCount; shard++ {
		total := base
		if shard < rem {
			total++
		}
		values = append(values, "(?, ?, ?, ?, ?, ?, NOW())")
		args = append(args, tenantID, poolID, prizeIndex, shard, total, total)
	}
	return tx.WithContext(ctx).Exec(`INSERT INTO gashapon_prize_counters
		(tenant_id, pool_id, prize_index, shard_no, remaining, total, updated_at)
		VALUES `+strings.Join(values, ","), args...).Error
}

func insertBuckets(ctx context.Context, tx *gorm.DB, tenantID, poolID, total int64, bucketCount int32) error {
	base := total / int64(bucketCount)
	rem := total % int64(bucketCount)
	for i := int32(0); i < bucketCount; i++ {
		n := base
		if int64(i) < rem {
			n++
		}
		if err := tx.WithContext(ctx).Exec(`INSERT INTO gashapon_buckets
			(tenant_id, pool_id, bucket_no, remaining, total, updated_at)
			VALUES (?, ?, ?, ?, ?, NOW())`,
			tenantID, poolID, i, n, n).Error; err != nil {
			return err
		}
	}
	return nil
}
