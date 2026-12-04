package match

// 外观类型（gateway 调 gacha ListMemoryMatchAppearances 时使用）。
const (
	matchAppearanceFace int64 = 1 // 1 卡面
	matchAppearanceBack int64 = 2 // 2 卡背
)

// 小程序奖品类型：商品在 proto 中是 4 GOODS，前端展示用 5。
const matchPrizeKindGoodsUI int32 = 5

// 外观启用状态。
const matchAppearanceEnabled int64 = 1 // 1 启用

// 小程序展示用的对对碰结算状态。
const matchSettlementGranted int32 = 1 // 1 已发放

// 小程序展示用的对对碰会话状态，与 match.proto 的 SessionState 分开。
const (
	matchUIStateDefault               int32 = 1 // 1 未知/默认
	matchUIStateAwaitingDestiny       int32 = 2 // 2 等待选择命定图案
	matchUIStateAwaitingSecondDestiny int32 = 3 // 3 等待选择第二命定图案
	matchUIStatePlaying               int32 = 4 // 4 牌局进行中
	matchUIStateCompleted             int32 = 6 // 6 已完成
	matchUIStateExpired               int32 = 7 // 7 已过期
)
