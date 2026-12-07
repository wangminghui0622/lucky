package logic

import (
	"fmt"
	"time"

	"lucky/apps/base/base"

	"gorm.io/gorm"
)

// 资格事实值类型（eligibility_user_facts.value_type）
const (
	eligibilityFactInt    = 1
	eligibilityFactString = 2
	eligibilityFactBool   = 3
)

// 风控写入资格事实的键与有效期，与 server_v2 的风控事实 outbox 保持一致
const (
	riskFactAllowedKey     = "risk.allowed"
	riskFactDeviceTrustKey = "device.trust_level"
	riskFactAllowedTTL     = time.Minute
	riskFactDeviceTrustTTL = 5 * time.Minute
)

// upsertRiskEligibilityFacts 在风控决策事务内直接写入资格事实快照。
// 事实版本使用决策流水自增 ID；条件 upsert 保证旧决策不会覆盖新决策写入的事实。
func upsertRiskEligibilityFacts(tx *gorm.DB, tenant uint64, userID, deviceID int64, decision riskDecision, version uint64) error {
	if userID <= 0 || version == 0 {
		return nil
	}
	decidedAt := decision.DecidedAt.UTC()
	type factSnapshot struct {
		key         string
		valueType   int
		intValue    int64
		stringValue string
		boolValue   int
		expiresAt   time.Time
	}
	facts := []factSnapshot{{
		key:       riskFactAllowedKey,
		valueType: eligibilityFactBool,
		boolValue: int(boolInt(riskActionAllowed(decision.Action))),
		expiresAt: decidedAt.Add(riskFactAllowedTTL),
	}}
	if deviceID != 0 {
		facts = append(facts, factSnapshot{
			key:         riskFactDeviceTrustKey,
			valueType:   eligibilityFactString,
			stringValue: riskTrustLevel(decision.Action),
			expiresAt:   decidedAt.Add(riskFactDeviceTrustTTL),
		})
	}
	for _, fact := range facts {
		if err := tx.Exec(`INSERT INTO eligibility_user_facts
			(tenant_id, user_id, fact_key, value_type, int_value, string_value, bool_value, version, expires_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON DUPLICATE KEY UPDATE
			 value_type=IF(VALUES(version)>version,VALUES(value_type),value_type),
			 int_value=IF(VALUES(version)>version,VALUES(int_value),int_value),
			 string_value=IF(VALUES(version)>version,VALUES(string_value),string_value),
			 bool_value=IF(VALUES(version)>version,VALUES(bool_value),bool_value),
			 expires_at=IF(VALUES(version)>version,VALUES(expires_at),expires_at),
			 updated_at=IF(VALUES(version)>version,VALUES(updated_at),updated_at),
			 version=GREATEST(version,VALUES(version))`,
			tenant, userID, fact.key, fact.valueType, fact.intValue, fact.stringValue,
			fact.boolValue, version, fact.expiresAt, decidedAt).Error; err != nil {
			return fmt.Errorf("upsert risk eligibility fact %s: %w", fact.key, err)
		}
	}
	return nil
}

func riskActionAllowed(action base.RiskDecisionAction) bool {
	return action == base.RiskDecisionAction_RISK_DECISION_ACTION_ALLOW ||
		action == base.RiskDecisionAction_RISK_DECISION_ACTION_OBSERVE
}

func riskTrustLevel(action base.RiskDecisionAction) string {
	switch action {
	case base.RiskDecisionAction_RISK_DECISION_ACTION_ALLOW:
		return "trusted"
	case base.RiskDecisionAction_RISK_DECISION_ACTION_OBSERVE:
		return "observed"
	case base.RiskDecisionAction_RISK_DECISION_ACTION_CHALLENGE:
		return "challenged"
	case base.RiskDecisionAction_RISK_DECISION_ACTION_LIMIT:
		return "limited"
	case base.RiskDecisionAction_RISK_DECISION_ACTION_REVIEW:
		return "review"
	case base.RiskDecisionAction_RISK_DECISION_ACTION_DENY:
		return "denied"
	default:
		return "unknown"
	}
}
