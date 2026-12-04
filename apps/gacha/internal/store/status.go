package store

// 奖品类型（gashapon_prizes / infinite_prizes / match_prizes 的 prize_kind）。
const (
	PrizeKindNone   int32 = 0 // 0 无奖品/谢谢参与
	PrizeKindCash   int32 = 1 // 1 现金
	PrizeKindPoints int32 = 2 // 2 积分
	PrizeKindCoupon int32 = 3 // 3 优惠券
	PrizeKindGoods  int32 = 4 // 4 商品
	PrizeKindBox    int32 = 5 // 5 宝箱
)

// 吉祥赏记录状态（gashapon_records.status）。
const GashaponRecordDrawn int32 = 1 // 1 已开奖

// 奖品发放状态（*_awards.grant_status）。
const (
	AwardGrantPending int32 = 0 // 0 待发放
	AwardGrantGranted int32 = 1 // 1 已发放
	AwardGrantFailed  int32 = 2 // 2 发放失败
)
