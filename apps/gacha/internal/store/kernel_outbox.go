package store

import (
	"context"

	"lucky/pkg/utils/kernel"
)

// CompleteKernelOutbox 在业务消费成功后确认对应的 kernel_effects 发件箱记录。
func (s *Store) CompleteKernelOutbox(ctx context.Context, tenantID, id int64) error {
	return kernel.CompleteOutboxEffect(ctx, s.db, tenantID, id)
}

// RetryKernelOutboxConsume 记录 kernel_effects 消费失败并安排重试或最终失败。
func (s *Store) RetryKernelOutboxConsume(ctx context.Context, tenantID, id int64, attempts int32, errMsg string, final bool) error {
	return kernel.RetryOutboxEffectConsume(ctx, s.db, tenantID, id, attempts, errMsg, final)
}
