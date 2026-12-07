package logic

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"lucky/apps/base/base"
)

type riskRuleAdminRow struct {
	ID            int64     `gorm:"column:id"`
	RuleNo        string    `gorm:"column:rule_no"`
	Scene         string    `gorm:"column:scene"`
	FactKey       string    `gorm:"column:fact_key"`
	Op            string    `gorm:"column:op"`
	ExpectedValue string    `gorm:"column:expected_value"`
	Severity      string    `gorm:"column:severity"`
	Action        uint32    `gorm:"column:action"`
	Enabled       int32     `gorm:"column:enabled"`
	CreatedAt     time.Time `gorm:"column:created_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at"`
}

func toRiskRuleProto(row riskRuleAdminRow) *base.RiskRule {
	return &base.RiskRule{
		Id: row.ID, RuleNo: row.RuleNo, Scene: row.Scene, FactKey: row.FactKey,
		Op: row.Op, ExpectedValue: row.ExpectedValue, Severity: row.Severity,
		Action:              base.RiskDecisionAction(row.Action),
		Enabled:             row.Enabled == riskRuleEnabled,
		CreatedAtUnixMillis: row.CreatedAt.UnixMilli(),
		UpdatedAtUnixMillis: row.UpdatedAt.UnixMilli(),
	}
}

func normalizeRiskRule(in *base.SaveRiskRuleRequest) error {
	if strings.TrimSpace(in.RuleNo) == "" || len([]rune(in.RuleNo)) > 64 {
		return fmt.Errorf("规则编号不能为空且不能超过64字")
	}
	if strings.TrimSpace(in.Scene) == "" || len([]rune(in.Scene)) > 32 {
		return fmt.Errorf("场景不能为空且不能超过32字")
	}
	if key := strings.ToLower(strings.TrimSpace(in.FactKey)); key == "" || len(key) > 64 {
		return fmt.Errorf("事实键不能为空且不能超过64字节")
	}
	switch strings.ToLower(strings.TrimSpace(in.Op)) {
	case "eq", "neq", "gte", "lte", "in":
	default:
		return fmt.Errorf("操作符只支持 eq/neq/gte/lte/in")
	}
	if strings.TrimSpace(in.ExpectedValue) == "" || len([]rune(in.ExpectedValue)) > 64 {
		return fmt.Errorf("期望值不能为空且不能超过64字")
	}
	severity := strings.ToUpper(strings.TrimSpace(in.Severity))
	if score, err := strconv.Atoi(severity); err != nil || score < 1 || score > 100 {
		switch severity {
		case "LOW", "MEDIUM", "HIGH":
		default:
			return fmt.Errorf("严重级别只支持 LOW/MEDIUM/HIGH 或 1-100 的数字分值")
		}
	}
	if in.Action == base.RiskDecisionAction_RISK_DECISION_ACTION_UNSPECIFIED {
		in.Action = base.RiskDecisionAction_RISK_DECISION_ACTION_CHALLENGE
	}
	if in.Action < base.RiskDecisionAction_RISK_DECISION_ACTION_ALLOW ||
		in.Action > base.RiskDecisionAction_RISK_DECISION_ACTION_DENY {
		return fmt.Errorf("风控动作不合法")
	}
	return nil
}
