package infinite

import (
	"lucky/pkg/utils/statekit"
)

// InfiniteOrderMachine 是无限赏订单的合法状态迁移表。
// 当前无限赏在一次事务内完成开奖，主要路径是 RESERVED -> DRAWN；
// GRANTED/CLOSED/EXPIRED/REFUNDED/FAILED 预留给后续异步履约与补偿。
var InfiniteOrderMachine = statekit.MustMachine("infinite.order", []statekit.Transition{
	{From: statekit.State(orderCreated), To: statekit.State(orderReserved), Name: "reserve"},
	{From: statekit.State(orderCreated), To: statekit.State(orderDrawn), Name: "draw_direct"},
	{From: statekit.State(orderCreated), To: statekit.State(orderClosed), Name: "close"},
	{From: statekit.State(orderCreated), To: statekit.State(orderExpired), Name: "expire"},
	{From: statekit.State(orderCreated), To: statekit.State(orderFailed), Name: "fail"},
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

// CanTransitionInfiniteOrder 判断无限赏订单状态迁移是否合法。
func CanTransitionInfiniteOrder(from, to int32) bool {
	return InfiniteOrderMachine.Can(statekit.State(from), statekit.State(to))
}
