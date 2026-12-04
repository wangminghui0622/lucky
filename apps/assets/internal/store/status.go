package store

// 钱包冻结单状态（wallet_holds.status）。
const (
	HoldStatusHeld     int32 = iota + 1 // 1 已冻结，等待捕获或释放
	HoldStatusCaptured                  // 2 已捕获，资金已实际扣除
	HoldStatusReleased                  // 3 已释放，资金回到可用余额
	HoldStatusExpired                   // 4 已过期
)

// 钱包流水方向（wallet_ledgers.direction）。
const (
	LedgerDirectionCredit  int32 = iota + 1 // 1 入账
	LedgerDirectionDebit                    // 2 出账
	LedgerDirectionHold                     // 3 冻结
	LedgerDirectionRelease                  // 4 解冻
	LedgerDirectionCapture                  // 5 捕获
)

// 支付单状态（payment_orders.status）。
const (
	PaymentOrderCreated   int32 = iota // 0 已创建，等待支付
	PaymentOrderPaying                 // 1 支付中
	PaymentOrderPaid                   // 2 已支付
	PaymentOrderFailed                 // 3 支付失败
	PaymentOrderClosed                 // 4 已关闭
	PaymentOrderRefunding              // 5 退款中
	PaymentOrderRefunded               // 6 已退款
)

// 支付回调状态（payment_callbacks.status）。
const (
	PaymentCallbackReceived  int32 = iota // 0 已接收
	PaymentCallbackProcessed              // 1 已处理
	PaymentCallbackIgnored                // 2 已忽略
	PaymentCallbackRejected               // 3 已拒绝
)

// 退款单状态（refunds.status）。
const (
	RefundCreated    int32 = iota // 0 已创建
	RefundProcessing              // 1 处理中
	RefundSucceeded               // 2 成功
	RefundFailed                  // 3 失败
)

// 钱包类型（wallet_accounts.wallet_kind）。
const (
	WalletKindCash             int32 = 1 // 1 现金
	WalletKindBonus            int32 = 2 // 2 赠送金
	WalletKindPoints           int32 = 3 // 3 积分
	WalletKindFortune          int32 = 4 // 4 吉祥值
	WalletKindPlatformCurrency int32 = 5 // 5 平台币
)
