package store

import (
	"context"
	"encoding/json"
	"errors"

	"lucky/pkg/utils/kernel"
	"lucky/pkg/utils/statekit"
)

// OrderAggregateType 是交易订单在统一内核中的聚合类型。
const OrderAggregateType = "trade.order"

var (
	ErrInvalidOrderCommand = errors.New("invalid trade order kernel command")
)

// OrderTransition 是写入内核命令的载荷。
type OrderTransition struct {
	OrderStatus   int32  `json:"orderStatus"`
	PaymentStatus int32  `json:"paymentStatus"`
	AmountFen     int64  `json:"amountFen"`
	PaymentID     string `json:"paymentId"`
	Reason        string `json:"reason,omitempty"`
	Actor         string `json:"actor,omitempty"`
}

// OrderDecider 是交易订单的纯决策器；复用已有 OrderMachine 做合法迁移校验，
// 同时生成统一事件供内核事件流记录。
type OrderDecider struct{}

func (d *OrderDecider) AggregateType() string { return OrderAggregateType }

func (d *OrderDecider) InitialState() int32 { return OrderStatusCreated }

func (d *OrderDecider) ValidateTransition(from, to int32) error {
	return OrderMachine.Validate(statekit.State(from), statekit.State(to))
}

func (d *OrderDecider) Decide(_ context.Context, aggregate kernel.Aggregate, command kernel.Command) (kernel.Result, error) {
	if command.Type != "transition" {
		return kernel.Result{}, ErrInvalidOrderCommand
	}
	var payload OrderTransition
	if len(command.Payload) > 0 {
		if err := json.Unmarshal(command.Payload, &payload); err != nil {
			return kernel.Result{}, ErrInvalidOrderCommand
		}
	}
	if err := d.ValidateTransition(aggregate.State, payload.OrderStatus); err != nil {
		return kernel.Result{}, err
	}
	blob, err := json.Marshal(map[string]any{
		"paymentStatus": payload.PaymentStatus,
		"amountFen":     payload.AmountFen,
		"paymentId":     payload.PaymentID,
	})
	if err != nil {
		return kernel.Result{}, err
	}
	eventPayload, err := json.Marshal(map[string]any{
		"requestId":     aggregate.Key,
		"fromStatus":    aggregate.State,
		"toStatus":      payload.OrderStatus,
		"paymentStatus": payload.PaymentStatus,
		"amountFen":     payload.AmountFen,
		"paymentId":     payload.PaymentID,
		"reason":        payload.Reason,
		"actor":         payload.Actor,
	})
	if err != nil {
		return kernel.Result{}, err
	}
	return kernel.Result{
		State: payload.OrderStatus,
		Blob:  blob,
		Events: []kernel.Event{{
			Type:    "trade.order.transition",
			Payload: eventPayload,
		}},
	}, nil
}
