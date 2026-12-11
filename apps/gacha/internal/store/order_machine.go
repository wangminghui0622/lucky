package store

import (
	"lucky/pkg/utils/statekit"
)

// GashaponOrderMachine 是吉祥赏订单的合法状态迁移表。
// 订单创建时直接进入 RESERVED；后续主要路径是 RESERVED -> DRAWN，
// 失败/关闭/过期/退款为分支终态。
var GashaponOrderMachine = statekit.MustMachine("gashapon.order", []statekit.Transition{
	{From: statekit.State(orderCreated), To: statekit.State(orderReserved), Name: "reserve"},
	{From: statekit.State(orderCreated), To: statekit.State(orderDrawn), Name: "draw_direct"},
	{From: statekit.State(orderCreated), To: statekit.State(orderClosed), Name: "close"},
	{From: statekit.State(orderCreated), To: statekit.State(orderExpired), Name: "expire"},
	{From: statekit.State(orderCreated), To: statekit.State(orderFailed), Name: "fail"},
	{From: statekit.State(orderCreated), To: statekit.State(orderRefunded), Name: "refund"},
	{From: statekit.State(orderReserved), To: statekit.State(orderPaying), Name: "paying"},
	{From: statekit.State(orderReserved), To: statekit.State(orderDrawn), Name: "draw"},
	{From: statekit.State(orderReserved), To: statekit.State(orderClosed), Name: "close"},
	{From: statekit.State(orderReserved), To: statekit.State(orderExpired), Name: "expire"},
	{From: statekit.State(orderReserved), To: statekit.State(orderFailed), Name: "fail"},
	{From: statekit.State(orderReserved), To: statekit.State(orderRefunded), Name: "refund"},
	{From: statekit.State(orderPaying), To: statekit.State(orderPaid), Name: "paid"},
	{From: statekit.State(orderPaying), To: statekit.State(orderDrawn), Name: "draw"},
	{From: statekit.State(orderPaying), To: statekit.State(orderClosed), Name: "close"},
	{From: statekit.State(orderPaying), To: statekit.State(orderExpired), Name: "expire"},
	{From: statekit.State(orderPaying), To: statekit.State(orderFailed), Name: "fail"},
	{From: statekit.State(orderPaying), To: statekit.State(orderRefunded), Name: "refund"},
	{From: statekit.State(orderPaid), To: statekit.State(orderDrawn), Name: "draw"},
	{From: statekit.State(orderPaid), To: statekit.State(orderGranted), Name: "grant"},
	{From: statekit.State(orderPaid), To: statekit.State(orderClosed), Name: "close"},
	{From: statekit.State(orderPaid), To: statekit.State(orderExpired), Name: "expire"},
	{From: statekit.State(orderPaid), To: statekit.State(orderFailed), Name: "fail"},
	{From: statekit.State(orderPaid), To: statekit.State(orderRefunded), Name: "refund"},
	{From: statekit.State(orderDrawn), To: statekit.State(orderGranted), Name: "grant"},
	{From: statekit.State(orderDrawn), To: statekit.State(orderRefunded), Name: "refund"},
	{From: statekit.State(orderGranted), To: statekit.State(orderRefunded), Name: "refund"},
})

func CanTransitionGashaponOrder(from, to int32) bool {
	return GashaponOrderMachine.Can(statekit.State(from), statekit.State(to))
}
