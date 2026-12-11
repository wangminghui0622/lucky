// Package engine 提供现有玩法的 GameEngine 适配层。
// 新玩法只需要实现 gamekit.Engine 并注册，订单、支付、资格、风控和状态历史继续复用公共链路。
package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"lucky/pkg/utils/statekit"

	"gorm.io/gorm"
	infinitepb "lucky/apps/gacha/infinite"
	"lucky/apps/gacha/internal/infinite"
	"lucky/apps/gacha/internal/match"
	"lucky/apps/gacha/internal/store"
	matchpb "lucky/apps/gacha/match"
	"lucky/pkg/utils/gamekit"
)

var (
	_ gamekit.Engine = (*GashaponEngine)(nil)
	_ gamekit.Engine = (*InfiniteEngine)(nil)
	_ gamekit.Engine = (*MatchEngine)(nil)
)

type GashaponEngine struct {
	store    *store.Store
	sessions *gamekit.SessionStore
}

func NewGashaponEngine(db *gorm.DB) *GashaponEngine {
	return &GashaponEngine{store: store.New(db), sessions: gamekit.NewSessionStore(db)}
}

func (e *GashaponEngine) Mode() string { return "gashapon" }

func (e *GashaponEngine) Machine() *statekit.Machine { return store.GashaponOrderMachine }

type gashaponStartOptions struct {
	PaymentMethod int32  `json:"paymentMethod"`
	EngineSeed    string `json:"engineSeed"`
}

func (e *GashaponEngine) Start(ctx context.Context, input gamekit.StartInput) (gamekit.SessionID, error) {
	var opts gashaponStartOptions
	if err := decodeOptions(input.Options, &opts); err != nil {
		return 0, err
	}
	if opts.EngineSeed == "" {
		return 0, fmt.Errorf("gashapon: engineSeed is required")
	}
	if _, err := e.store.Reserve(ctx, store.ReserveInput{
		RequestID: input.RequestID, PoolID: input.PoolID, UserID: input.UserID,
		Count: input.Count, PaymentMethod: opts.PaymentMethod, EngineSeed: opts.EngineSeed,
	}); err != nil {
		return 0, err
	}
	return e.sessionID(ctx, input.RequestID)
}

func (e *GashaponEngine) Handle(ctx context.Context, sessionID gamekit.SessionID, command gamekit.Command) (gamekit.Result, error) {
	session, err := e.sessions.GetByID(ctx, int64(sessionID))
	if err != nil {
		return gamekit.Result{}, err
	}
	if command.Type != "draw" {
		return gamekit.Result{}, fmt.Errorf("gashapon: unsupported command %q", command.Type)
	}
	var opts struct {
		PaymentID string `json:"paymentId"`
	}
	if err := decodeOptions(command.Payload, &opts); err != nil {
		return gamekit.Result{}, err
	}
	if _, _, err := e.store.Draw(ctx, store.DrawInput{
		RequestID: session.RequestID, UserID: session.UserID, PaymentID: opts.PaymentID,
	}); err != nil {
		return gamekit.Result{}, err
	}
	return e.result(ctx, int64(sessionID))
}

func (e *GashaponEngine) Settle(ctx context.Context, sessionID gamekit.SessionID) (gamekit.Settlement, error) {
	session, err := e.sessions.GetByID(ctx, int64(sessionID))
	if err != nil {
		return gamekit.Settlement{}, err
	}
	return gamekit.Settlement{State: session.State, Blob: session.Blob}, nil
}

func (e *GashaponEngine) Snapshot(ctx context.Context, sessionID gamekit.SessionID) (gamekit.Snapshot, error) {
	return snapshot(ctx, e.sessions, int64(sessionID))
}

func (e *GashaponEngine) sessionID(ctx context.Context, requestID string) (gamekit.SessionID, error) {
	session, err := e.sessions.GetByRequest(ctx, e.Mode(), requestID)
	if err != nil {
		return 0, err
	}
	return gamekit.SessionID(session.ID), nil
}

func (e *GashaponEngine) result(ctx context.Context, sessionID int64) (gamekit.Result, error) {
	snapshot, err := snapshot(ctx, e.sessions, sessionID)
	if err != nil {
		return gamekit.Result{}, err
	}
	return gamekit.Result{State: snapshot.State, Blob: snapshot.Blob}, nil
}

