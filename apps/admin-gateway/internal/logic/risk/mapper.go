package risk

import (
	"strconv"
	"strings"

	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/base/base"
)

func toRiskCaseSummary(row *base.RiskCaseSummary) types.RiskCaseSummary {
	return types.RiskCaseSummary{
		CaseId: row.CaseId, DecisionId: row.DecisionId, SceneCode: row.SceneCode,
		UserId: strconv.FormatUint(row.UserId, 10), DeviceId: strconv.FormatUint(row.DeviceId, 10),
		Action: row.Action.String(), RiskScore: row.RiskScore, Status: row.Status.String(),
		AssignedActorId:     strconv.FormatUint(row.AssignedActorId, 10),
		CreatedAtUnixMillis: formatRiskMillis(row.CreatedAtUnixMillis),
	}
}

func toRiskTransition(row *base.RiskCaseTransition) types.RiskCaseTransition {
	return types.RiskCaseTransition{
		CaseId: row.CaseId, Status: row.Status.String(), ActorId: strconv.FormatUint(row.ActorId, 10),
		OccurredAtUnixMillis: formatRiskMillis(row.OccurredAtUnixMillis),
	}
}

func toRiskRule(row *base.RiskRule) types.RiskRule {
	return types.RiskRule{
		Id: row.Id, RuleNo: row.RuleNo, Scene: row.Scene, FactKey: row.FactKey,
		Op: row.Op, ExpectedValue: row.ExpectedValue, Severity: row.Severity,
		Action:              row.Action.String(),
		Enabled:             row.Enabled,
		CreatedAtUnixMillis: row.CreatedAtUnixMillis,
		UpdatedAtUnixMillis: row.UpdatedAtUnixMillis,
	}
}

func parseRiskPolicyStatus(raw string) base.RiskPolicyStatus {
	value := strings.ToUpper(strings.TrimSpace(raw))
	value = strings.TrimPrefix(value, "RISK_POLICY_STATUS_")
	switch value {
	case "DRAFT":
		return base.RiskPolicyStatus_RISK_POLICY_STATUS_DRAFT
	case "PRIMARY":
		return base.RiskPolicyStatus_RISK_POLICY_STATUS_PRIMARY
	case "SHADOW":
		return base.RiskPolicyStatus_RISK_POLICY_STATUS_SHADOW
	case "CANARY":
		return base.RiskPolicyStatus_RISK_POLICY_STATUS_CANARY
	default:
		return base.RiskPolicyStatus_RISK_POLICY_STATUS_UNSPECIFIED
	}
}

func toRiskPolicyItem(policy *base.RiskPolicyVersion) types.RiskPolicyVersionItem {
	if policy == nil {
		return types.RiskPolicyVersionItem{}
	}
	out := types.RiskPolicyVersionItem{
		PolicyId: policy.PolicyId, Version: policy.Version, SceneCode: policy.SceneCode,
		Status: policy.Status.String(), CreatedAtUnixMillis: policy.CreatedAtUnixMillis,
		PublishedAtUnixMillis: policy.PublishedAtUnixMillis,
		Rules:                 make([]types.RiskPolicyRuleItem, 0, len(policy.Rules)),
	}
	for _, rule := range policy.Rules {
		out.Rules = append(out.Rules, types.RiskPolicyRuleItem{
			RuleId: rule.RuleId, FeatureKey: rule.FeatureKey, MinimumValue: rule.MinimumValue,
			Action: rule.Action.String(), RiskScore: rule.RiskScore, ReasonCode: rule.ReasonCode,
			SortOrder: rule.SortOrder,
		})
	}
	return out
}

func toRiskPolicyRules(items []types.RiskPolicyRuleItem) []*base.RiskPolicyRule {
	out := make([]*base.RiskPolicyRule, 0, len(items))
	for _, item := range items {
		out = append(out, &base.RiskPolicyRule{
			RuleId: item.RuleId, FeatureKey: item.FeatureKey, MinimumValue: item.MinimumValue,
			Action: parseRiskAction(item.Action), RiskScore: item.RiskScore,
			ReasonCode: item.ReasonCode, SortOrder: item.SortOrder,
		})
	}
	return out
}

