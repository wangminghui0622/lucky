package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

const (
	specialLast  = 1
	specialLucky = 2
	specialMVP   = 3
)

func (s *Store) Draw(ctx context.Context, in DrawInput) (*Order, []Award, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, nil, err
	}
	in.RequestID = strings.TrimSpace(in.RequestID)
	if in.RequestID == "" || in.UserID <= 0 {
		return nil, nil, fmt.Errorf("%w: request_id and user_id are required", ErrInvalid)
	}

	if order, err := s.loadOrder(ctx, s.db, tenant, in.RequestID, false); err == nil {
		if order.UserID != in.UserID {
			return nil, nil, ErrForbidden
		}
		switch order.Status {
		case orderDrawn, orderGranted:
			order.Awards, _ = s.loadAwards(ctx, s.db, tenant, order.RequestID, order.UserID)
			order.RemainingTickets, _ = s.remainingTickets(ctx, s.db, tenant, order.PoolID)
			return order, order.Awards, nil
		case orderClosed, orderExpired, orderFailed, orderRefunded:
			return nil, nil, fmt.Errorf("%w: order is not drawable", ErrConflict)
		}
	} else if !errors.Is(err, ErrNotFound) {
		return nil, nil, err
	}

	var outOrder *Order
	var outAwards []Award
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		order, err := s.loadOrder(ctx, tx, tenant, in.RequestID, true)
		if err != nil {
			return err
		}
		if order.UserID != in.UserID {
			return ErrForbidden
		}
		switch order.Status {
		case orderDrawn, orderGranted:
			order.Awards, err = s.loadAwards(ctx, tx, tenant, order.RequestID, order.UserID)
			if err != nil {
				return err
			}
			outOrder = order
			outAwards = order.Awards
			return nil
		case orderReserved, orderPaid:
			// allowed
		default:
			return fmt.Errorf("%w: order status is not drawable", ErrConflict)
		}

		pool, err := s.loadPool(ctx, tx, tenant, order.PoolID, false)
		if err != nil {
			return err
		}
		if pool.Status == poolDraft || pool.Status == poolVoid {
			return fmt.Errorf("%w: pool is not drawable", ErrConflict)
		}

		ticketStart, ticketEnd, err := allocateTickets(ctx, tx, tenant, order, pool)
		if err != nil {
			return err
		}

		allAwards, err := s.drawRegular(ctx, tx, tenant, order)
		if err != nil {
			return err
		}
		nextUnit := order.Count + 1

		if ticketEnd == pool.TotalTickets {
			a, err := s.specialAward(ctx, tx, tenant, pool.ID, specialLast, order.UserID, order.RequestID, nextUnit)
			if err != nil {
				return err
			}
			if a != nil {
				allAwards = append(allAwards, *a)
				nextUnit++
			}
		}

		luckyAwards, err := s.luckyAwards(ctx, tx, tenant, order, ticketStart, ticketEnd, &nextUnit)
		if err != nil {
			return err
		}
		allAwards = append(allAwards, luckyAwards...)

		if err := upsertParticipant(ctx, tx, tenant, order); err != nil {
			return err
		}

		// MVP: only award when the final ticket belongs to the current MVP.
		// Cross-user MVP grant can be added with a dedicated award query later.
		if ticketEnd == pool.TotalTickets {
			var topUser int64
			if err := tx.Raw(`SELECT user_id FROM gashapon_participants
				WHERE tenant_id = ? AND pool_id = ? ORDER BY count DESC, user_id ASC LIMIT 1`,
				tenant, pool.ID).Scan(&topUser).Error; err != nil {
				return err
			}
			if topUser == order.UserID {
				a, err := s.specialAward(ctx, tx, tenant, pool.ID, specialMVP, order.UserID, order.RequestID, nextUnit)
				if err != nil {
					return err
				}
				if a != nil {
					allAwards = append(allAwards, *a)
					nextUnit++
				}
			}
		}

		currentAwards := awardsForUser(allAwards, order.UserID)
		entriesJSON, err := marshalEntries(currentAwards)
		if err != nil {
			return err
		}

		if err := tx.Exec(`INSERT INTO gashapon_participations
			(tenant_id, request_id, pool_id, user_id, count, ticket_start, ticket_end, bucket_no, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, NOW())`,
			tenant, order.RequestID, order.PoolID, order.UserID, order.Count, ticketStart, ticketEnd, order.BucketNo).Error; err != nil {
			return err
		}
		if err := tx.Exec(`INSERT INTO gashapon_records
			(tenant_id, request_id, pool_id, user_id, count, entries_json, status, created_at)
			VALUES (?, ?, ?, ?, ?, ?, 1, NOW())`,
			tenant, order.RequestID, order.PoolID, order.UserID, order.Count, entriesJSON).Error; err != nil {
			return err
		}
		for _, a := range allAwards {
			if err := insertAward(ctx, tx, tenant, a); err != nil {
				return err
			}
		}
		if in.PaymentID != "" {
			order.PaymentID = in.PaymentID
		}
		if err := tx.Exec(`UPDATE gashapon_orders
			SET status=?, ticket_start=?, ticket_end=?, payment_id=?, updated_at=NOW()
			WHERE tenant_id=? AND id=?`,
			orderDrawn, ticketStart, ticketEnd, order.PaymentID, tenant, order.ID).Error; err != nil {
			return err
		}

		order.Status = orderDrawn
		order.TicketStart = ticketStart
		order.TicketEnd = ticketEnd
		order.Awards = currentAwards

		if err := s.saveOutbox(ctx, tx, tenant, "draw.completed:"+order.RequestID, order.RequestID, "draw.completed", struct {
			Order  *Order  `json:"order"`
			Awards []Award `json:"awards"`
		}{Order: order, Awards: allAwards}); err != nil {
			return err
		}
		for _, a := range allAwards {
			key := fmt.Sprintf("prize.grant:%s:%d", order.RequestID, a.Unit)
			if err := s.saveOutbox(ctx, tx, tenant, key, order.RequestID, "prize.grant", a); err != nil {
				return err
			}
		}

		outOrder = order
		outAwards = currentAwards
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	outOrder.RemainingTickets, _ = s.remainingTickets(ctx, s.db, tenant, outOrder.PoolID)
	return outOrder, outAwards, nil
}

