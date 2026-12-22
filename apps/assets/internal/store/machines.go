package store

import (
	"context"
	"encoding/json"
	"errors"

	"lucky/pkg/utils/kernel"
	"lucky/pkg/utils/statekit"

	"gorm.io/gorm"
)

const (
	// WalletHoldAggregateType 是钱包冻结单在内核中的聚合类型。
	WalletHoldAggregateType = "assets.wallet_hold"
	// PaymentOrderAggregateType 是支付单在内核中的聚合类型。
	PaymentOrderAggregateType = "assets.payment_order"
)

// WalletHoldMachine 是钱包冻结单的合法状态迁移表。
var WalletHoldMachine = statekit.MustMachine("assets.wallet_hold", []statekit.Transition{
	{From: statekit.State(HoldStatusHeld), To: statekit.State(HoldStatusCaptured), Name: "capture"},
	{From: statekit.State(HoldStatusHeld), To: statekit.State(HoldStatusReleased), Name: "release"},
	{From: statekit.State(HoldStatusHeld), To: statekit.State(HoldStatusExpired), Name: "expire"},
	{From: statekit.State(HoldStatusExpired), To: statekit.State(HoldStatusReleased), Name: "release_expired"},
})

// PaymentOrderMachine 是支付单的合法状态迁移表。
var PaymentOrderMachine = statekit.MustMachine("assets.payment_order", []statekit.Transition{
	{From: statekit.State(PaymentOrderCreated), To: statekit.State(PaymentOrderPaying), Name: "paying"},
	{From: statekit.State(PaymentOrderCreated), To: statekit.State(PaymentOrderPaid), Name: "paid_direct"},
	{From: statekit.State(PaymentOrderPaying), To: statekit.State(PaymentOrderPaid), Name: "paid"},
	{From: statekit.State(PaymentOrderCreated), To: statekit.State(PaymentOrderFailed), Name: "fail"},
	{From: statekit.State(PaymentOrderPaying), To: statekit.State(PaymentOrderFailed), Name: "fail"},
	{From: statekit.State(PaymentOrderCreated), To: statekit.State(PaymentOrderClosed), Name: "close"},
	{From: statekit.State(PaymentOrderPaying), To: statekit.State(PaymentOrderClosed), Name: "close"},
	{From: statekit.State(PaymentOrderPaid), To: statekit.State(PaymentOrderRefunding), Name: "refunding"},
	{From: statekit.State(PaymentOrderPaid), To: statekit.State(PaymentOrderRefunded), Name: "refund"},
	{From: statekit.State(PaymentOrderRefunding), To: statekit.State(PaymentOrderRefunded), Name: "refunded"},
	{From: statekit.State(PaymentOrderRefunding), To: statekit.State(PaymentOrderFailed), Name: "refund_fail"},
})

// AssetTransition 是写入内核命令的载荷。
type AssetTransition struct {
	State  int32           `json:"state"`
	Blob   json.RawMessage `json:"blob,omitempty"`
	Reason string          `json:"reason,omitempty"`
	Actor  string          `json:"actor,omitempty"`
}

type assetDecider struct {
	aggregateType string
	machine       *statekit.Machine
	initial       int32
}

func newAssetDecider(aggregateType string, machine *statekit.Machine, initial int32) *assetDecider {
	return &assetDecider{aggregateType: aggregateType, machine: machine, initial: initial}
}

func (d *assetDecider) AggregateType() string { return d.aggregateType }

func (d *assetDecider) InitialState() int32 { return d.initial }

func (d *assetDecider) ValidateTransition(from, to int32) error {
	return d.machine.Validate(statekit.State(from), statekit.State(to))
}

func (d *assetDecider) Decide(_ context.Context, aggregate kernel.Aggregate, command kernel.Command) (kernel.Result, error) {
	if command.Type != "transition" {
		return kernel.Result{}, kernel.ErrInvalidCommand
	}
	var payload AssetTransition
	if len(command.Payload) > 0 {
		if err := json.Unmarshal(command.Payload, &payload); err != nil {
			return kernel.Result{}, kernel.ErrInvalidCommand
		}
	}
	if err := d.ValidateTransition(aggregate.State, payload.State); err != nil {
		return kernel.Result{}, err
	}
	blob := payload.Blob
	if len(blob) == 0 {
		blob = aggregate.Blob
	}
	eventPayload, err := json.Marshal(map[string]any{
		"aggregateKey": aggregate.Key,
		"fromState":    aggregate.State,
		"toState":      payload.State,
		"reason":       payload.Reason,
		"actor":        payload.Actor,
	})
	if err != nil {
		return kernel.Result{}, err
	}
	return kernel.Result{
		State:  payload.State,
		Blob:   blob,
		Events: []kernel.Event{{Type: d.aggregateType + ".transition", Payload: eventPayload}},
	}, nil
}

func (s *Store) assetRef(tenant int64, aggregateType, key string) kernel.AggregateRef {
	return kernel.AggregateRef{TenantID: tenant, Type: aggregateType, Key: key}
}

func (s *Store) applyAssetTransition(ctx context.Context, tx *gorm.DB, ref kernel.AggregateRef,
	from, to int32, blob json.RawMessage, reason, actor string) error {
	if s.kernel == nil {
		return errors.New("assets kernel store is not configured")
	}
	if len(blob) == 0 {
		blob = json.RawMessage(`{}`)
	}
	if err := s.kernel.EnsureTx(ctx, tx, ref, from, blob); err != nil {
		return err
	}
	payload, err := json.Marshal(AssetTransition{State: to, Blob: blob, Reason: reason, Actor: actor})
	if err != nil {
		return err
	}
	_, _, err = s.kernel.ExecuteTx(ctx, tx, ref, kernel.Command{Type: "transition", Payload: payload, Actor: actor})
	if errors.Is(err, statekit.ErrInvalidTransition) {
		return ErrConflict
	}
	return err
}

func holdBlob(requestID string, userID int64, walletKind int32, amountFen int64, status int32) json.RawMessage {
	blob, _ := json.Marshal(map[string]any{
		"requestId": requestID, "userId": userID, "walletKind": walletKind,
		"amountFen": amountFen, "status": status,
	})
	return blob
}

func paymentBlob(requestID string, userID, amountFen int64, method, status int32) json.RawMessage {
	blob, _ := json.Marshal(map[string]any{
		"requestId": requestID, "userId": userID, "amountFen": amountFen,
		"method": method, "status": status,
	})
	return blob
}
