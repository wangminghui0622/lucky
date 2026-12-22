package store

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"lucky/apps/gacha/internal/drawengine"
	"lucky/pkg/utils/kafka"

	"gorm.io/gorm"
)

// 特别奖类型（gashapon_prizes.special_kind）。
const (
	specialNone  int32 = 0 // 0 NONE：普通奖/谢谢参与
	specialLast  int32 = 1 // 1 LAST：最后一张票
	specialLucky int32 = 2 // 2 LUCKY：阶段赏/幸运赏
	specialMVP   int32 = 3 // 3 MVP：购买票数最多的用户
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
		if _, err := orderSeed(order); err != nil {
			return nil, nil, err
		}
		switch order.Status {
		case orderDrawn, orderGranted:
			order.Awards, _ = s.loadAwards(ctx, s.db, tenant, order.RequestID, order.UserID)
			order.RemainingTickets, _ = s.remainingTickets(ctx, s.db, tenant, order.PoolID)
			return order, order.Awards, nil
		case orderClosed, orderExpired, orderFailed, orderRefunded:
			return nil, nil, fmt.Errorf("%w: order is not drawable", ErrConflict)
		}
		// 全局连续票号在独立短事务中分配，避免赏池行锁被整个抽奖事务持有。
		if err := s.ensureTicketRange(ctx, tenant, order.RequestID); err != nil {
			return nil, nil, err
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
		if _, err := orderSeed(order); err != nil {
			return err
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
			if !CanTransitionGashaponOrder(order.Status, orderDrawn) {
				return fmt.Errorf("%w: order status is not drawable", ErrConflict)
			}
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

		allAwards, err := s.drawRegular(ctx, tx, tenant, order, uint64(pool.Version))
		if err != nil {
			return err
		}
		if err := upsertParticipant(ctx, tx, tenant, order); err != nil {
			return err
		}
		specialAwards, err := s.specialAwards(ctx, tx, tenant, pool, order)
		if err != nil {
			return err
		}
		allAwards = append(allAwards, specialAwards...)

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
			VALUES (?, ?, ?, ?, ?, ?, ?, NOW())`,
			tenant, order.RequestID, order.PoolID, order.UserID, order.Count, entriesJSON, GashaponRecordDrawn).Error; err != nil {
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

		fromStatus := order.Status
		order.Status = orderDrawn
		order.TicketStart = ticketStart
		order.TicketEnd = ticketEnd
		order.Awards = currentAwards
		if err := transitionGashaponSession(ctx, tx, tenant, order, fromStatus, orderDrawn); err != nil {
			return err
		}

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
	kafka.NotifyOutbox(kafka.OutboxNotifyGacha)
	kafka.NotifyOutbox(kafka.OutboxNotifyKernelEffects)
	outOrder.RemainingTickets, _ = s.remainingTickets(ctx, s.db, tenant, outOrder.PoolID)
	return outOrder, outAwards, nil
}

func allocateTickets(ctx context.Context, tx *gorm.DB, tenant int64, order *Order, pool *Pool) (int64, int64, error) {
	if order.TicketStart > 0 && order.TicketEnd >= order.TicketStart {
		return order.TicketStart, order.TicketEnd, nil
	}
	return 0, 0, fmt.Errorf("%w: ticket range not allocated", ErrConflict)
}

// ensureTicketRange 通过合并分配器申请全局连续票号；分配器把同一赏池的并发请求
// 合并成一次短事务提交，票号按订单 ID 顺序连续分配。
func (s *Store) ensureTicketRange(ctx context.Context, tenant int64, requestID string) error {
	var order struct {
		ID          int64 `gorm:"column:id"`
		PoolID      int64 `gorm:"column:pool_id"`
		TicketStart int64 `gorm:"column:ticket_start"`
		TicketEnd   int64 `gorm:"column:ticket_end"`
		Status      int32 `gorm:"column:status"`
	}
	res := s.db.WithContext(ctx).Raw(`SELECT o.id, o.pool_id, o.ticket_start, o.ticket_end,
		COALESCE(gs.state, o.status) AS status
		FROM gashapon_orders o
		LEFT JOIN game_sessions gs
		  ON gs.tenant_id=o.tenant_id AND gs.mode='gashapon' AND gs.request_id=o.request_id
		WHERE o.tenant_id=? AND o.request_id=?`, tenant, requestID).Scan(&order)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	if order.Status == orderDrawn || order.Status == orderGranted {
		return nil
	}
	if order.TicketStart > 0 && order.TicketEnd >= order.TicketStart {
		return nil
	}
	return s.requestTicketRange(ctx, tenant, order.PoolID, order.ID)
}

func orderSeed(order *Order) ([]byte, error) {
	if order == nil || len(order.EngineSeed) != 64 {
		return nil, fmt.Errorf("%w: engine_seed is required", ErrInvalid)
	}
	raw, err := hex.DecodeString(order.EngineSeed)
	if err != nil || len(raw) != 32 {
		return nil, fmt.Errorf("%w: engine_seed must be 64 hex characters", ErrInvalid)
	}
	return raw, nil
}

func (s *Store) drawRegular(ctx context.Context, tx *gorm.DB, tenant int64, order *Order, poolVersion uint64) ([]Award, error) {
	var prizes []Prize
	if err := tx.WithContext(ctx).Raw(`SELECT p.id, p.pool_id, p.prize_index, p.name, p.grade, p.weight,
		p.quantity, p.remaining, p.prize_kind, p.cash_fen, p.points_amount,
		p.coupon_template_no, p.sku_id, p.image_url, p.special_kind, p.stage_order, p.target_value,
		(SELECT COALESCE(SUM(c.remaining),0) FROM gashapon_prize_counters c
		 WHERE c.tenant_id = p.tenant_id AND c.pool_id = p.pool_id
		   AND c.prize_index = p.prize_index) AS available_count,
		EXISTS (
			SELECT 1 FROM gashapon_prize_counters c
			WHERE c.tenant_id = p.tenant_id AND c.pool_id = p.pool_id
			  AND c.prize_index = p.prize_index AND c.remaining > 0
		) AS available
		FROM gashapon_prizes p
		WHERE p.tenant_id = ? AND p.pool_id = ? AND p.special_kind = 0
		  AND EXISTS (
			SELECT 1 FROM gashapon_prize_counters c
			WHERE c.tenant_id = p.tenant_id AND c.pool_id = p.pool_id
			  AND c.prize_index = p.prize_index AND c.remaining > 0
		  )
		ORDER BY p.prize_index`, tenant, order.PoolID).Scan(&prizes).Error; err != nil {
		return nil, err
	}
	if len(prizes) == 0 {
		return nil, ErrPrizeExhausted
	}
	awards := make([]Award, 0, order.Count)
	entries := make([]drawengine.Entry, 0, len(prizes))
	for i := range prizes {
		p := &prizes[i]
		if p.Weight <= 0 {
			continue
		}
		remaining := p.AvailableCount
		if remaining <= 0 {
			continue
		}
		entries = append(entries, drawengine.Entry{
			EntryID: uint64(p.PrizeIndex), Weight: uint64(p.Weight), Remaining: uint32(remaining),
		})
	}
	if len(entries) == 0 {
		return nil, ErrPrizeExhausted
	}
	seed, err := orderSeed(order)
	if err != nil {
		return nil, err
	}
	result, err := drawengine.Draw(order.RequestID, uint64(order.PoolID), poolVersion,
		seed, uint32(order.Count), entries, true)
	if err != nil {
		return nil, err
	}
	for unit, outcome := range result.Outcomes {
		idx := -1
		for i, p := range prizes {
			if uint64(p.PrizeIndex) == outcome.EntryID {
				idx = i
				break
			}
		}
		if idx < 0 {
			return nil, ErrPrizeExhausted
		}
		p := prizes[idx]
		ok, err := claimPrizeCounter(ctx, tx, tenant, order, p.PrizeIndex)
		if err != nil {
			return nil, err
		}
		if !ok {
			// 极端并发下库存被其他事务抢空，退回单次确定性选择；正常路径不会走到这里。
			fallback, ferr := pickPrizeV2(ctx, tx, tenant, order, &prizes, poolVersion, int32(unit+1))
			if ferr != nil {
				return nil, ferr
			}
			p = *fallback
		}
		awards = append(awards, awardFromPrize(p, order.RequestID, order.UserID, int32(unit+1), 0))
	}
	return awards, nil
}

// pickPrizeV2 使用确定性抽奖引擎选择普通奖。
// GASHAPON 默认概率策略为 REMAINING_TICKETS，因此 quantityWeighted=true。
func pickPrizeV2(ctx context.Context, tx *gorm.DB, tenant int64, order *Order, prizes *[]Prize, poolVersion uint64, unit int32) (*Prize, error) {
	for attempt := 0; attempt <= len(*prizes)+5; attempt++ {
		if len(*prizes) == 0 {
			return nil, ErrPrizeExhausted
		}
		entries := make([]drawengine.Entry, 0, len(*prizes))
		indexes := make([]int, 0, len(*prizes))
		for i := range *prizes {
			p := &(*prizes)[i]
			if p.Weight <= 0 {
				continue
			}
			remaining := p.AvailableCount
			if remaining <= 0 {
				continue
			}
			indexes = append(indexes, i)
			entries = append(entries, drawengine.Entry{
				EntryID: uint64(p.PrizeIndex), Weight: uint64(p.Weight), Remaining: uint32(remaining),
			})
		}
		if len(entries) == 0 {
			return nil, ErrPrizeExhausted
		}
		key := fmt.Sprintf("%s:regular:%d:%d", order.RequestID, unit, attempt)
		seed, serr := orderSeed(order)
		if serr != nil {
			return nil, serr
		}
		outcome, err := drawengine.Draw(key, uint64(order.PoolID), poolVersion,
			seed, 1, entries, true)
		if err != nil {
			return nil, err
		}
		prizeIndex := int32(outcome.Outcomes[0].EntryID)
		idx := -1
		for i, p := range *prizes {
			if p.PrizeIndex == prizeIndex {
				idx = i
				break
			}
		}
		if idx < 0 {
			continue
		}
		p := &(*prizes)[idx]
		ok, err := claimPrizeCounter(ctx, tx, tenant, order, p.PrizeIndex)
		if err != nil {
			return nil, err
		}
		if !ok {
			p.Available = false
			p.AvailableCount = 0
			*prizes = append((*prizes)[:idx], (*prizes)[idx+1:]...)
			continue
		}
		selected := *p
		if selected.AvailableCount > 0 {
			selected.AvailableCount--
		}
		if selected.AvailableCount <= 0 {
			selected.Available = false
			*prizes = append((*prizes)[:idx], (*prizes)[idx+1:]...)
		}
		return &selected, nil
	}
	return nil, ErrPrizeExhausted
}

func claimPrizeCounter(ctx context.Context, tx *gorm.DB, tenant int64, order *Order, prizeIndex int32) (bool, error) {
	// shard_no 从 0 开始，用 shard_no + 1 作为“是否查到行”的标记。
	var marker int32
	// 高并发下 SKIP LOCKED 可能短暂跳过所有分片；先重试，仍拿不到时
	// 回退到阻塞式 FOR UPDATE，避免把“暂时被锁”误判成“库存耗尽”。
	for attempt := 0; attempt < 20 && marker == 0; attempt++ {
		if err := tx.WithContext(ctx).Raw(`SELECT shard_no + 1 FROM gashapon_prize_counters
			WHERE tenant_id = ? AND pool_id = ? AND prize_index = ? AND remaining > 0
			ORDER BY shard_no LIMIT 1 FOR UPDATE SKIP LOCKED`,
			tenant, order.PoolID, prizeIndex).Scan(&marker).Error; err != nil {
			return false, err
		}
		if marker != 0 {
			break
		}
		var remaining int64
		if err := tx.WithContext(ctx).Raw(`SELECT COALESCE(SUM(remaining),0) FROM gashapon_prize_counters
			WHERE tenant_id = ? AND pool_id = ? AND prize_index = ?`,
			tenant, order.PoolID, prizeIndex).Scan(&remaining).Error; err != nil {
			return false, err
		}
		if remaining == 0 {
			return false, nil
		}
		time.Sleep(2 * time.Millisecond)
	}
	if marker == 0 {
		if err := tx.WithContext(ctx).Raw(`SELECT shard_no + 1 FROM gashapon_prize_counters
			WHERE tenant_id = ? AND pool_id = ? AND prize_index = ? AND remaining > 0
			ORDER BY shard_no LIMIT 1 FOR UPDATE`,
			tenant, order.PoolID, prizeIndex).Scan(&marker).Error; err != nil {
			return false, err
		}
	}
	if marker == 0 {
		return false, nil
	}
	res := tx.WithContext(ctx).Exec(`UPDATE gashapon_prize_counters
		SET remaining = remaining - 1, updated_at = NOW()
		WHERE tenant_id = ? AND pool_id = ? AND prize_index = ? AND shard_no = ? AND remaining > 0`,
		tenant, order.PoolID, prizeIndex, marker-1)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected == 1, nil
}

type specialPrizeRow struct {
	Prize Prize
	Sent  int32
}

type specialTicketRange struct {
	UserID int64
	Start  int64
	End    int64
}

type specialUnit struct {
	PrizePos int
	Stage    int32
	Unit     int32
}

func (s *Store) specialAwards(ctx context.Context, tx *gorm.DB, tenant int64, pool *Pool, order *Order) ([]Award, error) {
	var prizeRows []Prize
	if err := tx.WithContext(ctx).Raw(`SELECT id, pool_id, prize_index, name, grade, weight,
		quantity, remaining, prize_kind, cash_fen, points_amount,
		coupon_template_no, sku_id, image_url, special_kind, stage_order, target_value
		FROM gashapon_prizes
		WHERE tenant_id = ? AND pool_id = ? AND special_kind <> 0
		ORDER BY prize_index`, tenant, pool.ID).Scan(&prizeRows).Error; err != nil {
		return nil, err
	}
	if len(prizeRows) == 0 {
		return nil, nil
	}
	prizes := make([]specialPrizeRow, len(prizeRows))
	for i := range prizeRows {
		prizes[i].Prize = prizeRows[i]
		prizes[i].Sent = prizeRows[i].Quantity - prizeRows[i].Remaining
		if prizes[i].Sent < 0 {
			prizes[i].Sent = 0
		}
	}

	var prior []struct {
		UserID int64 `gorm:"column:user_id"`
		Count  int32 `gorm:"column:count"`
	}
	if err := tx.WithContext(ctx).Raw(`SELECT o.user_id, o.count FROM gashapon_orders o
		LEFT JOIN game_sessions gs
		  ON gs.tenant_id=o.tenant_id AND gs.mode='gashapon' AND gs.request_id=o.request_id
		WHERE o.tenant_id = ? AND o.pool_id = ? AND o.request_id <> ?
		  AND COALESCE(gs.state, o.status) IN (?, ?)
		ORDER BY o.id`, tenant, pool.ID, order.RequestID, orderDrawn, orderGranted).Scan(&prior).Error; err != nil {
		return nil, err
	}
	ranges := make([]specialTicketRange, 0, len(prior)+1)
	var cursor int64
	for _, item := range prior {
		start := cursor + 1
		cursor += int64(item.Count)
		ranges = append(ranges, specialTicketRange{UserID: item.UserID, Start: start, End: cursor})
	}
	currentStart := cursor + 1
	currentEnd := cursor + int64(order.Count)
	ranges = append(ranges, specialTicketRange{UserID: order.UserID, Start: currentStart, End: currentEnd})

	participants := make(map[int64]int32)
	var rows []struct {
		UserID int64 `gorm:"column:user_id"`
		Count  int32 `gorm:"column:count"`
	}
	if err := tx.WithContext(ctx).Raw(`SELECT user_id, count FROM gashapon_participants
		WHERE tenant_id = ? AND pool_id = ?`, tenant, pool.ID).Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		participants[row.UserID] = row.Count
	}

	assignees, err := s.loadLuckyAssignments(ctx, tx, tenant, pool.ID)
	if err != nil {
		return nil, err
	}
	seed, err := orderSeed(order)
	if err != nil {
		return nil, err
	}
	nextUnit := order.Count + 1
	out := make([]Award, 0, 2)
	appendAward := func(prize *Prize, winner int64, kind int32) (bool, error) {
		if winner == 0 || prize.Remaining <= 0 {
			return false, nil
		}
		upd := tx.WithContext(ctx).Exec(`UPDATE gashapon_prizes SET remaining = remaining - 1
			WHERE tenant_id = ? AND id = ? AND remaining > 0`, tenant, prize.ID)
		if upd.Error != nil {
			return false, upd.Error
		}
		if upd.RowsAffected != 1 {
			return false, nil
		}
		out = append(out, awardFromPrize(*prize, order.RequestID, winner, nextUnit, kind))
		nextUnit++
		prize.Remaining--
		return true, nil
	}

	// 阶段 LUCKY：按 stage_order 和阶段阈值选择票主。
	units := make([]specialUnit, 0)
	for i := range prizes {
		p := &prizes[i].Prize
		if p.SpecialKind != specialLucky {
			continue
		}
		stage := p.StageOrder
		if stage <= 0 {
			if parsed, err := strconv.ParseInt(strings.TrimSpace(p.TargetValue), 10, 32); err == nil {
				stage = int32(parsed)
			}
		}
		if stage <= 0 {
			continue
		}
		for unit := int32(0); unit < p.Quantity; unit++ {
			units = append(units, specialUnit{PrizePos: i, Stage: stage, Unit: unit})
		}
	}
	sort.Slice(units, func(i, j int) bool {
		if units[i].Stage != units[j].Stage {
			return units[i].Stage < units[j].Stage
		}
		if prizes[units[i].PrizePos].Prize.PrizeIndex != prizes[units[j].PrizePos].Prize.PrizeIndex {
			return prizes[units[i].PrizePos].Prize.PrizeIndex < prizes[units[j].PrizePos].Prize.PrizeIndex
		}
		return units[i].Unit < units[j].Unit
	})
	for position, item := range units {
		row := &prizes[item.PrizePos]
		if row.Sent > item.Unit {
			continue
		}
		threshold := int64((uint64(position+1) * uint64(pool.TotalTickets)) / uint64(len(units)))
		if currentEnd < threshold {
			continue
		}
		previous := int64((uint64(position) * uint64(pool.TotalTickets)) / uint64(len(units)))
		minTicket := previous + 1
		if threshold < minTicket {
			continue
		}
		winner := int64(0)
		if item.Unit == 0 {
			if assigned := assignees[row.Prize.PrizeIndex]; assigned != 0 && ticketUserTouchesRange(ranges, assigned, minTicket, threshold) {
				winner = assigned
			}
		}
		if winner == 0 {
			winningTicket := minTicket + int64(gashaponRandom(seed, "stage", uint32(position))%uint64(threshold-minTicket+1))
			winner = ticketOwner(ranges, winningTicket)
		}
		ok, err := appendAward(&row.Prize, winner, specialLucky)
		if err != nil {
			return nil, err
		}
		if ok {
			row.Sent++
		}
	}

	// 终局：LAST / MVP / 剩余 LUCKY。
	if currentEnd >= pool.TotalTickets {
		mvpUsers := ticketMVPUsers(participants)
		for i := range prizes {
			row := &prizes[i]
			firstRemaining := true
			for row.Sent < row.Prize.Quantity {
				unit := row.Sent
				var winner int64
				switch row.Prize.SpecialKind {
				case specialLast:
					winner = order.UserID
				case specialMVP:
					if int(unit) < len(mvpUsers) {
						winner = mvpUsers[unit]
					}
				case specialLucky:
					if firstRemaining {
						if assigned := assignees[row.Prize.PrizeIndex]; assigned != 0 && participants[assigned] > 0 {
							winner = assigned
						}
					}
					if winner == 0 {
						winner = weightedTicketUser(participants, gashaponRandom(seed, "lucky", uint32(i)<<16|uint32(unit)))
					}
				}
				firstRemaining = false
				if winner == 0 {
					break
				}
				ok, err := appendAward(&row.Prize, winner, row.Prize.SpecialKind)
				if err != nil {
					return nil, err
				}
				if !ok {
					break
				}
				row.Sent++
			}
		}
	}
	return out, nil
}

func ticketUserTouchesRange(ranges []specialTicketRange, userID, minTicket, maxTicket int64) bool {
	for _, item := range ranges {
		if item.UserID == userID && item.End >= minTicket && item.Start <= maxTicket {
			return true
		}
	}
	return false
}

func ticketOwner(ranges []specialTicketRange, ticket int64) int64 {
	for _, item := range ranges {
		if ticket >= item.Start && ticket <= item.End {
			return item.UserID
		}
	}
	return 0
}

func ticketMVPUsers(participants map[int64]int32) []int64 {
	var max int32
	users := make([]int64, 0)
	for userID, count := range participants {
		if count > max {
			max, users = count, []int64{userID}
		} else if count == max {
			users = append(users, userID)
		}
	}
	sort.Slice(users, func(i, j int) bool { return users[i] < users[j] })
	return users
}

func weightedTicketUser(participants map[int64]int32, random uint64) int64 {
	users := make([]int64, 0, len(participants))
	var total uint64
	for userID, count := range participants {
		if count <= 0 {
			continue
		}
		users = append(users, userID)
		total += uint64(count)
	}
	sort.Slice(users, func(i, j int) bool { return users[i] < users[j] })
	if total == 0 {
		return 0
	}
	selected := random % total
	for _, userID := range users {
		weight := uint64(participants[userID])
		if selected < weight {
			return userID
		}
		selected -= weight
	}
	return 0
}

func gashaponRandom(seed []byte, domain string, index uint32) uint64 {
	hash := sha256.New()
	hash.Write(seed)
	hash.Write([]byte(domain))
	var encoded [4]byte
	binary.BigEndian.PutUint32(encoded[:], index)
	hash.Write(encoded[:])
	return binary.BigEndian.Uint64(hash.Sum(nil)[:8])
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
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())`,
		tenant, a.RequestID, a.PoolID, a.UserID, a.PrizeIndex, a.Unit, a.SpecialKind,
		a.PrizeKind, a.CashFen, a.PointsAmount, a.CouponTemplateNo, a.SkuID, AwardGrantPending).Error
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
