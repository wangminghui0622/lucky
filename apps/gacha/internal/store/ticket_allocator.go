package store

import (
	"context"
	"fmt"
	"sync"
	"time"

	"gorm.io/gorm"
)

// ticketCall 是一次全局票号分配请求。同一时刻的请求会合并进一个事务，
// 避免每个抽奖都对 gashapon_pools 同一行做一次串行提交。
type ticketCall struct {
	orderID int64
	done    chan error
}

type ticketBatch struct {
	mu      sync.Mutex
	running bool
	pending []*ticketCall
	store   *Store
}

// requestTicketRange 等待 order 所属赏池的全局连续票号区间分配完成。
func (s *Store) requestTicketRange(ctx context.Context, tenant, poolID, orderID int64) error {
	key := fmt.Sprintf("%d:%d", tenant, poolID)
	v, _ := s.ticketBatches.LoadOrStore(key, &ticketBatch{store: s})
	b := v.(*ticketBatch)
	call := &ticketCall{orderID: orderID, done: make(chan error, 1)}

	b.mu.Lock()
	b.pending = append(b.pending, call)
	start := !b.running
	if start {
		b.running = true
	}
	b.mu.Unlock()

	if start {
		go b.run(tenant, poolID)
	}
	select {
	case err := <-call.done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (b *ticketBatch) run(tenant, poolID int64) {
	for {
		b.mu.Lock()
		if len(b.pending) == 0 {
			b.running = false
			b.mu.Unlock()
			return
		}
		calls := b.pending
		b.pending = nil
		b.mu.Unlock()

		// 2ms 合并窗口：把同一波购买请求合成一次提交，票号仍按订单 ID 顺序分配。
		time.Sleep(2 * time.Millisecond)
		b.mu.Lock()
		calls = append(calls, b.pending...)
		b.pending = nil
		b.mu.Unlock()

		err := b.store.allocateTicketBatch(tenant, poolID, calls)
		for _, call := range calls {
			call.done <- err
		}
	}
}

type ticketOrderRow struct {
	ID          int64 `gorm:"column:id"`
	PoolID      int64 `gorm:"column:pool_id"`
	Count       int32 `gorm:"column:count"`
	TicketStart int64 `gorm:"column:ticket_start"`
	TicketEnd   int64 `gorm:"column:ticket_end"`
	Status      int32 `gorm:"column:status"`
}

func (s *Store) allocateTicketBatch(tenant, poolID int64, calls []*ticketCall) error {
	ids := make([]int64, 0, len(calls))
	seen := make(map[int64]struct{}, len(calls))
	for _, call := range calls {
		if _, ok := seen[call.orderID]; ok {
			continue
		}
		seen[call.orderID] = struct{}{}
		ids = append(ids, call.orderID)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 先锁赏池行，再以当前读锁住本批订单，确保多实例并发分配时
		// 不会基于过期快照重复分配票号而留下空洞。
		var pool struct {
			TicketNext   int64 `gorm:"column:ticket_next"`
			TotalTickets int64 `gorm:"column:total_tickets"`
		}
		res := tx.Raw(`SELECT ticket_next, total_tickets FROM gashapon_pools
			WHERE tenant_id = ? AND id = ? FOR UPDATE`, tenant, poolID).Scan(&pool)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		var rows []ticketOrderRow
		if err := tx.Raw(`SELECT id, pool_id, count, ticket_start, ticket_end, status
			FROM gashapon_orders WHERE tenant_id = ? AND id IN (?) ORDER BY id FOR UPDATE`, tenant, ids).Scan(&rows).Error; err != nil {
			return err
		}
		need := make([]ticketOrderRow, 0, len(rows))
		for _, row := range rows {
			if row.PoolID != poolID || row.TicketStart > 0 && row.TicketEnd >= row.TicketStart {
				continue
			}
			if row.Status == orderDrawn || row.Status == orderGranted {
				continue
			}
			need = append(need, row)
		}
		if len(need) == 0 {
			return nil
		}
		next := pool.TicketNext
		if next < 1 {
			next = 1
		}
		var total int64
		for _, row := range need {
			total += int64(row.Count)
		}
		if next+total-1 > pool.TotalTickets {
			return fmt.Errorf("%w: pool ticket exhausted", ErrConflict)
		}
		for _, row := range need {
			end := next + int64(row.Count) - 1
			upd := tx.Exec(`UPDATE gashapon_orders
				SET ticket_start = ?, ticket_end = ?, updated_at = NOW()
				WHERE tenant_id = ? AND id = ? AND ticket_start = 0`,
				next, end, tenant, row.ID)
			if upd.Error != nil {
				return upd.Error
			}
			if upd.RowsAffected != 1 {
				// 已被其他实例分配，不推进票号，避免产生空洞。
				continue
			}
			next = end + 1
		}
		return tx.Exec(`UPDATE gashapon_pools SET ticket_next = ?, updated_at = NOW()
			WHERE tenant_id = ? AND id = ?`, next, tenant, poolID).Error
	})
}
