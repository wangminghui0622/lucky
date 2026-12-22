package logic

// 状态字段未指定值（proto 默认值 0）。
const (
	// StatusUnspecified 请求未指定状态；列表筛选表示不按状态过滤，关闭发货单表示使用默认关闭状态。
	StatusUnspecified = 0
)

// 任务计划版本状态（task_plan_version.status）。DB 值与 proto 枚举编号一致，但这里独立定义，禁止用 proto 枚举代替 DB 值。
const (
	// TaskPlanVersionStatusDraft 草稿。
	TaskPlanVersionStatusDraft = 1
	// TaskPlanVersionStatusPublished 已发布。
	TaskPlanVersionStatusPublished = 2
	// TaskPlanVersionStatusRetired 已退役（被新发布版本替代）。
	TaskPlanVersionStatusRetired = 3
)

// 任务计划发布审批状态（task_plan_publication_approval.status）。
const (
	// TaskPlanPublicationStatusPending 待审批。
	TaskPlanPublicationStatusPending = 1
	// TaskPlanPublicationStatusApproved 已批准。
	TaskPlanPublicationStatusApproved = 2
)

// 报表看板状态与版本（reporting_dashboard.status / version）。
const (
	// DashboardStatusDraft 草稿。
	DashboardStatusDraft = 1
	// DashboardStatusPublished 已发布。
	DashboardStatusPublished = 2
	// DashboardStatusArchived 已归档。
	DashboardStatusArchived = 3
	// DashboardInitialVersion 新建看板的初始乐观锁版本。
	DashboardInitialVersion = 1
)

// 报表指标定义状态（reporting_metric_definition.status）。
const (
	// ReportingMetricStatusEnabled 启用。
	ReportingMetricStatusEnabled = 1
	// ReportingMetricStatusDisabled 停用。
	ReportingMetricStatusDisabled = 0
)

// 下载中心导出任务状态（export_task.status）。
const (
	// ExportTaskStatusPending 待执行。
	ExportTaskStatusPending = 1
	// ExportTaskStatusRunning 执行中。
	ExportTaskStatusRunning = 2
	// ExportTaskStatusSuccess 成功。
	ExportTaskStatusSuccess = 3
	// ExportTaskStatusFailed 失败。
	ExportTaskStatusFailed = 4
	// ExportTaskStatusExpired 已过期。
	ExportTaskStatusExpired = 5
)

// 后台发货订单状态（admin_shipment_orders.status）。
const (
	// ShipmentOrderStatusPendingPayment 待付款。
	ShipmentOrderStatusPendingPayment = 1
	// ShipmentOrderStatusPendingFinal 待支付尾款。
	ShipmentOrderStatusPendingFinal = 2
	// ShipmentOrderStatusPendingShipment 待发货。
	ShipmentOrderStatusPendingShipment = 3
	// ShipmentOrderStatusPendingReceipt 待收货。
	ShipmentOrderStatusPendingReceipt = 4
	// ShipmentOrderStatusCompleted 已完成。
	ShipmentOrderStatusCompleted = 5
	// ShipmentOrderStatusClosed 已关闭。
	ShipmentOrderStatusClosed = 6
	// ShipmentOrderStatusUserClosed 用户关闭。
	ShipmentOrderStatusUserClosed = 7
	// ShipmentOrderStatusPreparing 备货中。
	ShipmentOrderStatusPreparing = 8
)

// 后台退款订单状态（admin_refund_orders.status）。
const (
	// RefundOrderStatusPending 待审核。
	RefundOrderStatusPending = 1
	// RefundOrderStatusApproved 审核通过。
	RefundOrderStatusApproved = 2
	// RefundOrderStatusSuccess 已成功。
	RefundOrderStatusSuccess = 3
	// RefundOrderStatusRejected 已驳回。
	RefundOrderStatusRejected = 4
	// RefundOrderStatusException 退款异常。
	RefundOrderStatusException = 5
	// RefundOrderStatusManual 人工处理。
	RefundOrderStatusManual = 6
)

// 后台充值订单状态（admin_recharge_orders.status）。
const (
	// RechargeOrderStatusInit 初始化。
	RechargeOrderStatusInit = 1
	// RechargeOrderStatusException 异常。
	RechargeOrderStatusException = 2
	// RechargeOrderStatusCanceled 已取消。
	RechargeOrderStatusCanceled = 3
	// RechargeOrderStatusCompleted 已完成。
	RechargeOrderStatusCompleted = 4
	// RechargeOrderStatusClosed 已关闭。
	RechargeOrderStatusClosed = 5
	// RechargeOrderStatusFailed 失败。
	RechargeOrderStatusFailed = 6
	// RechargeOrderStatusRefunding 退款中。
	RechargeOrderStatusRefunding = 7
	// RechargeOrderStatusRefundException 退款异常。
	RechargeOrderStatusRefundException = 8
	// RechargeOrderStatusRefunded 退款完成。
	RechargeOrderStatusRefunded = 9
	// RechargeOrderStatusRefundFailed 退款失败。
	RechargeOrderStatusRefundFailed = 10
	// RechargeOrderStatusForceRefunding 被迫退款中。
	RechargeOrderStatusForceRefunding = 11
	// RechargeOrderStatusForceRefundException 被迫退款异常。
	RechargeOrderStatusForceRefundException = 12
	// RechargeOrderStatusForceRefunded 被迫退款完成。
	RechargeOrderStatusForceRefunded = 13
	// RechargeOrderStatusForceRefundFailed 被迫退款失败。
	RechargeOrderStatusForceRefundFailed = 14
)

// 用户背包物品状态（admin_user_bag_items.status）。
const (
	// UserBagItemStatusInStock 在库存。
	UserBagItemStatusInStock = 1
	// UserBagItemStatusRecycled 已回收。
	UserBagItemStatusRecycled = 2
	// UserBagItemStatusShipped 已发货。
	UserBagItemStatusShipped = 3
)

// 钱包重置配置开关状态（wallet_reset_config.enabled）。
const (
	// WalletResetEnabled 启用。
	WalletResetEnabled = 1
	// WalletResetDisabled 停用。
	WalletResetDisabled = 0
)

// 跨域报表查询使用的 DB 状态值。各库均为 0 基或独立编号，禁止用 proto 枚举值替代。
const (
	// TradeOrderPaymentStatusPaid gacha_trade.orders.payment_status=2，已支付。
	TradeOrderPaymentStatusPaid = 2
	// TradeOrderStatusPaid gacha_trade.orders.order_status=3，已支付。
	TradeOrderStatusPaid = 3
	// TradeOrderStatusDrawn gacha_trade.orders.order_status=4，已抽赏。
	TradeOrderStatusDrawn = 4
	// TradeOrderStatusGranted gacha_trade.orders.order_status=5，已发放。
	TradeOrderStatusGranted = 5
	// AssetsPaymentOrderStatusPaid gacha_assets.payment_orders.status=2，已支付。
	AssetsPaymentOrderStatusPaid = 2
	// AssetsPaymentOrderStatusRefunded gacha_assets.payment_orders.status=6，已退款。
	AssetsPaymentOrderStatusRefunded = 6
	// AssetsRefundStatusSucceeded gacha_assets.refunds.status=2，退款成功。
	AssetsRefundStatusSucceeded = 2
	// GashaponRecordStatusDrawn gacha_play.gashapon_records.status=1，已抽赏。
	GashaponRecordStatusDrawn = 1
	// InfiniteRecordStatusDrawn gacha_play.infinite_records.status=1，已抽赏。
	InfiniteRecordStatusDrawn = 1
)
