package logic

// 任务计划版本状态（gacha_ops.task_plan_version.status）。
const (
	taskPlanVersionStatusDraft     int32 = 1 // 1 DRAFT：草稿
	taskPlanVersionStatusPublished int32 = 2 // 2 PUBLISHED：已发布
	taskPlanVersionStatusRetired   int32 = 3 // 3 RETIRED：已退役
)

// 交易订单支付状态（gacha_trade.orders.payment_status）。
// 任务域只读取已支付订单来统计会员累计消费，因此仅定义本域用到的值。
const (
	tradePaymentStatusPaid int32 = 2 // 2 PAID：已支付
)

// 通行证高级线解锁标记（gacha_task.task_pass_progress.premium）。
const (
	taskPassPremiumLocked   uint32 = 0 // 0 未解锁
	taskPassPremiumUnlocked uint32 = 1 // 1 已解锁
)
