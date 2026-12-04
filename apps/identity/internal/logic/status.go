package logic

// 用户邀请记录状态（gacha_identity.user_invite_records.status）。
const (
	inviteRecordStatusPending  int32 = 0 // 0 待领取
	inviteRecordStatusRewarded int32 = 1 // 1 已发放
	inviteRecordStatusExpired  int32 = 2 // 2 已过期
)

// 控制台用户状态（gacha_identity.user_profiles.status）。
const (
	consoleUserStatusNormal   int32 = 1 // 1 正常
	consoleUserStatusDisabled int32 = 2 // 2 禁用
)
