package store

import (
	"context"
	"fmt"
	"time"

	"lucky/pkg/utils/kafka"
	"lucky/pkg/utils/kernel"
)

// outboxCleanupSpec 描述一张 outbox 表里不需要长期保留的“信息类”事件。
type outboxCleanupSpec struct {
	table    string
	infoType string
}

var outboxCleanupSpecs = []outboxCleanupSpec{
	{table: "gashapon_outbox_events", infoType: "draw.completed"},
	{table: "infinite_outbox_events", infoType: "infinite.draw.completed"},
	{table: "match_outbox_events", infoType: "match.final_settled"},
}

// CleanupOutbox 分批清理过期的 outbox 事件：
//   - 信息类事件没有消费者，超过保留期直接删除；
//   - 履约类事件只删除 DONE / FAILED，PENDING / PROCESSING 永不删除，避免丢失发奖。
func (s *Store) CleanupOutbox(ctx context.Context, cutoff time.Time, batch, maxBatches int) (int64, error) {
	if batch <= 0 || batch > 5000 {
		batch = 1000
	}
	if maxBatches <= 0 {
		maxBatches = 50
	}
	var total int64
	for _, spec := range outboxCleanupSpecs {
		for i := 0; i < maxBatches; i++ {
			res := s.db.WithContext(ctx).Exec(fmt.Sprintf(`DELETE FROM %s
				WHERE created_at < ? AND (status IN (?, ?) OR event_type = ?)
				LIMIT %d`, spec.table, batch), cutoff, kafka.OutboxStatusDone, kafka.OutboxStatusFailed, spec.infoType)
			if res.Error != nil {
				return total, res.Error
			}
			n := res.RowsAffected
			total += n
			if n < int64(batch) {
				break
			}
		}
	}
	kernelCleaned, err := kernel.CleanupOutboxEffects(ctx, s.db, cutoff, batch, maxBatches)
	if err != nil {
		return total, err
	}
	return total + kernelCleaned, nil
}
