package eligibility

import (
	"context"
	"encoding/base64"

	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/base/base"
	"lucky/pkg/utils/tenantctx"
)

func eligibilityTenant(ctx context.Context, requested int64) uint64 {
	if requested > 0 {
		return uint64(requested)
	}
	if tenant, err := tenantctx.FromContext(ctx); err == nil && tenant > 0 {
		return uint64(tenant)
	}
	return 1
}

func policyStatus(status base.PolicyStatus) string {
	switch status {
	case base.PolicyStatus_POLICY_STATUS_PUBLISHED:
		return "POLICY_STATUS_PUBLISHED"
	case base.PolicyStatus_POLICY_STATUS_RETIRED:
		return "POLICY_STATUS_RETIRED"
	default:
		return "POLICY_STATUS_DRAFT"
	}
}

func policyScene(scene base.EligibilityScene) string {
	switch scene {
	case base.EligibilityScene_ELIGIBILITY_SCENE_DISCOVER:
		return "ELIGIBILITY_SCENE_DISCOVER"
	case base.EligibilityScene_ELIGIBILITY_SCENE_DRAW:
		return "ELIGIBILITY_SCENE_DRAW"
	case base.EligibilityScene_ELIGIBILITY_SCENE_BOOK:
		return "ELIGIBILITY_SCENE_BOOK"
	case base.EligibilityScene_ELIGIBILITY_SCENE_VIEW:
		return "ELIGIBILITY_SCENE_VIEW"
	default:
		return "ELIGIBILITY_SCENE_UNSPECIFIED"
	}
}

func ruleCombination(combination base.RuleCombination) string {
	switch combination {
	case base.RuleCombination_RULE_COMBINATION_ANY:
		return "RULE_COMBINATION_ANY"
	case base.RuleCombination_RULE_COMBINATION_ALL:
		return "RULE_COMBINATION_ALL"
	default:
		return "RULE_COMBINATION_UNSPECIFIED"
	}
}

func toPolicyRecord(record *base.EligibilityPolicyRecord) types.EligibilityPolicyRecord {
	if record == nil {
		return types.EligibilityPolicyRecord{}
	}
	out := types.EligibilityPolicyRecord{
		Policy: types.EligibilityPolicy{
			PolicyId: record.Policy.PolicyId, TenantId: record.Policy.TenantId,
			Code: record.Policy.Code, Name: record.Policy.Name,
			CurrentVersion: record.Policy.CurrentVersion, LatestVersion: record.Policy.LatestVersion,
		},
		PolicyVersion: types.PolicyVersion{
			PolicyId: record.PolicyVersion.PolicyId, Version: record.PolicyVersion.Version,
			Status: policyStatus(record.PolicyVersion.Status), Scene: policyScene(record.PolicyVersion.Scene),
			Combination: ruleCombination(record.PolicyVersion.Combination), RequiredFacts: record.PolicyVersion.RequiredFacts,
			ConfigHash: base64.StdEncoding.EncodeToString(record.PolicyVersion.ConfigHash),
			Rules: make([]types.EligibilityRule, 0, len(record.PolicyVersion.Rules)),
		},
	}
	for _, rule := range record.PolicyVersion.Rules {
		out.PolicyVersion.Rules = append(out.PolicyVersion.Rules, types.EligibilityRule{
			RuleId: rule.RuleId, Expression: rule.Expression, FailureCode: rule.FailureCode,
		})
	}
	return out
}

func toBaseRules(rules []types.EligibilityRule) []*base.EligibilityRule {
	out := make([]*base.EligibilityRule, 0, len(rules))
	for _, rule := range rules {
		out = append(out, &base.EligibilityRule{
			RuleId: rule.RuleId, Expression: rule.Expression, FailureCode: rule.FailureCode,
		})
	}
	return out
}
