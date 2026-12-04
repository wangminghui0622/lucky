package logic

// 商品状态（gacha_catalog.products.status）。
const (
	productStatusDraft    int32 = 1 // 1 DRAFT：草稿
	productStatusActive   int32 = 2 // 2 ACTIVE：已上架
	productStatusArchived int32 = 3 // 3 ARCHIVED：已归档
)

// SKU 状态（gacha_catalog.skus.status）。
const (
	skuStatusDraft    int32 = 1 // 1 DRAFT：草稿
	skuStatusActive   int32 = 2 // 2 ACTIVE：已上架
	skuStatusArchived int32 = 3 // 3 ARCHIVED：已归档
)
