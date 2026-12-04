package logic

// 营销域数据库状态值。
//
// 注意：这些常量对应 script/sqls/06_marketing.sql 中的 tinyint 字段，
// 与 protobuf 枚举不是同一套取值（部分数据库状态从 0 开始，proto 枚举从 1 开始），
// 禁止用 proto 枚举值替代数据库状态值。

// campaigns.status：活动启用状态。
const (
	campaignStatusInactive = 0 // 停用
	campaignStatusActive   = 1 // 启用
)

// campaign_versions.state：活动版本状态。
const (
	campaignVersionStateNone      = 0 // 无版本（LEFT JOIN 未命中时的占位值）
	campaignVersionStateDraft     = 1 // 草稿
	campaignVersionStatePublished = 2 // 已发布
)

// coupon_templates.status：券模板状态。
const (
	couponTemplateStatusDraft     = 0 // 草稿
	couponTemplateStatusPublished = 1 // 已发布
	couponTemplateStatusSuspended = 2 // 已停用
)

// user_coupons.status：用户券状态。
const (
	userCouponStatusAvailable = 1 // 可用
	userCouponStatusLocked    = 2 // 已锁定
	userCouponStatusUsed      = 3 // 已使用
	userCouponStatusExpired   = 4 // 已过期
)

// coupon_ledger.before_status/after_status：非用户券事件的哨兵值。
const couponLedgerStatusNone = 0 // 纯库存流水，不对应用户券状态

// campaign_box_entitlements.status：活动宝箱资格状态。
const (
	campaignBoxEntitlementStatusAvailable = 1 // 可用
	campaignBoxEntitlementStatusLocked    = 2 // 已锁定
	campaignBoxEntitlementStatusUsed      = 3 // 已使用
)

// quote_locks.status：报价锁状态。
const (
	quoteStatusOpen     = 1 // 待锁定
	quoteStatusLocked   = 2 // 已锁定
	quoteStatusUsed     = 3 // 已使用
	quoteStatusReleased = 4 // 已释放
	quoteStatusExpired  = 5 // 已过期
)

// loyalty_offset_config.status：积分抵扣配置状态。
const (
	loyaltyOffsetConfigStatusDisabled = 0 // 停用
	loyaltyOffsetConfigStatusEnabled  = 1 // 启用
)

// campaign_prize_grants.status：活动奖品发放状态。
const (
	campaignPrizeGrantStatusPending = 0 // 待发放
	campaignPrizeGrantStatusGranted = 1 // 已发放
)

// campaign_redemption_codes.status：兑换码状态。
const (
	campaignRedemptionCodeStatusDisabled = 0 // 停用
	campaignRedemptionCodeStatusEnabled  = 1 // 启用
)
