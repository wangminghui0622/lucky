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
	// QuoteAggregateType 是营销报价锁在内核中的聚合类型。
	QuoteAggregateType = "marketing.quote"

	QuoteStatusOpen     int32 = 1 // 待锁定
	QuoteStatusLocked   int32 = 2 // 已锁定
	QuoteStatusUsed     int32 = 3 // 已使用
	QuoteStatusReleased int32 = 4 // 已释放
	QuoteStatusExpired  int32 = 5 // 已过期
)

// QuoteMachine 是报价锁的合法状态迁移表。
var QuoteMachine = statekit.MustMachine("marketing.quote", []statekit.Transition{
	{From: statekit.State(QuoteStatusOpen), To: statekit.State(QuoteStatusLocked), Name: "lock"},
	{From: statekit.State(QuoteStatusOpen), To: statekit.State(QuoteStatusReleased), Name: "release"},
	{From: statekit.State(QuoteStatusOpen), To: statekit.State(QuoteStatusExpired), Name: "expire"},
	{From: statekit.State(QuoteStatusLocked), To: statekit.State(QuoteStatusUsed), Name: "commit"},
	{From: statekit.State(QuoteStatusLocked), To: statekit.State(QuoteStatusReleased), Name: "release"},
	{From: statekit.State(QuoteStatusLocked), To: statekit.State(QuoteStatusExpired), Name: "expire"},
	{From: statekit.State(QuoteStatusReleased), To: statekit.State(QuoteStatusOpen), Name: "reopen"},
	{From: statekit.State(QuoteStatusExpired), To: statekit.State(QuoteStatusOpen), Name: "reopen"},
})

type QuoteTransition struct {
	State  int32           `json:"state"`
	Blob   json.RawMessage `json:"blob,omitempty"`
	Reason string          `json:"reason,omitempty"`
	Actor  string          `json:"actor,omitempty"`
}

type quoteDecider struct{}

func (d *quoteDecider) AggregateType() string { return QuoteAggregateType }

func (d *quoteDecider) InitialState() int32 { return QuoteStatusOpen }

func (d *quoteDecider) ValidateTransition(from, to int32) error {
	return QuoteMachine.Validate(statekit.State(from), statekit.State(to))
}

func (d *quoteDecider) Decide(_ context.Context, aggregate kernel.Aggregate, command kernel.Command) (kernel.Result, error) {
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
		Events: []kernel.Event{{Type: "marketing.quote.transition", Payload: eventPayload}},
	}, nil
}

// QuoteStateStore 维护报价锁的 kernel 聚合和事件流。
type QuoteStateStore struct {
	store *kernel.GormStore
}

func NewQuoteStateStore(db *gorm.DB) *QuoteStateStore {
	registry := kernel.NewRegistry()
	registry.MustRegister(&quoteDecider{})
	registry.MustRegister(newMarketingDecider(UserCouponAggregateType, "marketing.user_coupon.transition",
		UserCouponMachine, UserCouponStatusAvailable))
	registry.MustRegister(newMarketingDecider(BoxEntitlementAggregateType, "marketing.box_entitlement.transition",
		BoxEntitlementMachine, EntitlementStatusAvailable))
	return &QuoteStateStore{store: kernel.NewGormStore(db, registry)}
}

func quoteRef(tenantID int64, token string) kernel.AggregateRef {
	return kernel.AggregateRef{TenantID: tenantID, Type: QuoteAggregateType, Key: token}
}

// QuoteBlob 构造写入内核聚合快照的 JSON。
func QuoteBlob(token, requestID string, userID, boxID, grossFen, payableFen, cashFen int64, status int32) json.RawMessage {
	blob, _ := json.Marshal(map[string]any{
		"quoteToken": token, "requestId": requestID, "userId": userID, "boxId": boxID,
		"grossFen": grossFen, "payableFen": payableFen, "cashFen": cashFen, "status": status,
	})
	return blob
}

func (s *QuoteStateStore) EnsureTx(ctx context.Context, tx *gorm.DB, tenantID int64, token string,
	state int32, blob json.RawMessage) error {
	if s == nil || s.store == nil {
		return errors.New("marketing quote kernel store is not configured")
	}
	if len(blob) == 0 {
		blob = json.RawMessage(`{}`)
	}
	return s.store.EnsureTx(ctx, tx, quoteRef(tenantID, token), state, blob)
}

func (s *QuoteStateStore) TransitionTx(ctx context.Context, tx *gorm.DB, tenantID int64, token string,
	from, to int32, blob json.RawMessage, reason, actor string) error {
	if s == nil || s.store == nil {
		return errors.New("marketing quote kernel store is not configured")
	}
	if len(blob) == 0 {
		blob = json.RawMessage(`{}`)
	}
	ref := quoteRef(tenantID, token)
	if err := s.store.EnsureTx(ctx, tx, ref, from, blob); err != nil {
		return err
	}
	payload, err := json.Marshal(QuoteTransition{State: to, Blob: blob, Reason: reason, Actor: actor})
	if err != nil {
		return err
	}
	_, _, err = s.store.ExecuteTx(ctx, tx, ref, kernel.Command{Type: "transition", Payload: payload, Actor: actor})
	if errors.Is(err, statekit.ErrInvalidTransition) {
		return ErrQuoteConflict
	}
	return err
}

var ErrQuoteConflict = errors.New("quote state conflict")