type InfiniteEngine struct {
	server   *infinite.Server
	sessions *gamekit.SessionStore
}

func NewInfiniteEngine(db *gorm.DB) *InfiniteEngine {
	return &InfiniteEngine{server: infinite.NewServer(db), sessions: gamekit.NewSessionStore(db)}
}

func (e *InfiniteEngine) Mode() string { return "infinite" }

func (e *InfiniteEngine) Machine() *statekit.Machine { return infinite.InfiniteOrderMachine }

type infiniteStartOptions struct {
	PaymentMethod int32  `json:"paymentMethod"`
	EngineSeed    string `json:"engineSeed"`
	PaymentID     string `json:"paymentId"`
}

// Start 对无限赏是原子开奖：一次调用完成下单、开奖和投影。
func (e *InfiniteEngine) Start(ctx context.Context, input gamekit.StartInput) (gamekit.SessionID, error) {
	var opts infiniteStartOptions
	if err := decodeOptions(input.Options, &opts); err != nil {
		return 0, err
	}
	if opts.EngineSeed == "" {
		return 0, fmt.Errorf("infinite: engineSeed is required")
	}
	if _, err := e.server.Draw(ctx, &infinitepb.DrawRequest{
		RequestId: input.RequestID, PoolId: input.PoolID, UserId: input.UserID, Count: input.Count,
		PaymentMethod: infinitepb.PaymentMethod(opts.PaymentMethod), EngineSeed: opts.EngineSeed,
		PaymentId: opts.PaymentID,
	}); err != nil {
		return 0, err
	}
	session, err := e.sessions.GetByRequest(ctx, e.Mode(), input.RequestID)
	if err != nil {
		return 0, err
	}
	return gamekit.SessionID(session.ID), nil
}

func (e *InfiniteEngine) Handle(context.Context, gamekit.SessionID, gamekit.Command) (gamekit.Result, error) {
	return gamekit.Result{}, fmt.Errorf("infinite: Start is atomic; no handle commands")
}

func (e *InfiniteEngine) Settle(ctx context.Context, sessionID gamekit.SessionID) (gamekit.Settlement, error) {
	session, err := e.sessions.GetByID(ctx, int64(sessionID))
	if err != nil {
		return gamekit.Settlement{}, err
	}
	return gamekit.Settlement{State: session.State, Blob: session.Blob}, nil
}

func (e *InfiniteEngine) Snapshot(ctx context.Context, sessionID gamekit.SessionID) (gamekit.Snapshot, error) {
	return snapshot(ctx, e.sessions, int64(sessionID))
}

type MatchEngine struct {
	server   *match.Server
	sessions *gamekit.SessionStore
}

func NewMatchEngine(db *gorm.DB) *MatchEngine {
	return &MatchEngine{server: match.NewServer(db), sessions: gamekit.NewSessionStore(db)}
}

func (e *MatchEngine) Mode() string { return "match" }

func (e *MatchEngine) Machine() *statekit.Machine { return match.SessionMachine }

func (e *MatchEngine) Start(ctx context.Context, input gamekit.StartInput) (gamekit.SessionID, error) {
	var opts struct {
		PaymentID    string `json:"paymentId"`
		FacePresetID int64  `json:"facePresetId"`
		BackPresetID int64  `json:"backPresetId"`
	}
	if err := decodeOptions(input.Options, &opts); err != nil {
		return 0, err
	}
	if _, err := e.server.StartSession(ctx, &matchpb.StartSessionRequest{
		RequestId: input.RequestID, UserId: input.UserID, PoolId: input.PoolID,
		PaymentId: opts.PaymentID, FacePresetId: opts.FacePresetID, BackPresetId: opts.BackPresetID,
	}); err != nil {
		return 0, err
	}
	session, err := e.sessions.GetByRequest(ctx, e.Mode(), input.RequestID)
	if err != nil {
		return 0, err
	}
	return gamekit.SessionID(session.ID), nil
}

