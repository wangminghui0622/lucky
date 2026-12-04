package logic

// 管理端批量作废赏池时使用的终态（各表 status 的 VOID 值）。
const (
	gashaponPoolVoidStatus int32 = 4 // 吉祥赏：gashapon_pools.status=4 VOID
	infinitePoolVoidStatus int32 = 3 // 无限赏：infinite_pools.status=3 VOID
	matchPoolVoidStatus    int32 = 3 // 对对碰：match_pools.status=3 VOID
)

// 图鉴集合状态（collection_sets.status）。
const (
	collectionSetActive   int64 = 1 // 1 进行中
	collectionSetFinished int64 = 2 // 2 已结束
	collectionSetOffline  int64 = 3 // 3 已下架
)

// 图鉴累计方式（collection_sets.accumulate_type）。
const (
	collectionAccumulatePermanent int64 = 1 // 1 永久累计
	collectionAccumulateTimed     int64 = 2 // 2 限时累计
)
