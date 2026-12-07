package logic

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"lucky/apps/base/base"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type riskInput struct {
	RequestID       string            `json:"request_id"`
	SceneCode       string            `json:"scene_code"`
	TenantID        uint64            `json:"tenant_id"`
	UserID          uint64            `json:"user_id"`
	DeviceID        uint64            `json:"device_id"`
	NumericFeatures map[string]int64  `json:"numeric_features"`
	Context         map[string]string `json:"context"`
}

type riskDecision struct {
	ID            string                  `json:"id"`
	Action        base.RiskDecisionAction `json:"action"`
	Score         int32                   `json:"score"`
	Reasons       []string                `json:"reasons"`
	PolicyID      string                  `json:"policy_id"`
	PolicyVersion uint32                  `json:"policy_version"`
	DecidedAt     time.Time               `json:"decided_at"`
}

type riskPolicyRuleRow struct {
	RuleID       string `gorm:"column:rule_id"`
	FeatureKey   string `gorm:"column:feature_key"`
	MinimumValue int64  `gorm:"column:minimum_value"`
	Action       uint32 `gorm:"column:action"`
	RiskScore    int32  `gorm:"column:risk_score"`
	ReasonCode   string `gorm:"column:reason_code"`
	SortOrder    int32  `gorm:"column:sort_order"`
}

type riskCanaryConfigRow struct {
	PolicyID              string `gorm:"column:policy_id"`
	PolicyVersion         uint32 `gorm:"column:policy_version"`
	PercentageBasisPoints uint16 `gorm:"column:percentage_basis_points"`
	Salt                  string `gorm:"column:salt"`
	Revision              uint64 `gorm:"column:revision"`
}

type riskShadowConfigRow struct {
	PolicyID      string `gorm:"column:policy_id"`
	PolicyVersion uint32 `gorm:"column:policy_version"`
	Revision      uint64 `gorm:"column:revision"`
}

type canaryComparison struct {
	PolicyID             string                  `json:"policy_id,omitempty"`
	PolicyVersion        uint32                  `json:"policy_version,omitempty"`
	Revision             uint64                  `json:"revision,omitempty"`
	Bucket               uint16                  `json:"bucket"`
	Percentage           uint16                  `json:"percentage_basis_points"`
	PrimaryPolicyID      string                  `json:"primary_policy_id,omitempty"`
	PrimaryPolicyVersion uint32                  `json:"primary_policy_version,omitempty"`
	PrimaryAction        base.RiskDecisionAction `json:"primary_action,omitempty"`
	Applied              bool                    `json:"applied"`
	ErrorCode            string                  `json:"error_code,omitempty"`
}

type shadowComparison struct {
	PolicyID      string                  `json:"policy_id"`
	PolicyVersion uint32                  `json:"policy_version"`
	Revision      uint64                  `json:"revision"`
	Action        base.RiskDecisionAction `json:"action,omitempty"`
	Score         int32                   `json:"score,omitempty"`
	Reasons       []string                `json:"reasons,omitempty"`
	SameAction    bool                    `json:"same_action"`
	ErrorCode     string                  `json:"error_code,omitempty"`
}

func riskDecisionID(in riskInput) string {
	h := sha256.New()
	_, _ = h.Write([]byte("luckybox.risk-decision.v3\x00"))
	for _, field := range []string{in.SceneCode, in.RequestID} {
		var length [4]byte
		binary.BigEndian.PutUint32(length[:], uint32(len(field)))
		_, _ = h.Write(length[:])
		_, _ = h.Write([]byte(field))
	}
	var subject [24]byte
	binary.BigEndian.PutUint64(subject[:8], in.TenantID)
	binary.BigEndian.PutUint64(subject[8:16], in.UserID)
	binary.BigEndian.PutUint64(subject[16:], in.DeviceID)
	_, _ = h.Write(subject[:])
	sum := h.Sum(nil)
	return fmt.Sprintf("risk_%x", sum[:16])
}

