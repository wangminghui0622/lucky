package logic

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

type riskRuleEvalRow struct {
	ID            int64  `gorm:"column:id"`
	RuleNo        string `gorm:"column:rule_no"`
	FactKey       string `gorm:"column:fact_key"`
	Op            string `gorm:"column:op"`
	ExpectedValue string `gorm:"column:expected_value"`
	Severity      string `gorm:"column:severity"`
	Action        uint32 `gorm:"column:action"`
}

func riskDecisionID(requestID string) string {
	sum := sha256.Sum256([]byte(requestID))
	return "rd_" + hex.EncodeToString(sum[:])[:32]
}

func riskScore(severity string) int32 {
	value := strings.TrimSpace(severity)
	if score, err := strconv.ParseInt(value, 10, 32); err == nil && score > 0 && score <= 100 {
		return int32(score)
	}
	switch strings.ToUpper(value) {
	case "HIGH":
		return 90
	case "MEDIUM":
		return 60
	case "LOW":
		return 30
	default:
		return 30
	}
}

func evalRiskRule(rule riskRuleEvalRow, facts map[string]any) (bool, error) {
	value, ok := facts[rule.FactKey]
	if !ok {
		return false, fmt.Errorf("unknown risk fact: %s", rule.FactKey)
	}
	op := strings.ToLower(strings.TrimSpace(rule.Op))
	expected := strings.TrimSpace(rule.ExpectedValue)
	switch op {
	case "in":
		for _, item := range strings.Split(expected, ",") {
			if valueString(value) == strings.TrimSpace(item) {
				return true, nil
			}
		}
		return false, nil
	case "eq", "neq", "gte", "lte":
		if text, ok := value.(string); ok {
			switch op {
			case "eq":
				return text == expected, nil
			case "neq":
				return text != expected, nil
			default:
				return false, fmt.Errorf("operator %s not supported for string fact", op)
			}
		}
		actual, err := numberValue(value)
		if err != nil {
			return false, err
		}
		want, err := strconv.ParseFloat(expected, 64)
		if err != nil {
			return false, fmt.Errorf("invalid risk expected value: %s", expected)
		}
		switch op {
		case "eq":
			return actual == want, nil
		case "neq":
			return actual != want, nil
		case "gte":
			return actual >= want, nil
		case "lte":
			return actual <= want, nil
		}
	}
	return false, fmt.Errorf("unsupported risk op: %s", rule.Op)
}