func allocateTickets(ctx context.Context, tx *gorm.DB, tenant int64, order *Order, pool *Pool) (int64, int64, error) {
	if order.BucketNo < 0 || order.BucketNo >= pool.BucketCount {
		return 0, 0, fmt.Errorf("%w: invalid bucket_no", ErrConflict)
	}
	res := tx.WithContext(ctx).Exec(`UPDATE gashapon_buckets
		SET ticket_next = LAST_INSERT_ID(ticket_next + ?), updated_at = NOW()
		WHERE tenant_id = ? AND pool_id = ? AND bucket_no = ?
		  AND ticket_next + ? <= ticket_start + total`,
		order.Count, tenant, order.PoolID, order.BucketNo, order.Count)
	if res.Error != nil {
		return 0, 0, res.Error
	}
	if res.RowsAffected == 0 {
		return 0, 0, fmt.Errorf("%w: bucket ticket exhausted", ErrConflict)
	}
	var newNext int64
	if err := tx.WithContext(ctx).Raw("SELECT LAST_INSERT_ID()").Scan(&newNext).Error; err != nil {
		return 0, 0, err
	}
	start := newNext - int64(order.Count)
	end := newNext - 1
	if start < 1 || end > pool.TotalTickets {
		return 0, 0, fmt.Errorf("%w: ticket overrun", ErrConflict)
	}
	return start, end, nil
}

func (s *Store) drawRegular(ctx context.Context, tx *gorm.DB, tenant int64, order *Order) ([]Award, error) {
	var prizes []Prize
	if err := tx.WithContext(ctx).Raw(`SELECT p.id, p.pool_id, p.prize_index, p.name, p.grade, p.weight,
		p.quantity, p.remaining, p.is_prize, p.prize_kind, p.cash_fen, p.points_amount,
		p.coupon_template_no, p.sku_id, p.image_url, p.special_kind, p.stage_order, p.target_value,
		CASE WHEN p.is_prize = 0 THEN 1 ELSE EXISTS (
			SELECT 1 FROM gashapon_prize_units u
			WHERE u.tenant_id = p.tenant_id AND u.pool_id = p.pool_id
			  AND u.prize_index = p.prize_index AND u.status = 0
		) END AS available
		FROM gashapon_prizes p
		WHERE p.tenant_id = ? AND p.pool_id = ? AND p.special_kind = 0
		  AND (p.is_prize = 0 OR EXISTS (
			SELECT 1 FROM gashapon_prize_units u
			WHERE u.tenant_id = p.tenant_id AND u.pool_id = p.pool_id
			  AND u.prize_index = p.prize_index AND u.status = 0
		  ))
		ORDER BY p.prize_index`, tenant, order.PoolID).Scan(&prizes).Error; err != nil {
		return nil, err
	}
	if len(prizes) == 0 {
		return nil, ErrPrizeExhausted
	}
	awards := make([]Award, 0, order.Count)
	for unit := int32(1); unit <= order.Count; unit++ {
		p, err := pickPrize(ctx, tx, tenant, order, &prizes)
		if err != nil {
			return nil, err
		}
		awards = append(awards, awardFromPrize(*p, order.RequestID, order.UserID, unit, 0))
	}
	return awards, nil
}

