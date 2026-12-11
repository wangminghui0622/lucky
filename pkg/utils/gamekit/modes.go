package gamekit

import (
	"fmt"
	"sort"
	"sync"
)

// ModeState 是某个玩法状态的展示信息。
type ModeState struct {
	Code   int32
	NameZH string
	NameEN string
}

// ModeInfo 是玩法在后台状态中心的元数据。
// 新玩法注册后，后台可直接展示玩法名称和状态，不需要改前端常量。
type ModeInfo struct {
	Code           string
	NameZH         string
	NameEN         string
	InitialState   int32
	TerminalStates []int32
	States         []ModeState
}

var modeRegistry = struct {
	sync.RWMutex
	modes map[string]ModeInfo
}{modes: make(map[string]ModeInfo)}

// RegisterMode 注册或覆盖玩法元数据，并同步终态集合。
func RegisterMode(info ModeInfo) error {
	if info.Code == "" {
		return fmt.Errorf("game mode code is required")
	}
	info.States = append([]ModeState(nil), info.States...)
	info.TerminalStates = append([]int32(nil), info.TerminalStates...)
	modeRegistry.Lock()
	modeRegistry.modes[info.Code] = info
	modeRegistry.Unlock()
	if len(info.TerminalStates) > 0 {
		RegisterTerminalStates(info.Code, info.TerminalStates...)
	}
	return nil
}

// ModeInfos 返回按 code 排序的玩法元数据副本。
func ModeInfos() []ModeInfo {
	modeRegistry.RLock()
	out := make([]ModeInfo, 0, len(modeRegistry.modes))
	for _, info := range modeRegistry.modes {
		info.States = append([]ModeState(nil), info.States...)
		info.TerminalStates = append([]int32(nil), info.TerminalStates...)
		out = append(out, info)
	}
	modeRegistry.RUnlock()
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out
}

func ModeInfoByCode(code string) (ModeInfo, bool) {
	modeRegistry.RLock()
	defer modeRegistry.RUnlock()
	info, ok := modeRegistry.modes[code]
	return info, ok
}
