package gacha

import "strings"

// maskNickname 仅用于公开中奖播报，保留首尾字符，避免暴露完整昵称。
func maskNickname(name string) string {
	name = strings.TrimSpace(name)
	runes := []rune(name)
	if len(runes) == 0 {
		return "匿名用户"
	}
	if len(runes) == 1 {
		return string(runes[0]) + "***"
	}
	return string(runes[0]) + "***" + string(runes[len(runes)-1])
}
