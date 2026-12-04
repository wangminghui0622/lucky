package kafka

// Outbox 表统一状态（*_outbox_events.status）。
const (
	OutboxStatusPending    int32 = iota // 0 待投递
	OutboxStatusProcessing              // 1 投递中/消费中
	OutboxStatusDone                    // 2 已完成
	OutboxStatusFailed                  // 3 最终失败
)