func riskRequestHash(in riskInput) string {
	raw, _ := json.Marshal(in)
	sum := sha256.Sum256(raw)
	return fmt.Sprintf("%x", sum[:])
}

func canaryBucket(scene, salt string, userID, deviceID uint64) (uint16, bool) {
	var kind byte
	var id uint64
	switch {
	case userID != 0:
		kind, id = 'u', userID
	case deviceID != 0:
		kind, id = 'd', deviceID
	default:
		return 0, false
	}
	h := sha256.New()
	_, _ = h.Write([]byte("luckybox.risk-canary.v1\x00"))
	for _, part := range []string{scene, salt} {
		var size [4]byte
		binary.BigEndian.PutUint32(size[:], uint32(len(part)))
		_, _ = h.Write(size[:])
		_, _ = h.Write([]byte(part))
	}
	_, _ = h.Write([]byte{kind})
	var subject [8]byte
	binary.BigEndian.PutUint64(subject[:], id)
	_, _ = h.Write(subject[:])
	sum := h.Sum(nil)
	return uint16(binary.BigEndian.Uint64(sum[:8]) % 10000), true
}

func evaluateRiskPolicy(ctx context.Context, tx *gorm.DB, tenant uint64, policyID string, version uint32, in riskInput) (riskDecision, error) {
	var rules []riskPolicyRuleRow
	if err := tx.WithContext(ctx).Table("risk_policy_rules").
		Select("rule_id, feature_key, minimum_value, action, risk_score, reason_code, sort_order").
		Where("tenant_id = ? AND policy_id = ? AND policy_version = ?", tenant, policyID, version).
		Order("sort_order, rule_id").
		Scan(&rules).Error; err != nil {
		return riskDecision{}, err
	}
	if len(rules) == 0 {
		return riskDecision{}, errors.New("risk policy has no rules")
	}
	decision := riskDecision{
		ID: riskDecisionID(in), Action: base.RiskDecisionAction_RISK_DECISION_ACTION_ALLOW,
		PolicyID: policyID, PolicyVersion: version, DecidedAt: time.Now().UTC(),
	}
	for _, rule := range rules {
		action := base.RiskDecisionAction(rule.Action)
		if action < base.RiskDecisionAction_RISK_DECISION_ACTION_ALLOW || action > base.RiskDecisionAction_RISK_DECISION_ACTION_DENY {
			return riskDecision{}, fmt.Errorf("invalid risk policy rule action: %s", rule.RuleID)
		}
		value, present := in.NumericFeatures[rule.FeatureKey]
		if !present || value < rule.MinimumValue {
			continue
		}
		if action > decision.Action {
			decision.Action = action
		}
		if rule.RiskScore > decision.Score {
			decision.Score = rule.RiskScore
		}
		decision.Reasons = append(decision.Reasons, rule.ReasonCode)
	}
	sort.Strings(decision.Reasons)
	return decision, nil
}

func loadRiskCanaryConfig(ctx context.Context, tx *gorm.DB, tenant uint64, scene string) (*riskCanaryConfigRow, error) {
	var row riskCanaryConfigRow
	res := tx.WithContext(ctx).Table("risk_canary_config AS c").
		Select("c.policy_id, c.policy_version, c.percentage_basis_points, c.salt, c.revision").
		Joins("JOIN risk_policy_versions p ON p.tenant_id = c.tenant_id AND p.policy_id = c.policy_id AND p.version = c.policy_version").
		Where("c.tenant_id = ? AND c.enabled = 1 AND c.scene_code IN (?, '*')", tenant, scene).
		Where("p.status = ? AND p.published_at IS NOT NULL AND p.scene_code IN (?, '*')",
			uint32(base.RiskPolicyStatus_RISK_POLICY_STATUS_CANARY), scene).
		Clauses(clause.OrderBy{Expression: clause.Expr{SQL: "(c.scene_code = ?) DESC, c.policy_version DESC", Vars: []any{scene}}}).
		Limit(1).
		Scan(&row)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &row, nil
}

