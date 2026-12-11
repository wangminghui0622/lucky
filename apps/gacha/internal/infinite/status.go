package infinite

import infinitepb "lucky/apps/gacha/infinite"

// 无限赏池状态（infinite_pools.status）。
const (
	poolDraft   int32 = 0 // 0 DRAFT：草稿
	poolLive    int32 = 1 // 1 LIVE：已上架
	poolOffline int32 = 2 // 2 OFFLINE：已下架
	poolVoid    int32 = 3 // 3 VOID：已作废
)

// 无限赏订单状态（game_sessions.state / infinite_orders.status），与吉祥赏订单状态字典一致。
const (
	orderCreated  int32 = 0 // 0 CREATED：已创建
	orderReserved int32 = 1 // 1 RESERVED：已预占
	orderPaying   int32 = 2 // 2 PAYING：支付中
	orderPaid     int32 = 3 // 3 PAID：已支付
	orderDrawn    int32 = 4 // 4 DRAWN：已开奖
	orderGranted  int32 = 5 // 5 GRANTED：已履约
	orderClosed   int32 = 6 // 6 CLOSED：已关闭
	orderExpired  int32 = 7 // 7 EXPIRED：已过期
	orderRefunded int32 = 8 // 8 REFUNDED：已退款
	orderFailed   int32 = 9 // 9 FAILED：失败
)

// 库存模式（infinite_prizes.stock_mode）。
const (
	stockFinite    int32 = 1 // 1 FINITE：有限库存
	stockUnlimited int32 = 2 // 2 UNLIMITED：无限库存
)

// unlimitedDrawRemaining 是无限库存传给 drawengine 的非零哨兵值。
// 该模式按 weight 抽奖，不按 Remaining 加权，只需要保证 Remaining > 0。
const unlimitedDrawRemaining uint32 = 1_000_000

// 无限赏记录状态（infinite_records.status）。
const recordStatusDrawn int32 = 1 // 1 已开奖

// 奖品发放状态（infinite_awards.grant_status）。
const (
	awardPending int32 = 0 // 0 待发放
	awardGranted int32 = 1 // 1 已发放
	awardFailed  int32 = 2 // 2 发放失败
)

// 吉仓物品类型/状态（user_warehouse_items）。
const (
	warehouseItemBox           int32 = 2 // 2 宝箱
	warehouseStatusInWarehouse int32 = 1 // 1 在仓
)

// 宝箱模板状态（box_templates.status）。
const (
	boxDisabled int32 = 0 // 0 停用
	boxEnabled  int32 = 1 // 1 启用
)

// toProtoPoolStatus 把数据库 0 基赏池状态转换为 proto 1 基枚举。
func toProtoPoolStatus(status int32) infinitepb.PoolStatus {
	return infinitepb.PoolStatus(status + 1)
}

// fromProtoPoolStatus 把 proto 1 基赏池状态转换为数据库 0 基状态。
func fromProtoPoolStatus(status infinitepb.PoolStatus) int32 {
	return int32(status) - 1
}
