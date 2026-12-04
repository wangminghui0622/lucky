package worker

import (
	"context"

	"lucky/apps/gacha/internal/store"

	"github.com/zeromicro/go-zero/core/logx"
)

// outboxOps 把“业务消费失败后如何重试/完成”从具体玩法处理逻辑里抽出来。
// DB worker 和 Kafka consumer 复用同一套履约逻辑，只是 outbox 状态更新方式不同。
type outboxOps struct {
	retry      func(ctx context.Context, tenantID, id int64, attempts int32, errMsg string, final bool) error
	complete   func(ctx context.Context, tenantID, id int64) error
	deadLetter func(ctx context.Context, errMsg string) error
}

func (o outboxOps) deadLetterIfFinal(ctx context.Context, final bool, errMsg string) {
	if !final || o.deadLetter == nil {
		return
	}
	if err := o.deadLetter(ctx, errMsg); err != nil {
		logx.Errorf("dead-letter outbox event: %v", err)
	}
}

func dbGashaponOps(s *store.Store) outboxOps {
	return outboxOps{
		retry: func(ctx context.Context, tenantID, id int64, attempts int32, errMsg string, final bool) error {
			return s.RetryOutbox(ctx, tenantID, id, attempts, errMsg, final)
		},
		complete: func(ctx context.Context, tenantID, id int64) error {
			return s.CompleteOutbox(ctx, tenantID, id)
		},
	}
}

func dbInfiniteOps(s *store.Store) outboxOps {
	return outboxOps{
		retry: func(ctx context.Context, tenantID, id int64, attempts int32, errMsg string, final bool) error {
			return s.RetryInfiniteOutbox(ctx, tenantID, id, attempts, errMsg, final)
		},
		complete: func(ctx context.Context, tenantID, id int64) error {
			return s.CompleteInfiniteOutbox(ctx, tenantID, id)
		},
	}
}

func dbMatchOps(s *store.Store) outboxOps {
	return outboxOps{
		retry: func(ctx context.Context, tenantID, id int64, attempts int32, errMsg string, final bool) error {
			status := 0
			if final {
				status = 3
			}
			return s.DB().WithContext(ctx).Exec(`UPDATE match_outbox_events
				SET status=?, last_error=?, next_at=DATE_ADD(NOW(), INTERVAL 5 SECOND), updated_at=NOW()
				WHERE tenant_id=? AND id=?`,
				status, truncate(errMsg, 500), tenantID, id).Error
		},
		complete: func(ctx context.Context, tenantID, id int64) error {
			return s.DB().WithContext(ctx).Exec(`UPDATE match_outbox_events
				SET status=2, last_error='', updated_at=NOW()
				WHERE tenant_id=? AND id=?`, tenantID, id).Error
		},
	}
}

func kafkaOps(s *store.Store, table string, deadLetter func(ctx context.Context, errMsg string) error) outboxOps {
	return outboxOps{
		retry: func(ctx context.Context, tenantID, id int64, attempts int32, errMsg string, final bool) error {
			return s.RetryKafkaOutboxConsume(ctx, table, tenantID, id, attempts, errMsg, final)
		},
		complete: func(ctx context.Context, tenantID, id int64) error {
			return s.CompleteKafkaOutbox(ctx, table, tenantID, id)
		},
		deadLetter: deadLetter,
	}
}
