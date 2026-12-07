package logic

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type eligibilityPolicyEvalRow struct {
	ID            uint64 `gorm:"column:id"`
	Code          string `gorm:"column:policy_code"`
	Name          string `gorm:"column:name"`
	Version       uint64 `gorm:"column:version"`
	Combination   uint32 `gorm:"column:combination"`
	RequiredFacts string `gorm:"column:required_facts"`
}

type eligibilityRuleEvalRow struct {
	RuleID      string `gorm:"column:rule_id"`
	Expression  string `gorm:"column:expression"`
	FailureCode string `gorm:"column:failure_code"`
}

func sceneValue(scene string) uint32 {
	switch strings.ToUpper(strings.TrimSpace(scene)) {
	case "DISCOVER":
		return 1
	case "VIEW":
		return 2
	case "DRAW":
		return 3
	case "BOOK":
		return 4
	default:
		return 0
	}
}

func parseRequiredFacts(raw string) []string {
	var facts []string
	if raw == "" {
		return facts
	}
	_ = json.Unmarshal([]byte(raw), &facts)
	return facts
}

// evalEligibilityExpression 只实现后台当前使用的轻量表达式子集：
// facts.x >= n、facts.x < n、facts.x == "v"、facts.x == true、has(facts.x, "v")、facts.x in ["a","b"]。
// 未支持的表达式返回错误，调用方按“跳过策略”处理，避免错误策略阻断交易。
func evalEligibilityExpression(expression string, facts map[string]any) (bool, error) {
	expression = strings.TrimSpace(expression)
	if expression == "" {
		return true, nil
	}
	expression = stripOuterParens(expression)

	if parts := splitTopLevel(expression, "||"); len(parts) > 1 {
		for _, part := range parts {
			ok, err := evalEligibilityExpression(part, facts)
			if err != nil {
				return false, err
			}
			if ok {
				return true, nil
			}
		}
		return false, nil
	}
	if parts := splitTopLevel(expression, "&&"); len(parts) > 1 {
		for _, part := range parts {
			ok, err := evalEligibilityExpression(part, facts)
			if err != nil {
				return false, err
			}
			if !ok {
				return false, nil
			}
		}
		return true, nil
	}

	if strings.HasPrefix(expression, "has(") && strings.HasSuffix(expression, ")") {
		inner := strings.TrimSpace(expression[4 : len(expression)-1])
		args := splitTopLevel(inner, ",")
		if len(args) != 2 {
			return false, fmt.Errorf("invalid has() expression")
		}
		key, err := factKey(args[0])
		if err != nil {
			return false, err
		}
		expected, err := stringLiteral(args[1])
		if err != nil {
			return false, err
		}
		value, ok := facts[key]
		if !ok {
			return false, fmt.Errorf("missing fact: %s", key)
		}
		return containsString(value, expected), nil
	}

	if idx := indexTopLevelOperator(expression, " in "); idx >= 0 {
		key, err := factKey(expression[:idx])
		if err != nil {
			return false, err
		}
		value, ok := facts[key]
		if !ok {
			return false, fmt.Errorf("missing fact: %s", key)
		}
		list := strings.TrimSpace(expression[idx+4:])
		list = strings.Trim(list, "[]()")
		for _, item := range splitTopLevel(list, ",") {
			expected := strings.Trim(strings.TrimSpace(item), `"'`)
			if expected != "" && valueString(value) == expected {
				return true, nil
			}
		}
		return false, nil
	}

	for _, op := range []string{">=", "<=", "==", "!=", ">", "<", "="} {
		if idx := indexTopLevelOperator(expression, op); idx >= 0 {
			key, err := factKey(expression[:idx])
			if err != nil {
				return false, err
			}
			value, ok := facts[key]
			if !ok {
				return false, fmt.Errorf("missing fact: %s", key)
			}
			right := strings.TrimSpace(expression[idx+len(op):])
			return compareFact(value, op, right)
		}
	}

	return false, fmt.Errorf("unsupported expression: %s", expression)
}

func factKey(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "(")
	raw = strings.TrimSuffix(raw, ")")
	if !strings.HasPrefix(raw, "facts.") {
		return "", fmt.Errorf("invalid fact reference: %s", raw)
	}
	key := strings.TrimSpace(strings.TrimPrefix(raw, "facts."))
	if key == "" {
		return "", fmt.Errorf("empty fact reference")
	}
	return key, nil
}

