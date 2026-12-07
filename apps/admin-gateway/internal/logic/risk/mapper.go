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
