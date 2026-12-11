package match

import matchpb "lucky/apps/gacha/match"

// 后台配置启停状态（match_global_rules / match_deck_templates / match_appearance_presets 的 status）。
const (
	MatchConfigDisabled int64 = 0 // 0 停用
	MatchConfigEnabled  int64 = 1 // 1 启用
)

// 外观类型（match_appearance_presets.appearance_type）。
const (
	MatchAppearanceFace int64 = 1 // 1 卡面
	MatchAppearanceBack int64 = 2 // 2 卡背
)

// 对对碰赏池状态（match_pools.status）。
const (
	MatchPoolDraft   int32 = 0 // 0 DRAFT：草稿
	MatchPoolLive    int32 = 1 // 1 LIVE：已上架
	MatchPoolOffline int32 = 2 // 2 OFFLINE：已下架
	MatchPoolVoid    int32 = 3 // 3 VOID：已作废
)

// 对对碰会话状态（game_sessions.state / match_sessions.state）。
const (
	MatchSessionAwaitingDestiny       int32 = 0 // 0 等待选择命定图案
	MatchSessionPlaying               int32 = 1 // 1 牌局进行中
	MatchSessionSettling              int32 = 2 // 2 结算中
	MatchSessionCompleted             int32 = 3 // 3 已完成
	MatchSessionExpired               int32 = 4 // 4 已过期/跳过
	MatchSessionAwaitingSecondDestiny int32 = 5 // 5 等待选择第二命定图案
)

// 对对碰回合状态（match_rounds.state）。
const (
	MatchRoundReady    int32 = 0 // 0 已发牌，等待操作
	MatchRoundPlaying  int32 = 1 // 1 进行中
	MatchRoundResolved int32 = 2 // 2 已结算
	MatchRoundSkipped  int32 = 3 // 3 已跳过
)

// 对对碰参与记录状态（match_records.status）。
const (
	MatchRecordPlaying   int32 = 0 // 0 进行中
	MatchRecordCompleted int32 = 1 // 1 已完成
	MatchRecordExpired   int32 = 2 // 2 已过期
)

// 对对碰结算状态（match_settlements.status）。
const (
	MatchSettlementCreated int32 = 0 // 0 已生成，等待发奖
	MatchSettlementGranted int32 = 1 // 1 已发放/无需发放
	MatchSettlementFailed  int32 = 2 // 2 发奖最终失败
)

// 对对碰奖品发放状态（match_awards.grant_status）。
const (
	MatchAwardPending int32 = 0 // 0 待发放
	MatchAwardGranted int32 = 1 // 1 已发放
	MatchAwardFailed  int32 = 2 // 2 发放失败
)

// toProtoPoolStatus 把数据库 0 基赏池状态转换为 proto 1 基枚举。
func toProtoPoolStatus(status int32) matchpb.PoolStatus {
	return matchpb.PoolStatus(status + 1)
}

// fromProtoPoolStatus 把 proto 1 基赏池状态转换为数据库 0 基状态。
func fromProtoPoolStatus(status matchpb.PoolStatus) int32 {
	return int32(status) - 1
}

// toProtoSessionState 把数据库会话状态转换为 proto 会话枚举。
func toProtoSessionState(status int32) matchpb.SessionState {
	switch status {
	case MatchSessionAwaitingDestiny:
		return matchpb.SessionState_SESSION_STATE_AWAITING_DESTINY
	case MatchSessionPlaying:
		return matchpb.SessionState_SESSION_STATE_PLAYING
	case MatchSessionSettling:
		return matchpb.SessionState_SESSION_STATE_SETTLING
	case MatchSessionCompleted:
		return matchpb.SessionState_SESSION_STATE_COMPLETED
	case MatchSessionExpired:
		return matchpb.SessionState_SESSION_STATE_EXPIRED
	case MatchSessionAwaitingSecondDestiny:
		return matchpb.SessionState_SESSION_STATE_AWAITING_SECOND_DESTINY
	default:
		return matchpb.SessionState_SESSION_STATE_UNSPECIFIED
	}
}

// toProtoRoundState 把数据库 0 基回合状态转换为 proto 1 基枚举。
func toProtoRoundState(status int32) matchpb.RoundState {
	return matchpb.RoundState(status + 1)
}