func compareFact(value any, op, right string) (bool, error) {
	if expected, err := stringLiteral(right); err == nil {
		actual := valueString(value)
		switch op {
		case "==", "=":
			return actual == expected, nil
		case "!=":
			return actual != expected, nil
		default:
			return false, fmt.Errorf("operator %s not supported for string", op)
		}
	}
	if expected, ok := boolLiteral(right); ok {
		actual, err := boolValue(value)
		if err != nil {
			return false, err
		}
		switch op {
		case "==", "=":
			return actual == expected, nil
		case "!=":
			return actual != expected, nil
		default:
			return false, fmt.Errorf("operator %s not supported for bool", op)
		}
	}
	rightNumber, err := strconv.ParseFloat(strings.TrimSpace(right), 64)
	if err != nil {
		return false, fmt.Errorf("invalid number: %s", right)
	}
	leftNumber, err := numberValue(value)
	if err != nil {
		return false, err
	}
	switch op {
	case ">=":
		return leftNumber >= rightNumber, nil
	case "<=":
		return leftNumber <= rightNumber, nil
	case ">":
		return leftNumber > rightNumber, nil
	case "<":
		return leftNumber < rightNumber, nil
	case "==", "=":
		return leftNumber == rightNumber, nil
	case "!=":
		return leftNumber != rightNumber, nil
	default:
		return false, fmt.Errorf("unsupported operator: %s", op)
	}
}

func numberValue(value any) (float64, error) {
	switch v := value.(type) {
	case int:
		return float64(v), nil
	case int32:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case uint64:
		return float64(v), nil
	case float64:
		return v, nil
	case float32:
		return float64(v), nil
	default:
		return 0, fmt.Errorf("fact is not numeric: %T", value)
	}
}

func boolLiteral(raw string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true":
		return true, true
	case "false":
		return false, true
	default:
		return false, false
	}
}

func boolValue(value any) (bool, error) {
	switch v := value.(type) {
	case bool:
		return v, nil
	default:
		return false, fmt.Errorf("fact is not bool: %T", value)
	}
}

func valueString(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case int:
		return strconv.Itoa(v)
	case int32:
		return strconv.FormatInt(int64(v), 10)
	case int64:
		return strconv.FormatInt(v, 10)
	case uint64:
		return strconv.FormatUint(v, 10)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	default:
		return fmt.Sprint(v)
	}
}

func containsString(value any, expected string) bool {
	switch v := value.(type) {
	case []string:
		for _, item := range v {
			if item == expected {
				return true
			}
		}
	case []any:
		for _, item := range v {
			if valueString(item) == expected {
				return true
			}
		}
	case string:
		return v == expected
	}
	return false
}

func stringLiteral(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if len(raw) >= 2 {
		if (raw[0] == '"' && raw[len(raw)-1] == '"') || (raw[0] == '\'' && raw[len(raw)-1] == '\'') {
			if unquoted, err := strconv.Unquote(raw); err == nil {
				return unquoted, nil
			}
			return raw[1 : len(raw)-1], nil
		}
	}
	return "", fmt.Errorf("not a string literal: %s", raw)
}

func stripOuterParens(expression string) string {
	for strings.HasPrefix(expression, "(") && strings.HasSuffix(expression, ")") {
		depth := 0
		valid := true
		for i, r := range expression {
			switch r {
			case '(':
				depth++
			case ')':
				depth--
				if depth == 0 && i != len(expression)-1 {
					valid = false
				}
			}
			if !valid {
				break
			}
		}
		if !valid || depth != 0 {
			break
		}
		expression = strings.TrimSpace(expression[1 : len(expression)-1])
	}
	return expression
}

func splitTopLevel(expression, sep string) []string {
	var parts []string
	depth := 0
	quote := byte(0)
	last := 0
	for i := 0; i < len(expression); i++ {
		ch := expression[i]
		if quote != 0 {
			if ch == quote && (i == 0 || expression[i-1] != '\\') {
				quote = 0
			}
			continue
		}
		switch ch {
		case '\'', '"':
			quote = ch
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		default:
			if depth == 0 && strings.HasPrefix(expression[i:], sep) {
				parts = append(parts, strings.TrimSpace(expression[last:i]))
				last = i + len(sep)
				i += len(sep) - 1
			}
		}
	}
	if len(parts) == 0 {
		return []string{strings.TrimSpace(expression)}
	}
	parts = append(parts, strings.TrimSpace(expression[last:]))
	return parts
}

func indexTopLevelOperator(expression, op string) int {
	depth := 0
	quote := byte(0)
	for i := 0; i < len(expression); i++ {
		ch := expression[i]
		if quote != 0 {
			if ch == quote && (i == 0 || expression[i-1] != '\\') {
				quote = 0
			}
			continue
		}
		switch ch {
		case '\'', '"':
			quote = ch
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		default:
			if depth == 0 && strings.HasPrefix(expression[i:], op) {
				return i
			}
		}
	}
	return -1
}