func loadRiskShadowConfig(ctx context.Context, tx *gorm.DB, tenant uint64, scene string) (*riskShadowConfigRow, error) {
	var row riskShadowConfigRow
	res := tx.WithContext(ctx).Table("risk_shadow_config AS c").
		Select("c.policy_id, c.policy_version, c.revision").
		Joins("JOIN risk_policy_versions p ON p.tenant_id = c.tenant_id AND p.policy_id = c.policy_id AND p.version = c.policy_version").
		Where("c.tenant_id = ? AND c.enabled = 1 AND c.scene_code IN (?, '*')", tenant, scene).
		Where("p.status = ? AND p.published_at IS NOT NULL AND p.scene_code IN (?, '*')",
			uint32(base.RiskPolicyStatus_RISK_POLICY_STATUS_SHADOW), scene).
		Clauses(clause.OrderBy{Expression: clause.Expr{SQL: "(c.scene_code = ?) DESC, c.policy_version DESC", Vars: []any{scene}}}).
		Limit(1).
		Scan(&row)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &row, nil
}

func evaluateRiskCanary(ctx context.Context, tx *gorm.DB, tenant uint64, in riskInput, primary riskDecision) (riskDecision, json.RawMessage, error) {
	config, err := loadRiskCanaryConfig(ctx, tx, tenant, in.SceneCode)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return primary, nil, nil
	}
	if err != nil {
		blob, marshalErr := json.Marshal(canaryComparison{ErrorCode: "CANARY_CONFIG_FAILED"})
		return primary, blob, marshalErr
	}
	comparison := canaryComparison{
		PolicyID: config.PolicyID, PolicyVersion: config.PolicyVersion, Revision: config.Revision,
		Percentage: config.PercentageBasisPoints, PrimaryPolicyID: primary.PolicyID,
		PrimaryPolicyVersion: primary.PolicyVersion, PrimaryAction: primary.Action,
	}
	bucket, eligible := canaryBucket(in.SceneCode, config.Salt, in.UserID, in.DeviceID)
	comparison.Bucket = bucket
	switch {
	case config.PercentageBasisPoints > 10000 || strings.TrimSpace(config.Salt) == "":
		comparison.ErrorCode = "CANARY_CONFIG_INVALID"
	case !eligible:
		comparison.ErrorCode = "CANARY_SUBJECT_MISSING"
	case bucket < config.PercentageBasisPoints:
		candidate, evalErr := evaluateRiskPolicy(ctx, tx, tenant, config.PolicyID, config.PolicyVersion, in)
		if evalErr != nil {
			comparison.ErrorCode = "CANARY_EVALUATION_FAILED"
		} else {
			comparison.Applied = true
			blob, marshalErr := json.Marshal(comparison)
			return candidate, blob, marshalErr
		}
	}
	blob, marshalErr := json.Marshal(comparison)
	return primary, blob, marshalErr
}

func evaluateRiskShadow(ctx context.Context, tx *gorm.DB, tenant uint64, in riskInput, primary riskDecision) (json.RawMessage, error) {
	config, err := loadRiskShadowConfig(ctx, tx, tenant, in.SceneCode)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return json.Marshal(shadowComparison{ErrorCode: "SHADOW_CONFIG_FAILED"})
	}
	comparison := shadowComparison{PolicyID: config.PolicyID, PolicyVersion: config.PolicyVersion, Revision: config.Revision}
	if config.PolicyID == primary.PolicyID && config.PolicyVersion == primary.PolicyVersion {
		comparison.ErrorCode = "SAME_POLICY"
	} else if candidate, evalErr := evaluateRiskPolicy(ctx, tx, tenant, config.PolicyID, config.PolicyVersion, in); evalErr != nil {
		comparison.ErrorCode = "SHADOW_EVALUATION_FAILED"
	} else {
		comparison.Action = candidate.Action
		comparison.Score = candidate.Score
		comparison.Reasons = candidate.Reasons
		comparison.SameAction = candidate.Action == primary.Action
	}
	return json.Marshal(comparison)
}