func pickPrize(ctx context.Context, tx *gorm.DB, tenant int64, order *Order, prizes *[]Prize) (*Prize, error) {
	for attempt := 0; attempt <= len(*prizes)+5; attempt++ {
		if len(*prizes) == 0 {
			return nil, ErrPrizeExhausted
		}
		var total int64
		for _, p := range *prizes {
			if (p.IsPrize == false || p.Available) && p.Weight > 0 {
				total += int64(p.Weight)
			}
		}
		idx := -1
		if total > 0 {
			r := rand.Int64N(total)
			for i := range *prizes {
				p := &(*prizes)[i]
				if (p.IsPrize && !p.Available) || p.Weight <= 0 {
					continue
				}
				w := int64(p.Weight)
				if r < w {
					idx = i
					break
				}
				r -= w
			}
		} else {
			for i := range *prizes {
				if !(*prizes)[i].IsPrize || (*prizes)[i].Available {
					idx = i
					break
				}
			}
		}
		if idx < 0 {
			return nil, ErrPrizeExhausted
		}
		p := &(*prizes)[idx]
		if !p.IsPrize {
			// “谢谢参与”等非奖品不消耗库存，避免所有抽奖都争抢同一行。
			return p, nil
		}
		ok, err := claimPrizeUnit(ctx, tx, tenant, order, p.PrizeIndex)
		if err != nil {
			return nil, err
		}
		if !ok {
			p.Available = false
			*prizes = append((*prizes)[:idx], (*prizes)[idx+1:]...)
			continue
		}
		selected := *p
		if selected.Remaining > 0 {
			selected.Remaining--
		}
		if selected.Remaining <= 0 {
			*prizes = append((*prizes)[:idx], (*prizes)[idx+1:]...)
		}
		return &selected, nil
	}
	return nil, ErrPrizeExhausted
}

func claimPrizeUnit(ctx context.Context, tx *gorm.DB, tenant int64, order *Order, prizeIndex int32) (bool, error) {
	var unitNo int32
	// 高并发下 SKIP LOCKED 可能短暂跳过所有库存单元；先重试，仍拿不到时
	// 回退到阻塞式 FOR UPDATE，避免把“暂时被锁”误判成“库存耗尽”。
	for attempt := 0; attempt < 20 && unitNo == 0; attempt++ {
		if err := tx.WithContext(ctx).Raw(`SELECT unit_no FROM gashapon_prize_units
			WHERE tenant_id = ? AND pool_id = ? AND prize_index = ? AND status = 0
			ORDER BY unit_no LIMIT 1 FOR UPDATE SKIP LOCKED`,
			tenant, order.PoolID, prizeIndex).Scan(&unitNo).Error; err != nil {
			return false, err
		}
		if unitNo != 0 {
			break
		}
		var remaining int64
		if err := tx.WithContext(ctx).Raw(`SELECT COUNT(*) FROM gashapon_prize_units
			WHERE tenant_id = ? AND pool_id = ? AND prize_index = ? AND status = 0`,
			tenant, order.PoolID, prizeIndex).Scan(&remaining).Error; err != nil {
			return false, err
		}
		if remaining == 0 {
			return false, nil
		}
		time.Sleep(2 * time.Millisecond)
	}
	if unitNo == 0 {
		if err := tx.WithContext(ctx).Raw(`SELECT unit_no FROM gashapon_prize_units
			WHERE tenant_id = ? AND pool_id = ? AND prize_index = ? AND status = 0
			ORDER BY unit_no LIMIT 1 FOR UPDATE`,
			tenant, order.PoolID, prizeIndex).Scan(&unitNo).Error; err != nil {
			return false, err
		}
	}
	if unitNo == 0 {
		return false, nil
	}
	res := tx.WithContext(ctx).Exec(`UPDATE gashapon_prize_units
		SET status = 1, request_id = ?, updated_at = NOW()
		WHERE tenant_id = ? AND pool_id = ? AND prize_index = ? AND unit_no = ? AND status = 0`,
		order.RequestID, tenant, order.PoolID, prizeIndex, unitNo)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected == 1, nil
}

