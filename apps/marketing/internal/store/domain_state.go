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
	UserCouponAggregateType     = "marketing.user_coupon"
	BoxEntitlementAggregateType = "marketing.box_entitlement"

	UserCouponStatusAvailable int32 = 1
	UserCouponStatusLocked    int32 = 2
	UserCouponStatusUsed      int32 = 3
	UserCouponStatusExpired   int32 = 4

	EntitlementStatusAvailable int32 = 1
	EntitlementStatusLocked    int32 = 2
	EntitlementStatusUsed      int32 = 3
)

var UserCouponMachine = statekit.MustMachine("marketing.user_coupon", []statekit.Transition{
	{From: statekit.State(UserCouponStatusAvailable), To: statekit.State(UserCouponStatusLocked), Name: "lock"},
	{From: statekit.State(UserCouponStatusAvailable), To: statekit.State(UserCouponStatusExpired), Name: "expire"},
	{From: statekit.State(UserCouponStatusLocked), To: statekit.State(UserCouponStatusUsed), Name: "use"},
	{From: statekit.State(UserCouponStatusLocked), To: statekit.State(UserCouponStatusAvailable), Name: "release"},
	{From: statekit.State(UserCouponStatusLocked), To: statekit.State(UserCouponStatusExpired), Name: "expire_locked"},
})

var BoxEntitlementMachine = statekit.MustMachine("marketing.box_entitlement", []statekit.Transition{
	{From: statekit.State(EntitlementStatusAvailable), To: statekit.State(EntitlementStatusLocked), Name: "lock"},
	{From: statekit.State(EntitlementStatusLocked), To: statekit.State(EntitlementStatusUsed), Name: "use"},
	{From: statekit.State(EntitlementStatusLocked), To: statekit.State(EntitlementStatusAvailable), Name: "release"},
})

type marketingDecider struct {
	aggregateType string
	eventType     string
	machine       *statekit.Machine
	initial       int32
}

func newMarketingDecider(aggregateType, eventType string, machine *statekit.Machine, initial int32) *marketingDecider {
	return &marketingDecider{aggregateType: aggregateType, eventType: eventType, machine: machine, initial: initial}
}

func (d *marketingDecider) AggregateType() string { return d.aggregateType }

func (d *marketingDecider) InitialState() int32 { return d.initial }

func (d *marketingDecider) ValidateTransition(from, to int32) error {
	return d.machine.Validate(statekit.State(from), statekit.State(to))
}

func (d *marketingDecider) Decide(_ context.Context, aggregate kernel.Aggregate, command kernel.Command) (kernel.Result, error) {
	if command.Type != "transition" {
		return kernel.Result{}, kernel.ErrInvalidCommand
	}
	var payload QuoteTransition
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
		Events: []kernel.Event{{Type: d.eventType, Payload: eventPayload}},
	}, nil
}

func (s *QuoteStateStore) TransitionCouponTx(ctx context.Context, tx *gorm.DB, tenantID int64, couponNo string,
	from, to int32, blob json.RawMessage, reason string) error {
	return s.transitionDomainTx(ctx, tx, tenantID, UserCouponAggregateType, couponNo, from, to, blob, reason)
}

func (s *QuoteStateStore) TransitionEntitlementTx(ctx context.Context, tx *gorm.DB, tenantID int64, entitlementNo string,
	from, to int32, blob json.RawMessage, reason string) error {
	return s.transitionDomainTx(ctx, tx, tenantID, BoxEntitlementAggregateType, entitlementNo, from, to, blob, reason)
}

func (s *QuoteStateStore) transitionDomainTx(ctx context.Context, tx *gorm.DB, tenantID int64,
	aggregateType, key string, from, to int32, blob json.RawMessage, reason string) error {
	if s == nil || s.store == nil {
		return errors.New("marketing state kernel store is not configured")
	}
	if len(blob) == 0 {
		blob = json.RawMessage(`{}`)
	}
	ref := kernel.AggregateRef{TenantID: tenantID, Type: aggregateType, Key: key}
	if err := s.store.EnsureTx(ctx, tx, ref, from, blob); err != nil {
		return err
	}
	payload, err := json.Marshal(QuoteTransition{State: to, Blob: blob, Reason: reason, Actor: "marketing"})
	if err != nil {
		return err
	}
	_, _, err = s.store.ExecuteTx(ctx, tx, ref, kernel.Command{Type: "transition", Payload: payload, Actor: "marketing"})
	if errors.Is(err, statekit.ErrInvalidTransition) {
		return ErrQuoteConflict
	}
	return err
}