func toRiskCanaryConfigItem(config *base.RiskCanaryConfig) types.RiskCanaryConfigItem {
	if config == nil {
		return types.RiskCanaryConfigItem{}
	}
	return types.RiskCanaryConfigItem{
		SceneCode: config.SceneCode, PolicyId: config.PolicyId, PolicyVersion: config.PolicyVersion,
		PercentageBasisPoints: config.PercentageBasisPoints, Salt: config.Salt, Enabled: config.Enabled,
		Revision: config.Revision, UpdatedAtUnixMillis: config.UpdatedAtUnixMillis,
	}
}

func toRiskShadowConfigItem(config *base.RiskShadowConfig) types.RiskShadowConfigItem {
	if config == nil {
		return types.RiskShadowConfigItem{}
	}
	return types.RiskShadowConfigItem{
		SceneCode: config.SceneCode, PolicyId: config.PolicyId, PolicyVersion: config.PolicyVersion,
		Enabled: config.Enabled, Revision: config.Revision, UpdatedAtUnixMillis: config.UpdatedAtUnixMillis,
	}
}

func toRiskDecisionItem(item *base.RiskDecisionItem) types.RiskDecisionItem {
	if item == nil {
		return types.RiskDecisionItem{}
	}
	return types.RiskDecisionItem{
		DecisionId: item.DecisionId, RequestId: item.RequestId, SceneCode: item.SceneCode,
		UserId: item.UserId, DeviceId: item.DeviceId, Action: item.Action.String(),
		RiskScore: item.RiskScore, ReasonCodes: item.ReasonCodes, PolicyId: item.PolicyId,
		PolicyVersion: item.PolicyVersion, CanaryJson: item.CanaryJson, ShadowJson: item.ShadowJson,
		DecidedAtUnixMillis: item.DecidedAtUnixMillis,
	}
}

func parseRiskAction(raw string) base.RiskDecisionAction {
	value := strings.ToUpper(strings.TrimSpace(raw))
	value = strings.TrimPrefix(value, "RISK_DECISION_ACTION_")
	switch value {
	case "":
		return base.RiskDecisionAction_RISK_DECISION_ACTION_UNSPECIFIED
	case "ALLOW":
		return base.RiskDecisionAction_RISK_DECISION_ACTION_ALLOW
	case "OBSERVE":
		return base.RiskDecisionAction_RISK_DECISION_ACTION_OBSERVE
	case "CHALLENGE":
		return base.RiskDecisionAction_RISK_DECISION_ACTION_CHALLENGE
	case "LIMIT":
		return base.RiskDecisionAction_RISK_DECISION_ACTION_LIMIT
	case "REVIEW":
		return base.RiskDecisionAction_RISK_DECISION_ACTION_REVIEW
	case "DENY":
		return base.RiskDecisionAction_RISK_DECISION_ACTION_DENY
	default:
		return base.RiskDecisionAction_RISK_DECISION_ACTION_UNSPECIFIED
	}
}

func formatRiskMillis(value int64) string {
	if value <= 0 {
		return "0"
	}
	return strconv.FormatInt(value, 10)
}

func parseRiskStatus(value string) base.RiskCaseStatus {
	switch value {
	case "RISK_CASE_STATUS_RESOLVED", "3":
		return base.RiskCaseStatus_RISK_CASE_STATUS_RESOLVED
	case "RISK_CASE_STATUS_DISMISSED", "4":
		return base.RiskCaseStatus_RISK_CASE_STATUS_DISMISSED
	case "RISK_CASE_STATUS_IN_REVIEW", "2":
		return base.RiskCaseStatus_RISK_CASE_STATUS_IN_REVIEW
	case "RISK_CASE_STATUS_OPEN", "1":
		return base.RiskCaseStatus_RISK_CASE_STATUS_OPEN
	default:
		return base.RiskCaseStatus_RISK_CASE_STATUS_UNSPECIFIED
	}
}
