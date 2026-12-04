package worker

import (
	"context"

	"lucky/apps/gacha/internal/store"

	"github.com/zeromicro/go-zero/core/logx"
)

// outboxOps 把“业务消费失败后如何重试/完成”从具体玩法处理逻辑里抽出来。
// 当前只有 Kafka 一种实现，保留适配层是为了让履约逻辑不直接依赖传输细节。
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
