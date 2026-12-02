package promotion

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// normalizeCouponTemplateBody 兼容前端新建（scene=数字）与状态切换（scene=枚举名）两种请求。
func normalizeCouponTemplateBody(r *http.Request) error {
	if r.Body == nil {
		return nil
	}
	raw, err := io.ReadAll(r.Body)
	if err != nil || len(raw) == 0 {
		return err
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(raw, &body); err != nil {
		return err
	}
	if sceneRaw, ok := body["scene"]; ok {
		var sceneName string
		if json.Unmarshal(sceneRaw, &sceneName) == nil {
			scene := 0
			switch sceneName {
			case "CHECKOUT_SCENE_GACHA_DRAW":
				scene = 1
			case "CHECKOUT_SCENE_MEMORY_MATCH_PURCHASE":
				scene = 2
			default:
				if number, err := strconv.Atoi(strings.TrimSpace(sceneName)); err == nil {
					scene = number
				}
			}
			body["scene"] = json.RawMessage(strconv.Itoa(scene))
		}
	}
	normalized, err := json.Marshal(body)
	if err != nil {
		return err
	}
	r.Body = io.NopCloser(bytes.NewReader(normalized))
	r.ContentLength = int64(len(normalized))
	return nil
}
