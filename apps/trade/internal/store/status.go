package store

// 交易订单状态（gacha_trade.orders.order_status）。
//
// 数据库使用 0 基，trade.proto 的 OrderStatus 枚举使用 1 基，
// 两者转换时统一加 1，避免在业务代码里散落魔法数字。
const (
	OrderStatusCreated  int32 = iota // 0 已创建，尚未预占库存
	OrderStatusReserved              // 1 已预占库存
	OrderStatusPaying                // 2 支付处理中
	OrderStatusPaid                  // 3 已支付
	OrderStatusDrawn                 // 4 已开奖
	OrderStatusGranted               // 5 已履约完成
	OrderStatusClosed                // 6 已关闭
	OrderStatusExpired               // 7 已过期
	OrderStatusRefunded              // 8 已退款
	OrderStatusFailed                // 9 失败
)

// 交易支付状态（gacha_trade.orders.payment_status）。
//
// 数据库使用 0 基，trade.proto 的 PaymentStatus 枚举使用 1 基。
const (
	PaymentStatusUnpaid    int32 = iota // 0 未支付
	PaymentStatusPaying                 // 1 支付中
	PaymentStatusPaid                   // 2 已支付
	PaymentStatusRefunding              // 3 退款中
	PaymentStatusRefunded               // 4 已退款
	PaymentStatusClosed                 // 5 已关闭
)

// 交易玩法模式（gacha_trade.orders.mode）。
const (
	ModeGashapon int32 = 1 // 1 吉祥赏
	ModeInfinite int32 = 2 // 2 无限赏
	ModeMatch    int32 = 3 // 3 对对碰
)

// 购买数量上限，与 gateway / gacha 的校验保持一致。
const MaxPurchaseCount int32 = 100
