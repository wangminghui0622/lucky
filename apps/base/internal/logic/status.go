package logic

// 资格策略版本状态（gacha_base.eligibility_policy_versions.status）。
//
// 数据库从 1 开始计数，与 base.proto 的 PolicyStatus 枚举同值，
// 但这里仍单独定义数据库常量，避免把 proto 枚举直接当作库字段使用。
const (
	policyStatusDraft     uint32 = 1 // 1 DRAFT：草稿
	policyStatusPublished uint32 = 2 // 2 PUBLISHED：已发布
	policyStatusRetired   uint32 = 3 // 3 RETIRED：已退役（被新版本替代）
)

// 资格决策结果（gacha_base.eligibility_decision_logs.result）。
const (
	eligibilityDecisionRejected int32 = 0 // 0 拒绝
	eligibilityDecisionPassed   int32 = 1 // 1 通过
)

// 风控案件状态（gacha_base.risk_cases.status）。
const (
	riskCaseStatusNone      uint32 = 0 // 0 未创建（仅用于事件流起点）
	riskCaseStatusOpen      uint32 = 1 // 1 OPEN：待处理
	riskCaseStatusInReview  uint32 = 2 // 2 IN_REVIEW：已认领，处理中
	riskCaseStatusResolved  uint32 = 3 // 3 RESOLVED：已解决
	riskCaseStatusDismissed uint32 = 4 // 4 DISMISSED：已驳回
)

// 风控案件事件类型（gacha_base.risk_case_events.event_type）。
const (
	riskCaseEventTypeOpened    uint32 = 1 // 1 OPENED：案件创建
	riskCaseEventTypeClaimed   uint32 = 2 // 2 CLAIMED：认领
	riskCaseEventTypeResolved  uint32 = 3 // 3 RESOLVED：解决
	riskCaseEventTypeDismissed uint32 = 4 // 4 DISMISSED：驳回
)

// 风控决策动作（gacha_base.risk_cases.action）。
const (
	riskDecisionActionChallenge uint32 = 3 // 3 CHALLENGE：挑战/人工复核
)

// 风控规则启用标记（gacha_base.risk_rules.enabled）。
const (
	riskRuleDisabled int32 = 0 // 0 停用
	riskRuleEnabled  int32 = 1 // 1 启用
)