func (s *Store) specialAward(ctx context.Context, tx *gorm.DB, tenant int64, poolID int64, kind int32, userID int64, requestID string, unit int32) (*Award, error) {
	var p Prize
	res := tx.WithContext(ctx).Raw(`SELECT id, pool_id, prize_index, name, grade, weight,
		quantity, remaining, is_prize, prize_kind, cash_fen, points_amount,
		coupon_template_no, sku_id, image_url, special_kind, stage_order, target_value
		FROM gashapon_prizes
		WHERE tenant_id = ? AND pool_id = ? AND special_kind = ? AND remaining > 0
		ORDER BY prize_index LIMIT 1`, tenant, poolID, kind).Scan(&p)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 || p.ID == 0 {
		return nil, nil
	}
	upd := tx.WithContext(ctx).Exec("UPDATE gashapon_prizes SET remaining = remaining - 1 WHERE tenant_id = ? AND id = ? AND remaining > 0", tenant, p.ID)
	if upd.Error != nil {
		return nil, upd.Error
	}
	if upd.RowsAffected == 0 {
		return nil, nil
	}
	a := awardFromPrize(p, requestID, userID, unit, kind)
	return &a, nil
}

func (s *Store) luckyAwards(ctx context.Context, tx *gorm.DB, tenant int64, order *Order, start, end int64, nextUnit *int32) ([]Award, error) {
	var prizes []Prize
	if err := tx.WithContext(ctx).Raw(`SELECT id, pool_id, prize_index, name, grade, weight,
		quantity, remaining, is_prize, prize_kind, cash_fen, points_amount,
		coupon_template_no, sku_id, image_url, special_kind, stage_order, target_value
		FROM gashapon_prizes
		WHERE tenant_id = ? AND pool_id = ? AND special_kind = ? AND remaining > 0
		ORDER BY prize_index`, tenant, order.PoolID, specialLucky).Scan(&prizes).Error; err != nil {
		return nil, err
	}
	var out []Award
	for _, p := range prizes {
		target, err := strconv.ParseInt(strings.TrimSpace(p.TargetValue), 10, 64)
		if err != nil || target < start || target > end {
			continue
		}
		upd := tx.WithContext(ctx).Exec("UPDATE gashapon_prizes SET remaining = remaining - 1 WHERE tenant_id = ? AND id = ? AND remaining > 0", tenant, p.ID)
		if upd.Error != nil {
			return nil, upd.Error
		}
		if upd.RowsAffected == 1 {
			out = append(out, awardFromPrize(p, order.RequestID, order.UserID, *nextUnit, specialLucky))
			(*nextUnit)++
		}
	}
	return out, nil
}

func upsertParticipant(ctx context.Context, tx *gorm.DB, tenant int64, order *Order) error {
	return tx.WithContext(ctx).Exec(`INSERT INTO gashapon_participants
		(tenant_id, pool_id, user_id, count, first_at, last_at)
		VALUES (?, ?, ?, ?, NOW(), NOW())
		ON DUPLICATE KEY UPDATE count = count + ?, last_at = NOW()`,
		tenant, order.PoolID, order.UserID, order.Count, order.Count).Error
}

func awardFromPrize(p Prize, requestID string, userID int64, unit, specialKind int32) Award {
	return Award{
		RequestID:        requestID,
		PoolID:           p.PoolID,
		UserID:           userID,
		PrizeIndex:       p.PrizeIndex,
		Unit:             unit,
		Name:             p.Name,
		Grade:            p.Grade,
		SpecialKind:      specialKind,
		PrizeKind:        p.PrizeKind,
		CashFen:          p.CashFen,
		PointsAmount:     p.PointsAmount,
		CouponTemplateNo: p.CouponTemplateNo,
		SkuID:            p.SkuID,
		ImageURL:         p.ImageURL,
	}
}

func insertAward(ctx context.Context, tx *gorm.DB, tenant int64, a Award) error {
	return tx.WithContext(ctx).Exec(`INSERT INTO gashapon_awards
		(tenant_id, request_id, pool_id, user_id, prize_index, unit, special_kind, prize_kind,
		 cash_fen, points_amount, coupon_template_no, sku_id, grant_status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, NOW())`,
		tenant, a.RequestID, a.PoolID, a.UserID, a.PrizeIndex, a.Unit, a.SpecialKind,
		a.PrizeKind, a.CashFen, a.PointsAmount, a.CouponTemplateNo, a.SkuID).Error
}

func awardsForUser(awards []Award, userID int64) []Award {
	out := make([]Award, 0, len(awards))
	for _, a := range awards {
		if a.UserID == userID {
			out = append(out, a)
		}
	}
	return out
}

func marshalEntries(awards []Award) (string, error) {
	entries := make([]map[string]any, 0, len(awards))
	for _, a := range awards {
		entries = append(entries, map[string]any{
			"prizeIndex":       a.PrizeIndex,
			"unit":             a.Unit,
			"name":             a.Name,
			"grade":            a.Grade,
			"specialKind":      a.SpecialKind,
			"prizeKind":        a.PrizeKind,
			"cashFen":          a.CashFen,
			"pointsAmount":     a.PointsAmount,
			"couponTemplateNo": a.CouponTemplateNo,
			"skuId":            a.SkuID,
		})
	}
	b, err := json.Marshal(entries)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
