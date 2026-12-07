package poolconfig

import (
	"encoding/json"
	"fmt"
	"strings"
)

// EligibilityBinding 是赏池 config_json 中的资格策略绑定。
type EligibilityBinding struct {
	Scene         string `json:"scene"`
	PolicyID      int64  `json:"policyId"`
	PolicyVersion int64  `json:"policyVersion"`
}

type configEnvelope struct {
	EligibilityBindings json.RawMessage `json:"eligibilityBindings"`
}

// ParseEligibilityBindings 解析 config_json.eligibilityBindings。
// configured=false 表示旧配置未声明该字段，调用方可继续使用旧的按场景评估逻辑。
func ParseEligibilityBindings(raw string) (bindings []EligibilityBinding, configured bool, err error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "{}" {
		return nil, false, nil
	}
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &envelope); err != nil {
		return nil, false, fmt.Errorf("invalid pool config json: %w", err)
	}
	value, ok := envelope["eligibilityBindings"]
	if !ok {
		return nil, false, nil
	}
	configured = true
	if strings.TrimSpace(string(value)) == "null" {
		return nil, true, nil
	}
	if err := json.Unmarshal(value, &bindings); err != nil {
		return nil, true, fmt.Errorf("invalid eligibility bindings: %w", err)
	}
	return bindings, true, ValidateEligibilityBindings(bindings)
}

// ValidateEligibilityBindings 校验场景唯一、策略 ID/版本为正。
func ValidateEligibilityBindings(bindings []EligibilityBinding) error {
	seen := make(map[string]struct{}, len(bindings))
	for i := range bindings {
		bindings[i].Scene = normalizeScene(bindings[i].Scene)
		if bindings[i].Scene == "" {
			return fmt.Errorf("invalid eligibility binding scene")
		}
		if bindings[i].PolicyID <= 0 || bindings[i].PolicyVersion <= 0 {
			return fmt.Errorf("eligibility binding policy id and version are required")
		}
		if _, exists := seen[bindings[i].Scene]; exists {
			return fmt.Errorf("duplicate eligibility binding scene %s", bindings[i].Scene)
		}
		seen[bindings[i].Scene] = struct{}{}
	}
	return nil
}

func normalizeScene(scene string) string {
	switch strings.ToUpper(strings.TrimSpace(scene)) {
	case "DISCOVER":
		return "DISCOVER"
	case "VIEW":
		return "VIEW"
	case "DRAW":
		return "DRAW"
	case "BOOK":
		return "BOOK"
	default:
		return ""
	}
}
