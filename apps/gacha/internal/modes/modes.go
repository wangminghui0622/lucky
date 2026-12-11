// Package modes 注册现有玩法的后台元数据。
// 新玩法在启动时调用 RegisterMode，状态中心即可自动展示。
package modes

import (
	"lucky/pkg/utils/gamekit"
)

func Register() {
	_ = gamekit.RegisterMode(gamekit.ModeInfo{
		Code: "gashapon", NameZH: "吉祥赏", NameEN: "Gashapon", InitialState: 0,
		TerminalStates: []int32{4, 5, 6, 7, 8, 9},
		States: []gamekit.ModeState{
			{Code: 0, NameZH: "已创建", NameEN: "Created"},
			{Code: 1, NameZH: "已预占", NameEN: "Reserved"},
			{Code: 2, NameZH: "支付中", NameEN: "Paying"},
			{Code: 3, NameZH: "已支付", NameEN: "Paid"},
			{Code: 4, NameZH: "已开奖", NameEN: "Drawn"},
			{Code: 5, NameZH: "已履约", NameEN: "Granted"},
			{Code: 6, NameZH: "已关闭", NameEN: "Closed"},
			{Code: 7, NameZH: "已过期", NameEN: "Expired"},
			{Code: 8, NameZH: "已退款", NameEN: "Refunded"},
			{Code: 9, NameZH: "失败", NameEN: "Failed"},
		},
	})
	_ = gamekit.RegisterMode(gamekit.ModeInfo{
		Code: "infinite", NameZH: "无限赏", NameEN: "Infinite", InitialState: 0,
		TerminalStates: []int32{4, 5, 6, 7, 8, 9},
		States: []gamekit.ModeState{
			{Code: 0, NameZH: "已创建", NameEN: "Created"},
			{Code: 1, NameZH: "已预占", NameEN: "Reserved"},
			{Code: 2, NameZH: "支付中", NameEN: "Paying"},
			{Code: 3, NameZH: "已支付", NameEN: "Paid"},
			{Code: 4, NameZH: "已开奖", NameEN: "Drawn"},
			{Code: 5, NameZH: "已履约", NameEN: "Granted"},
			{Code: 6, NameZH: "已关闭", NameEN: "Closed"},
			{Code: 7, NameZH: "已过期", NameEN: "Expired"},
			{Code: 8, NameZH: "已退款", NameEN: "Refunded"},
			{Code: 9, NameZH: "失败", NameEN: "Failed"},
		},
	})
	_ = gamekit.RegisterMode(gamekit.ModeInfo{
		Code: "match", NameZH: "对对碰", NameEN: "Match", InitialState: 0,
		TerminalStates: []int32{3, 4},
		States: []gamekit.ModeState{
			{Code: 0, NameZH: "等待命定", NameEN: "Awaiting destiny"},
			{Code: 1, NameZH: "游戏中", NameEN: "Playing"},
			{Code: 2, NameZH: "结算中", NameEN: "Settling"},
			{Code: 3, NameZH: "已完成", NameEN: "Completed"},
			{Code: 4, NameZH: "已过期", NameEN: "Expired"},
			{Code: 5, NameZH: "等待第二命定", NameEN: "Awaiting second destiny"},
		},
	})
}
