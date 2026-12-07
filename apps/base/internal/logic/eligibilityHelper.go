package logic

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"time"

	"lucky/apps/base/base"
	"lucky/apps/base/internal/svc"
	"lucky/pkg/utils/tenantctx"

	"gorm.io/gorm"
)

type eligibilityPolicyRow struct {
	ID             uint64    `gorm:"column:id"`
	TenantID       uint64    `gorm:"column:tenant_id"`
	Code           string    `gorm:"column:policy_code"`
	Name           string    `gorm:"column:name"`
	CurrentVersion uint64    `gorm:"column:current_version"`
	LatestVersion  uint64    `gorm:"column:latest_version"`
	CreatedAt      time.Time `gorm:"column:created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`
}

type eligibilityVersionRow struct {
	PolicyID      uint64     `gorm:"column:policy_id"`
	Version       uint64     `gorm:"column:version"`
	Scene         uint32     `gorm:"column:scene"`
	Status        uint32     `gorm:"column:status"`
	Combination   uint32     `gorm:"column:combination"`
	RequiredFacts string     `gorm:"column:required_facts"`
	ConfigHash    []byte     `gorm:"column:config_hash"`
	PublishedAt   *time.Time `gorm:"column:published_at"`
}

type eligibilityRuleRow struct {
	RuleID      string `gorm:"column:rule_id"`
	Expression  string `gorm:"column:expression"`
	FailureCode string `gorm:"column:failure_code"`
}

func eligibilityTenant(ctx context.Context) uint64 {
	if tenant, err := tenantctx.FromContext(ctx); err == nil && tenant > 0 {
		return uint64(tenant)
	}
	return 1
}

func eligibilityHash(scene, combination uint32, rules []*base.EligibilityRule, facts []string) []byte {
	payload := map[string]any{"scene": scene, "combination": combination, "rules": rules, "requiredFacts": facts}
	raw, _ := json.Marshal(payload)
	sum := sha256.Sum256(raw)
	return sum[:]
}

func hashString(hash []byte) string {
	return base64.StdEncoding.EncodeToString(hash)
}

func insertEligibilityRules(tx *gorm.DB, tenant, policyID, version uint64, rules []*base.EligibilityRule) error {
	for i, rule := range rules {
		if err := tx.Table("eligibility_policy_rules").Create(map[string]any{
			"policy_id": policyID, "policy_version": version, "rule_id": rule.RuleId,
			"expression": rule.Expression, "failure_code": rule.FailureCode,
			"sort_order": i, "tenant_id": tenant,
		}).Error; err != nil {
			return err
		}
	}
	return nil
}

func loadEligibilityRecord(ctx context.Context, svcCtx *svc.ServiceContext, tenant, policyID, version uint64) (*base.EligibilityPolicyRecord, error) {
	var policy eligibilityPolicyRow
	res := svcCtx.DB.WithContext(ctx).Table("eligibility_policies").
		Select("id, tenant_id, policy_code, name, current_version, latest_version, created_at, updated_at").
		Where("tenant_id = ? AND id = ?", tenant, policyID).
		Limit(1).
		Find(&policy)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	if version == 0 {
		version = policy.CurrentVersion
	}
	if version == 0 {
		version = policy.LatestVersion
	}
	var ver eligibilityVersionRow
	if err := svcCtx.DB.WithContext(ctx).Table("eligibility_policy_versions").
		Select("policy_id, version, scene, status, combination, required_facts, config_hash, published_at").
		Where("tenant_id = ? AND policy_id = ? AND version = ?", tenant, policyID, version).
		Limit(1).
		Find(&ver).Error; err != nil {
		return nil, err
	}
	var rules []eligibilityRuleRow
	_ = svcCtx.DB.WithContext(ctx).Table("eligibility_policy_rules").
		Select("rule_id, expression, failure_code").
		Where("tenant_id = ? AND policy_id = ? AND policy_version = ?", tenant, policyID, version).
		Order("sort_order").
		Scan(&rules).Error
	record := &base.EligibilityPolicyRecord{
		Policy: &base.EligibilityPolicy{
			PolicyId: policy.ID, TenantId: policy.TenantID, Code: policy.Code, Name: policy.Name,
			CurrentVersion: policy.CurrentVersion, LatestVersion: policy.LatestVersion,
		},
		PolicyVersion: &base.PolicyVersion{
			PolicyId: ver.PolicyID, Version: ver.Version, Status: base.PolicyStatus(ver.Status),
			Scene: base.EligibilityScene(ver.Scene), Combination: base.RuleCombination(ver.Combination),
			ConfigHash: ver.ConfigHash,
		},
	}
	_ = json.Unmarshal([]byte(ver.RequiredFacts), &record.PolicyVersion.RequiredFacts)
	for _, rule := range rules {
		record.PolicyVersion.Rules = append(record.PolicyVersion.Rules, &base.EligibilityRule{
			RuleId: rule.RuleID, Expression: rule.Expression, FailureCode: rule.FailureCode,
		})
	}
	return record, nil
}
