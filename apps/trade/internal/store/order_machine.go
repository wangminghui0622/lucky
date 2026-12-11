package store

import (
	"lucky/pkg/utils/statekit"
)

var ErrInvalidTransition = statekit.ErrInvalidTransition

// OrderMachine 是交易订单的合法状态迁移表。
// 数据库中的 order_status 是唯一事实源；所有状态变更必须经过这张表校验。
var OrderMachine = statekit.MustMachine("trade.order", []statekit.Transition{
	// 正常主链路
	{From: st(OrderStatusCreated), To: st(OrderStatusReserved), Name: "reserve"},
	{From: st(OrderStatusCreated), To: st(OrderStatusPaying), Name: "paying"},
	{From: st(OrderStatusCreated), To: st(OrderStatusDrawn), Name: "draw_direct"},
	{From: st(OrderStatusCreated), To: st(OrderStatusGranted), Name: "grant_direct"},
	{From: st(OrderStatusReserved), To: st(OrderStatusPaying), Name: "paying"},
	{From: st(OrderStatusReserved), To: st(OrderStatusDrawn), Name: "draw_direct"},
	{From: st(OrderStatusReserved), To: st(OrderStatusGranted), Name: "grant_direct"},
	{From: st(OrderStatusPaying), To: st(OrderStatusPaid), Name: "paid"},
	{From: st(OrderStatusPaying), To: st(OrderStatusDrawn), Name: "draw"},
	{From: st(OrderStatusPaying), To: st(OrderStatusGranted), Name: "grant_direct"},
	{From: st(OrderStatusPaid), To: st(OrderStatusDrawn), Name: "draw"},
	{From: st(OrderStatusPaid), To: st(OrderStatusGranted), Name: "grant"},
	{From: st(OrderStatusDrawn), To: st(OrderStatusGranted), Name: "grant"},
	{From: st(OrderStatusGranted), To: st(OrderStatusRefunded), Name: "refund"},

	// 失败/关闭/过期/退款分支
	{From: st(OrderStatusCreated), To: st(OrderStatusFailed), Name: "fail"},
	{From: st(OrderStatusReserved), To: st(OrderStatusFailed), Name: "fail"},
	{From: st(OrderStatusPaying), To: st(OrderStatusFailed), Name: "fail"},
	{From: st(OrderStatusPaid), To: st(OrderStatusFailed), Name: "fail"},
	{From: st(OrderStatusDrawn), To: st(OrderStatusFailed), Name: "fail"},
	{From: st(OrderStatusCreated), To: st(OrderStatusClosed), Name: "close"},
	{From: st(OrderStatusReserved), To: st(OrderStatusClosed), Name: "close"},
	{From: st(OrderStatusPaying), To: st(OrderStatusClosed), Name: "close"},
	{From: st(OrderStatusPaid), To: st(OrderStatusClosed), Name: "close"},
	{From: st(OrderStatusFailed), To: st(OrderStatusClosed), Name: "close_failed"},
	{From: st(OrderStatusCreated), To: st(OrderStatusExpired), Name: "expire"},
	{From: st(OrderStatusReserved), To: st(OrderStatusExpired), Name: "expire"},
	{From: st(OrderStatusPaying), To: st(OrderStatusExpired), Name: "expire"},
	{From: st(OrderStatusPaid), To: st(OrderStatusExpired), Name: "expire"},
	{From: st(OrderStatusCreated), To: st(OrderStatusRefunded), Name: "refund"},
	{From: st(OrderStatusReserved), To: st(OrderStatusRefunded), Name: "refund"},
	{From: st(OrderStatusPaying), To: st(OrderStatusRefunded), Name: "refund"},
	{From: st(OrderStatusPaid), To: st(OrderStatusRefunded), Name: "refund"},
	{From: st(OrderStatusDrawn), To: st(OrderStatusRefunded), Name: "refund"},
	{From: st(OrderStatusFailed), To: st(OrderStatusRefunded), Name: "refund"},
})

func st(value int32) statekit.State { return statekit.State(value) }

func CanTransitionOrder(from, to int32) bool {
	return OrderMachine.Can(statekit.State(from), statekit.State(to))
}

// IsOrderFinal 判断终态；终态不会再进入正常购买流程。
func IsOrderFinal(status int32) bool {
	switch status {
	case OrderStatusClosed, OrderStatusExpired, OrderStatusRefunded, OrderStatusFailed:
		return true
	default:
		return false
	}
}

// IsOrderBeforePaying 判断订单是否尚未进入资金处理。
func IsOrderBeforePaying(status int32) bool {
	return status == OrderStatusCreated || status == OrderStatusReserved
}

// IsOrderBeforeDrawn 判断订单是否还没开奖。
func IsOrderBeforeDrawn(status int32) bool {
	switch status {
	case OrderStatusCreated, OrderStatusReserved, OrderStatusPaying, OrderStatusPaid:
		return true
	default:
		return false
	}
}

// IsOrderDrawnOrGranted 判断订单是否已经开奖或已履约。
func IsOrderDrawnOrGranted(status int32) bool {
	return status == OrderStatusDrawn || status == OrderStatusGranted
}

// CanCancelOrder 判断订单是否允许取消。
func CanCancelOrder(status int32) bool {
	switch status {
	case OrderStatusCreated, OrderStatusReserved, OrderStatusPaying, OrderStatusPaid, OrderStatusFailed:
		return true
	default:
		return false
	}
}