func (e *MatchEngine) Handle(ctx context.Context, sessionID gamekit.SessionID, command gamekit.Command) (gamekit.Result, error) {
	session, err := e.sessions.GetByID(ctx, int64(sessionID))
	if err != nil {
		return gamekit.Result{}, err
	}
	var blob struct {
		SessionID int64 `json:"sessionId"`
	}
	if err := json.Unmarshal(session.Blob, &blob); err != nil || blob.SessionID <= 0 {
		return gamekit.Result{}, fmt.Errorf("match: invalid session snapshot")
	}
	switch command.Type {
	case "select_destiny":
		var payload struct {
			RoundNo    int32 `json:"roundNo"`
			PatternID  int32 `json:"patternId"`
			BuffChoice int32 `json:"buffChoice"`
		}
		if err := decodeOptions(command.Payload, &payload); err != nil {
			return gamekit.Result{}, err
		}
		_, err = e.server.SelectDestiny(ctx, &matchpb.SelectDestinyRequest{
			SessionId: blob.SessionID, RoundNo: payload.RoundNo,
			PatternId: payload.PatternID, BuffChoice: payload.BuffChoice,
		})
	case "apply_pair":
		var payload struct {
			RoundNo int32 `json:"roundNo"`
			CardA   int32 `json:"cardA"`
			CardB   int32 `json:"cardB"`
		}
		if err := decodeOptions(command.Payload, &payload); err != nil {
			return gamekit.Result{}, err
		}
		_, err = e.server.ApplyPair(ctx, &matchpb.ApplyPairRequest{
			SessionId: blob.SessionID, RoundNo: payload.RoundNo,
			CardA: payload.CardA, CardB: payload.CardB,
		})
	case "destiny_draw":
		var payload struct {
			RoundNo int32 `json:"roundNo"`
		}
		if err := decodeOptions(command.Payload, &payload); err != nil {
			return gamekit.Result{}, err
		}
		_, err = e.server.ApplyDestinyDraw(ctx, &matchpb.ApplyDestinyDrawRequest{
			SessionId: blob.SessionID, RoundNo: payload.RoundNo,
		})
	case "complete_round":
		var payload struct {
			RoundNo int32 `json:"roundNo"`
		}
		if err := decodeOptions(command.Payload, &payload); err != nil {
			return gamekit.Result{}, err
		}
		_, err = e.server.CompleteRound(ctx, &matchpb.CompleteRoundRequest{
			SessionId: blob.SessionID, RoundNo: payload.RoundNo,
		})
	case "skip":
		_, err = e.server.SkipMatch(ctx, &matchpb.SkipMatchRequest{
			SessionId: blob.SessionID, UserId: session.UserID,
		})
	default:
		return gamekit.Result{}, fmt.Errorf("match: unsupported command %q", command.Type)
	}
	if err != nil {
		return gamekit.Result{}, err
	}
	return e.result(ctx, int64(sessionID))
}

func (e *MatchEngine) Settle(ctx context.Context, sessionID gamekit.SessionID) (gamekit.Settlement, error) {
	session, err := e.sessions.GetByID(ctx, int64(sessionID))
	if err != nil {
		return gamekit.Settlement{}, err
	}
	return gamekit.Settlement{State: session.State, Blob: session.Blob}, nil
}

func (e *MatchEngine) Snapshot(ctx context.Context, sessionID gamekit.SessionID) (gamekit.Snapshot, error) {
	return snapshot(ctx, e.sessions, int64(sessionID))
}

func (e *MatchEngine) result(ctx context.Context, sessionID int64) (gamekit.Result, error) {
	snapshot, err := snapshot(ctx, e.sessions, sessionID)
	if err != nil {
		return gamekit.Result{}, err
	}
	return gamekit.Result{State: snapshot.State, Blob: snapshot.Blob}, nil
}

func snapshot(ctx context.Context, sessions *gamekit.SessionStore, sessionID int64) (gamekit.Snapshot, error) {
	session, err := sessions.GetByID(ctx, sessionID)
	if err != nil {
		return gamekit.Snapshot{}, err
	}
	return gamekit.Snapshot{State: session.State, Blob: session.Blob, Version: session.Version}, nil
}

func decodeOptions(raw json.RawMessage, out any) error {
	if len(raw) == 0 {
		return nil
	}
	return json.Unmarshal(raw, out)
}

// Register 注册现有玩法引擎。
func Register(registry *gamekit.Registry, db *gorm.DB) error {
	for _, engine := range []gamekit.Engine{
		NewGashaponEngine(db),
		NewInfiniteEngine(db),
		NewMatchEngine(db),
	} {
		if err := registry.Register(engine); err != nil {
			return err
		}
	}
	return nil
}
