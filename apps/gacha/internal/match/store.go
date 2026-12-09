package match

import (
	"context"
	cryptorand "crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"lucky/pkg/utils/kafka"
	"lucky/pkg/utils/poolconfig"
	"lucky/pkg/utils/tenantctx"

	matchpb "lucky/apps/gacha/match"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

var (
	errNotFound        = errors.New("not found")
	errConflict        = errors.New("conflict")
	errInvalid         = errors.New("invalid")
	errUnauthenticated = errors.New("unauthenticated")
)

type Server struct {
	matchpb.UnimplementedMatchServer
	db *gorm.DB
}

func NewServer(db *gorm.DB) *Server {
	return &Server{db: db}
}

type poolRow struct {
	ID                int64      `gorm:"column:id"`
	Name              string     `gorm:"column:name"`
	Status            int32      `gorm:"column:status"`
	PriceFen          int64      `gorm:"column:price_fen"`
	RoundsPerPurchase int32      `gorm:"column:rounds_per_purchase"`
	MaxPairCount      int32      `gorm:"column:max_pair_count"`
	ConfigJSON        string     `gorm:"column:config_json"`
	Version           int32      `gorm:"column:version"`
	PublishedAt       *time.Time `gorm:"column:published_at"`
	CreatedAt         time.Time  `gorm:"column:created_at"`
	UpdatedAt         time.Time  `gorm:"column:updated_at"`
}

type prizeRow struct {
	ID               int64  `gorm:"column:id"`
	PoolID           int64  `gorm:"column:pool_id"`
	PrizeIndex       int32  `gorm:"column:prize_index"`
	TotalPairCount   int32  `gorm:"column:total_pair_count"`
	Quantity         int32  `gorm:"column:quantity"`
	Remaining        int32  `gorm:"column:remaining"`
	Name             string `gorm:"column:name"`
	Grade            string `gorm:"column:grade"`
	PrizeKind        int32  `gorm:"column:prize_kind"`
	CashFen          int64  `gorm:"column:cash_fen"`
	PointsAmount     int64  `gorm:"column:points_amount"`
	CouponTemplateNo string `gorm:"column:coupon_template_no"`
	SkuID            int64  `gorm:"column:sku_id"`
	ImageURL         string `gorm:"column:image_url"`
}

type sessionRow struct {
	ID                   int64      `gorm:"column:id"`
	RequestID            string     `gorm:"column:request_id"`
	PoolID               int64      `gorm:"column:pool_id"`
	PoolVersion          int32      `gorm:"column:pool_version"`
	UserID               int64      `gorm:"column:user_id"`
	State                int32      `gorm:"column:state"`
	CurrentRoundNo       int32      `gorm:"column:current_round_no"`
	TotalPairCount       int32      `gorm:"column:total_pair_count"`
	DestinyPattern       int32      `gorm:"column:destiny_pattern"`
	SecondDestinyPattern int32      `gorm:"column:second_destiny_pattern"`
	BuffOffered          int32      `gorm:"column:buff_offered"`
	BuffActive           int32      `gorm:"column:buff_active"`
	BuffChoice           int32      `gorm:"column:buff_choice"`
	EngineSeed           []byte     `gorm:"column:engine_seed"`
	PurchasedRounds      int32      `gorm:"column:purchased_rounds"`
	MaxPairCount         int32      `gorm:"column:max_pair_count"`
	PriceFen             int64      `gorm:"column:price_fen"`
	RulesJSON            string     `gorm:"column:rules_json"`
	AppearanceJSON       string     `gorm:"column:appearance_json"`
	PaymentID            *string    `gorm:"column:payment_id"`
	CreatedAt            time.Time  `gorm:"column:created_at"`
	UpdatedAt            time.Time  `gorm:"column:updated_at"`
	Awards               []awardRow `gorm:"-"`
}

type roundRow struct {
	ID         int64  `gorm:"column:id"`
	SessionID  int64  `gorm:"column:session_id"`
	RoundNo    int32  `gorm:"column:round_no"`
	State      int32  `gorm:"column:state"`
	StateJSON  string `gorm:"column:state_json"`
	PairCount  int32  `gorm:"column:pair_count"`
	ResultJSON string `gorm:"column:result_json"`
	Version    int64  `gorm:"column:version"`
}

type awardRow struct {
	ID               int64  `gorm:"column:id"`
	RequestID        string `gorm:"column:request_id"`
	PoolID           int64  `gorm:"column:pool_id"`
	UserID           int64  `gorm:"column:user_id"`
	PrizeIndex       int32  `gorm:"column:prize_index"`
	Unit             int32  `gorm:"column:unit"`
	Name             string `gorm:"column:name"`
	Grade            string `gorm:"column:grade"`
	PrizeKind        int32  `gorm:"column:prize_kind"`
	CashFen          int64  `gorm:"column:cash_fen"`
	PointsAmount     int64  `gorm:"column:points_amount"`
	CouponTemplateNo string `gorm:"column:coupon_template_no"`
	SkuID            int64  `gorm:"column:sku_id"`
	ImageURL         string `gorm:"column:image_url"`
}

type appearanceRow struct {
	FacePresetID int64 `gorm:"column:face_preset_id"`
	BackPresetID int64 `gorm:"column:back_preset_id"`
	Version      int64 `gorm:"column:version"`
}

type roundState struct {
	Deck                  []int32  `json:"deck"`
	DrawPos               int      `json:"drawPos"`
	Hand                  []int32  `json:"hand"`
	PairCount             int      `json:"pairCount"`
	AvailableDestiny      int      `json:"availableDestiny"`
	DestinyDraws          int      `json:"destinyDraws"`
	DestinyPairBonusGains int      `json:"destinyPairBonusGains"`
	Actions               []string `json:"actions"`
	SeedCommitment        string   `json:"seedCommitment,omitempty"`
}

type rules struct {
	SecondDestinyEnabled  bool  `json:"secondDestinyEnabled"`
	DeckStrategy          int   `json:"deckStrategy"`
	ChampionMinTotalPairs int32 `json:"championMinTotalPairs"`
	ChampionShareBps      int32 `json:"championShareBps"`
}

type championRow struct {
	TenantID         int64 `gorm:"column:tenant_id"`
	PoolID           int64 `gorm:"column:pool_id"`
	PoolVersion      int32 `gorm:"column:pool_version"`
	UserID           int64 `gorm:"column:user_id"`
	SessionID        int64 `gorm:"column:session_id"`
	TotalPairCount   int32 `gorm:"column:total_pair_count"`
	PendingIncomeFen int64 `gorm:"column:pending_income_fen"`
	Version          int64 `gorm:"column:version"`
	Exists           bool  `gorm:"-"`
}

type championPayoutEvent struct {
	PayoutID  int64  `json:"payoutId"`
	UserID    int64  `json:"userId"`
	AmountFen int64  `json:"amountFen"`
	Reason    string `json:"reason"`
}

func tenantID(ctx context.Context) (int64, error) {
	id, err := tenantctx.FromContext(ctx)
	if err != nil || id <= 0 {
		return 0, errUnauthenticated
	}
	return id, nil
}

func mapError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, errNotFound):
		return errNotFound
	case errors.Is(err, errUnauthenticated):
		return errUnauthenticated
	case errors.Is(err, errConflict):
		return errConflict
	case errors.Is(err, errInvalid):
		return errInvalid
	default:
		return err
	}
}

func (s *Server) StartSession(ctx context.Context, in *matchpb.StartSessionRequest) (*matchpb.SessionResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	in.RequestId = strings.TrimSpace(in.RequestId)
	if in.RequestId == "" || in.UserId <= 0 || in.PoolId <= 0 {
		return nil, errInvalid
	}
	if existing, err := s.loadSessionByRequest(ctx, s.db, tenant, in.RequestId); err == nil {
		if existing.UserID != in.UserId || existing.PoolID != in.PoolId {
			return nil, errConflict
		}
		return &matchpb.SessionResponse{Session: toSession(existing, existing.Awards)}, nil
	} else if !errors.Is(err, errNotFound) {
		return nil, err
	}

	seed := make([]byte, 32)
	if _, err := cryptorand.Read(seed); err != nil {
		return nil, err
	}
	var sessionID int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var p poolRow
		res := tx.Raw(`SELECT id, name, status, price_fen, rounds_per_purchase, max_pair_count,
			config_json, version, published_at, created_at, updated_at
			FROM match_pools WHERE tenant_id = ? AND id = ?`, tenant, in.PoolId).Scan(&p)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errNotFound
		}
		if p.Status != MatchPoolLive {
			return errConflict
		}
		appearance := fmt.Sprintf(`{"facePresetId":%d,"backPresetId":%d}`, in.FacePresetId, in.BackPresetId)
		buffOffered := rollBuffOffered(p.ConfigJSON)
		if err := tx.Exec(`INSERT INTO match_sessions
			(tenant_id, request_id, pool_id, pool_version, user_id, state, current_round_no,
			 total_pair_count, destiny_pattern, second_destiny_pattern, buff_offered, engine_seed,
			 purchased_rounds, max_pair_count, price_fen, rules_json, appearance_json, payment_id, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, 0, 1, 0, 0, 0, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())`,
			tenant, in.RequestId, in.PoolId, p.Version, in.UserId, buffOffered, seed,
			p.RoundsPerPurchase, p.MaxPairCount, p.PriceFen, p.ConfigJSON, appearance, nullString(in.PaymentId)).Error; err != nil {
			return err
		}
		if err := tx.Raw("SELECT LAST_INSERT_ID()").Scan(&sessionID).Error; err != nil {
			return err
		}
		if in.FacePresetId > 0 || in.BackPresetId > 0 {
			if err := tx.Exec(`INSERT INTO match_user_appearances
				(tenant_id, user_id, pool_id, pool_version, face_preset_id, back_preset_id, version, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, 1, NOW())
				ON DUPLICATE KEY UPDATE face_preset_id=VALUES(face_preset_id),
					back_preset_id=VALUES(back_preset_id), version=version+1, updated_at=NOW()`,
				tenant, in.UserId, in.PoolId, p.Version, in.FacePresetId, in.BackPresetId).Error; err != nil {
				return err
			}
		}
		return tx.Exec(`INSERT INTO match_records
			(tenant_id, request_id, pool_id, user_id, purchased_rounds, total_pair_count, status, created_at)
			VALUES (?, ?, ?, ?, ?, 0, 0, NOW())`,
			tenant, in.RequestId, in.PoolId, in.UserId, p.RoundsPerPurchase).Error
	})
	if err != nil {
		// 并发同 request_id：另一个请求可能已经插入成功，撞唯一键后读回已有会话。
		if existing, e := s.loadSessionByRequest(ctx, s.db, tenant, in.RequestId); e == nil {
			if existing.UserID != in.UserId || existing.PoolID != in.PoolId {
				return nil, errConflict
			}
			return &matchpb.SessionResponse{Session: toSession(existing, existing.Awards)}, nil
		}
		return nil, err
	}
	session, err := s.loadSession(ctx, s.db, tenant, sessionID)
	if err != nil {
		return nil, err
	}
	return &matchpb.SessionResponse{Session: toSession(session, nil)}, nil
}

func (s *Server) SelectDestiny(ctx context.Context, in *matchpb.SelectDestinyRequest) (*matchpb.SessionResponse, error) {
	return s.selectDestiny(ctx, in, false)
}

func (s *Server) SelectSecondDestiny(ctx context.Context, in *matchpb.SelectDestinyRequest) (*matchpb.SessionResponse, error) {
	return s.selectDestiny(ctx, in, true)
}

func (s *Server) selectDestiny(ctx context.Context, in *matchpb.SelectDestinyRequest, second bool) (*matchpb.SessionResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if in.PatternId < 1 || in.PatternId > 9 {
		return nil, errInvalid
	}
	if in.BuffChoice < 0 || in.BuffChoice > 9 {
		return nil, errInvalid
	}
	var session *sessionRow
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		sess, err := s.loadSessionForUpdate(ctx, tx, tenant, in.SessionId)
		if err != nil {
			return err
		}
		var r rules
		_ = json.Unmarshal([]byte(sess.RulesJSON), &r)
		if second {
			if sess.State != MatchSessionAwaitingSecondDestiny || !r.SecondDestinyEnabled {
				return errConflict
			}
			sess.SecondDestinyPattern = in.PatternId
			sess.State = MatchSessionPlaying
			if err := tx.Exec(`UPDATE match_sessions SET second_destiny_pattern=?, state=?, updated_at=NOW()
				WHERE tenant_id=? AND id=?`, in.PatternId, sess.State, tenant, sess.ID).Error; err != nil {
				return err
			}
			if err := s.createRound(ctx, tx, tenant, sess, 1); err != nil {
				return err
			}
		} else {
			if sess.State != MatchSessionAwaitingDestiny {
				return errConflict
			}
			if in.BuffChoice > 0 && sess.BuffOffered != 1 {
				return errConflict
			}
			sess.DestinyPattern = in.PatternId
			sess.BuffChoice = in.BuffChoice
			if in.BuffChoice == in.PatternId {
				sess.BuffActive = 1
			} else {
				sess.BuffActive = 0
			}
			if r.SecondDestinyEnabled {
				sess.State = MatchSessionAwaitingSecondDestiny
				if err := tx.Exec(`UPDATE match_sessions SET destiny_pattern=?, buff_active=?, buff_choice=?, state=?, updated_at=NOW()
					WHERE tenant_id=? AND id=?`, in.PatternId, sess.BuffActive, sess.BuffChoice, sess.State, tenant, sess.ID).Error; err != nil {
					return err
				}
			} else {
				sess.State = MatchSessionPlaying
				if err := tx.Exec(`UPDATE match_sessions SET destiny_pattern=?, buff_active=?, buff_choice=?, state=?, updated_at=NOW()
					WHERE tenant_id=? AND id=?`, in.PatternId, sess.BuffActive, sess.BuffChoice, sess.State, tenant, sess.ID).Error; err != nil {
					return err
				}
				if err := s.createRound(ctx, tx, tenant, sess, 1); err != nil {
					return err
				}
			}
		}
		session = sess
		return nil
	})
	if err != nil {
		return nil, err
	}
	session, err = s.loadSession(ctx, s.db, tenant, session.ID)
	if err != nil {
		return nil, err
	}
	return &matchpb.SessionResponse{Session: toSession(session, session.Awards)}, nil
}

// rollBuffOffered 按池配置 bufChanceBps 决定本局是否出现超吉BUFF互动。
// 未配置时默认 10000（必出），保持当前体验；0 表示不出。
func rollBuffOffered(configJSON string) int32 {
	var cfg struct {
		BuffChanceBps *int32 `json:"buffChanceBps"`
	}
	chance := int32(10000)
	if json.Unmarshal([]byte(configJSON), &cfg) == nil && cfg.BuffChanceBps != nil {
		chance = *cfg.BuffChanceBps
	}
	if chance <= 0 {
		return 0
	}
	if chance >= 10000 {
		return 1
	}
	var b [2]byte
	if _, err := cryptorand.Read(b[:]); err != nil {
		return 0
	}
	if int32(binary.BigEndian.Uint16(b[:]))%10000 < chance {
		return 1
	}
	return 0
}

func (s *Server) createRound(ctx context.Context, tx *gorm.DB, tenant int64, session *sessionRow, roundNo int32) error {
	deck, _, err := dealMatchDeck(session.EngineSeed, session.ID, roundNo, session.MaxPairCount,
		session.DestinyPattern, session.SecondDestinyPattern, parseDeckPlan(session.RulesJSON), session.BuffActive == 1)
	if err != nil {
		return err
	}
	state := roundState{Deck: deck, DrawPos: 9}
	state.Hand = append(state.Hand, deck[:9]...)
	state.AvailableDestiny = countDestinyInHand(state.Hand, session.DestinyPattern, session.SecondDestinyPattern)
	roundSeed := matchRoundSeed(session.EngineSeed, session.ID, roundNo)
	seedHash := sha256.Sum256(roundSeed[:])
	state.SeedCommitment = hex.EncodeToString(seedHash[:])
	stateJSON, _ := json.Marshal(state)
	roundStateValue := int32(1)
	resultJSON := ""
	// 起手9张且无对子时，按规则不能再补牌，直接进入可完成状态。
	if terminal(session, &state) {
		roundStateValue = 2
		resultJSON = string(stateJSON)
	}
	return tx.Exec(`INSERT INTO match_rounds
		(tenant_id, session_id, round_no, state, state_json, result_json, pair_count, version, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, 0, 1, NOW(), NOW())
		ON DUPLICATE KEY UPDATE updated_at=NOW()`,
		tenant, session.ID, roundNo, roundStateValue, string(stateJSON), resultJSON).Error
}

func (s *Server) GetRound(ctx context.Context, in *matchpb.GetRoundRequest) (*matchpb.RoundResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	session, err := s.loadSession(ctx, s.db, tenant, in.SessionId)
	if err != nil {
		return nil, err
	}
	round, err := s.loadRound(ctx, s.db, tenant, in.SessionId, in.RoundNo)
	if err != nil {
		return nil, err
	}
	return &matchpb.RoundResponse{Round: toRound(session, round)}, nil
}

func (s *Server) ApplyPair(ctx context.Context, in *matchpb.ApplyPairRequest) (*matchpb.RoundResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	var out *matchpb.RoundResponse
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		session, err := s.loadSessionForUpdate(ctx, tx, tenant, in.SessionId)
		if err != nil {
			return err
		}
		if session.State != MatchSessionPlaying {
			return status.Error(codes.FailedPrecondition, "session is not playing")
		}
		round, err := s.loadRoundForUpdate(ctx, tx, tenant, in.SessionId, in.RoundNo)
		if err != nil {
			return err
		}
		if round.State == MatchRoundResolved || round.State == MatchRoundSkipped {
			return status.Error(codes.FailedPrecondition, "round already resolved")
		}
		var state roundState
		if err := json.Unmarshal([]byte(round.StateJSON), &state); err != nil {
			return err
		}
		ia, ib := indexOf(state.Hand, in.CardA), indexOf(state.Hand, in.CardB)
		if ia < 0 || ib < 0 || ia == ib {
			return status.Error(codes.InvalidArgument, "cards not in hand")
		}
		if patternOf(in.CardA) != patternOf(in.CardB) {
			return status.Error(codes.FailedPrecondition, "cards do not match")
		}
		pattern := patternOf(in.CardA)
		state.Hand = append(state.Hand[:max(ia, ib)], state.Hand[max(ia, ib)+1:]...)
		state.Hand = append(state.Hand[:min(ia, ib)], state.Hand[min(ia, ib)+1:]...)
		state.PairCount++
		state.Actions = append(state.Actions, fmt.Sprintf("pair:%d:%d", in.CardA, in.CardB))
		if bonus := destinyPairBonus(session, pattern); bonus > 0 {
			state.AvailableDestiny += bonus
			state.DestinyPairBonusGains += bonus
		}
		// 规则页：消除两张后从牌堆再拿1张（不是补满到9张）。
		drawOneCard(&state, session)
		round.PairCount = int32(state.PairCount)
		if terminal(session, &state) {
			round.State = MatchRoundResolved
			result, _ := json.Marshal(state)
			round.ResultJSON = string(result)
		}
		stateJSON, _ := json.Marshal(state)
		round.StateJSON = string(stateJSON)
		if err := tx.Exec(`UPDATE match_rounds SET state=?, state_json=?, pair_count=?, result_json=?, version=version+1, updated_at=NOW()
			WHERE tenant_id=? AND id=?`, round.State, round.StateJSON, round.PairCount, round.ResultJSON, tenant, round.ID).Error; err != nil {
			return err
		}
		out = &matchpb.RoundResponse{Round: toRound(session, round)}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Server) ApplyDestinyDraw(ctx context.Context, in *matchpb.ApplyDestinyDrawRequest) (*matchpb.RoundResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	var out *matchpb.RoundResponse
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		session, err := s.loadSessionForUpdate(ctx, tx, tenant, in.SessionId)
		if err != nil {
			return err
		}
		if session.State != MatchSessionPlaying {
			return status.Error(codes.FailedPrecondition, "session is not playing")
		}
		round, err := s.loadRoundForUpdate(ctx, tx, tenant, in.SessionId, in.RoundNo)
		if err != nil {
			return err
		}
		if round.State == MatchRoundResolved || round.State == MatchRoundSkipped {
			return status.Error(codes.FailedPrecondition, "round already resolved")
		}
		var state roundState
		if err := json.Unmarshal([]byte(round.StateJSON), &state); err != nil {
			return err
		}
		// 规则页：卡桌9个位置占满且无牌可碰时，不能再用吉祥数补牌。
		if hasPair(state.Hand) || state.AvailableDestiny <= 0 || len(state.Hand) >= 9 || state.DrawPos >= len(state.Deck) {
			return status.Error(codes.FailedPrecondition, "destiny draw unavailable")
		}
		state.AvailableDestiny--
		drawOneCard(&state, session)
		state.DestinyDraws++
		state.Actions = append(state.Actions, fmt.Sprintf("destiny_draw:%d", state.Hand[len(state.Hand)-1]))
		if terminal(session, &state) {
			round.State = MatchRoundResolved
			result, _ := json.Marshal(state)
			round.ResultJSON = string(result)
		}
		stateJSON, _ := json.Marshal(state)
		round.StateJSON = string(stateJSON)
		if err := tx.Exec(`UPDATE match_rounds SET state=?, state_json=?, result_json=?, version=version+1, updated_at=NOW()
			WHERE tenant_id=? AND id=?`, round.State, round.StateJSON, round.ResultJSON, tenant, round.ID).Error; err != nil {
			return err
		}
		out = &matchpb.RoundResponse{Round: toRound(session, round)}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Server) CompleteRound(ctx context.Context, in *matchpb.CompleteRoundRequest) (*matchpb.SessionResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	var session *sessionRow
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		sess, err := s.loadSessionForUpdate(ctx, tx, tenant, in.SessionId)
		if err != nil {
			return err
		}
		if sess.State != MatchSessionPlaying {
			return errConflict
		}
		round, err := s.loadRoundForUpdate(ctx, tx, tenant, in.SessionId, in.RoundNo)
		if err != nil {
			return err
		}
		if round.State == MatchRoundSkipped {
			return errConflict
		}
		if round.State != MatchRoundResolved {
			var state roundState
			if err := json.Unmarshal([]byte(round.StateJSON), &state); err != nil {
				return err
			}
			if !terminal(sess, &state) {
				return errConflict
			}
			result, _ := json.Marshal(state)
			round.State = MatchRoundResolved
			round.ResultJSON = string(result)
			if err := tx.Exec(`UPDATE match_rounds SET state=?, result_json=?, version=version+1, updated_at=NOW()
				WHERE tenant_id=? AND id=?`, round.State, round.ResultJSON, tenant, round.ID).Error; err != nil {
				return err
			}
		}
		sess.TotalPairCount += round.PairCount
		sess.CurrentRoundNo++
		if sess.CurrentRoundNo <= sess.PurchasedRounds {
			sess.State = MatchSessionPlaying
			if err := tx.Exec(`UPDATE match_sessions SET total_pair_count=?, current_round_no=?, state=?, updated_at=NOW()
				WHERE tenant_id=? AND id=?`, sess.TotalPairCount, sess.CurrentRoundNo, sess.State, tenant, sess.ID).Error; err != nil {
				return err
			}
			if err := s.createRound(ctx, tx, tenant, sess, sess.CurrentRoundNo); err != nil {
				return err
			}
		} else {
			sess.State = MatchSessionCompleted
			if err := tx.Exec(`UPDATE match_sessions SET total_pair_count=?, current_round_no=?, state=?, updated_at=NOW()
				WHERE tenant_id=? AND id=?`, sess.TotalPairCount, sess.CurrentRoundNo, sess.State, tenant, sess.ID).Error; err != nil {
				return err
			}
			if err := s.settle(ctx, tx, tenant, sess); err != nil {
				return err
			}
		}
		session = sess
		return nil
	})
	if err != nil {
		return nil, err
	}
	kafka.NotifyOutbox(kafka.OutboxNotifyGacha)
	session, err = s.loadSession(ctx, s.db, tenant, session.ID)
	if err != nil {
		return nil, err
	}
	return &matchpb.SessionResponse{Session: toSession(session, session.Awards)}, nil
}

func (s *Server) settle(ctx context.Context, tx *gorm.DB, tenant int64, session *sessionRow) error {
	var p prizeRow
	res := tx.Raw(`SELECT id, pool_id, prize_index, total_pair_count, quantity, remaining, name, grade, prize_kind,
		cash_fen, points_amount, coupon_template_no, sku_id, image_url
		FROM match_prizes WHERE tenant_id=? AND pool_id=? AND total_pair_count<=?
		ORDER BY total_pair_count DESC LIMIT 1`,
		tenant, session.PoolID, session.TotalPairCount).Scan(&p)
	if res.Error != nil {
		return res.Error
	}
	reward := map[string]any{"totalPairCount": session.TotalPairCount}
	// 有奖品时结算先保持 CREATED，等 worker 发奖成功后置为 GRANTED；
	// 没有命中档位时不存在发奖动作，直接 GRANTED。
	settlementStatus := MatchSettlementGranted
	if res.RowsAffected > 0 {
		stock := tx.Exec(`UPDATE match_prizes SET remaining=remaining-1, updated_at=NOW()
			WHERE tenant_id=? AND id=? AND remaining>0`, tenant, p.ID)
		if stock.Error != nil {
			return stock.Error
		}
		if stock.RowsAffected != 1 {
			return errConflict
		}
		settlementStatus = MatchSettlementCreated
		reward["prizeIndex"] = p.PrizeIndex
		reward["name"] = p.Name
		if err := tx.Exec(`INSERT INTO match_awards
			(tenant_id, request_id, pool_id, user_id, prize_index, unit, prize_kind,
			 cash_fen, points_amount, coupon_template_no, sku_id, grant_status, created_at)
			VALUES (?, ?, ?, ?, ?, 1, ?, ?, ?, ?, ?, ?, NOW())`,
			tenant, session.RequestID, session.PoolID, session.UserID, p.PrizeIndex, p.PrizeKind,
			p.CashFen, p.PointsAmount, p.CouponTemplateNo, p.SkuID, MatchAwardPending).Error; err != nil {
			return err
		}
		if err := s.saveOutbox(ctx, tx, tenant, "match.prize.grant:"+session.RequestID,
			session.RequestID, "match.prize.grant", p); err != nil {
			return err
		}
	}
	if err := s.applyChampion(ctx, tx, tenant, session); err != nil {
		return err
	}
	rewardJSON, _ := json.Marshal(reward)
	hash := sha256.Sum256(rewardJSON)
	if err := tx.Exec(`INSERT INTO match_settlements
		(tenant_id, session_id, total_pair_count, result_hash, reward_json, status, version, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, 1, NOW(), NOW())
		ON DUPLICATE KEY UPDATE updated_at=NOW()`,
		tenant, session.ID, session.TotalPairCount, hash[:], string(rewardJSON), settlementStatus).Error; err != nil {
		return err
	}
	if err := tx.Exec(`UPDATE match_records SET total_pair_count=?, status=? WHERE tenant_id=? AND request_id=?`,
		session.TotalPairCount, MatchRecordCompleted, tenant, session.RequestID).Error; err != nil {
		return err
	}
	return s.saveOutbox(ctx, tx, tenant, "match.final_settled:"+session.RequestID,
		session.RequestID, "match.final_settled", reward)
}

// applyChampion 按 server_v2 规则更新对对碰冠军并生成冠军收益发放事件。
func (s *Server) applyChampion(ctx context.Context, tx *gorm.DB, tenant int64, session *sessionRow) error {
	var r rules
	_ = json.Unmarshal([]byte(session.RulesJSON), &r)
	if r.ChampionMinTotalPairs <= 0 || r.ChampionShareBps <= 0 {
		return nil
	}
	if r.ChampionShareBps > 10000 || session.PriceFen < 0 ||
		(r.ChampionShareBps > 0 && session.PriceFen > math.MaxInt64/int64(r.ChampionShareBps)) {
		return errInvalid
	}
	event := tx.Exec(`INSERT IGNORE INTO match_champion_events (session_id, tenant_id, created_at)
		VALUES (?, ?, NOW())`, session.ID, tenant)
	if event.Error != nil {
		return event.Error
	}
	if event.RowsAffected == 0 {
		return nil
	}
	amount := session.PriceFen * int64(r.ChampionShareBps) / 10000
	var current championRow
	res := tx.Raw(`SELECT tenant_id, pool_id, pool_version, user_id, session_id, total_pair_count,
		pending_income_fen, version FROM match_champions
		WHERE tenant_id=? AND pool_id=? AND pool_version=? FOR UPDATE`,
		tenant, session.PoolID, session.PoolVersion).Scan(&current)
	if res.Error != nil {
		return res.Error
	}
	current.Exists = res.RowsAffected > 0
	next := current
	if current.Exists && current.UserID != session.UserID && current.SessionID != session.ID {
		if amount > 0 && next.PendingIncomeFen > math.MaxInt64-amount {
			return errInvalid
		}
		next.PendingIncomeFen += amount
	}
	qualifies := session.TotalPairCount >= r.ChampionMinTotalPairs &&
		(!current.Exists || session.TotalPairCount > current.TotalPairCount)
	var payoutUser, payoutSession, payoutAmount int64
	changed := false
	switch {
	case qualifies && (!current.Exists || current.UserID != session.UserID):
		if current.Exists && next.PendingIncomeFen > 0 {
			payoutUser, payoutSession, payoutAmount = current.UserID, current.SessionID, next.PendingIncomeFen
		}
		next = championRow{
			TenantID: tenant, PoolID: session.PoolID, PoolVersion: session.PoolVersion,
			UserID: session.UserID, SessionID: session.ID, TotalPairCount: session.TotalPairCount,
			PendingIncomeFen: 0, Exists: true,
		}
		changed = true
	case qualifies:
		next.UserID, next.SessionID, next.TotalPairCount = session.UserID, session.ID, session.TotalPairCount
		next.Exists, changed = true, true
	case next.PendingIncomeFen != current.PendingIncomeFen:
		changed = true
	}
	if !current.Exists {
		if next.Exists {
			if err := tx.Exec(`INSERT INTO match_champions
				(tenant_id, pool_id, pool_version, user_id, session_id, total_pair_count,
				 pending_income_fen, version, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, 1, NOW(), NOW())`,
				next.TenantID, next.PoolID, next.PoolVersion, next.UserID, next.SessionID,
				next.TotalPairCount, next.PendingIncomeFen).Error; err != nil {
				return err
			}
		}
	} else if changed {
		updated := tx.Exec(`UPDATE match_champions SET user_id=?, session_id=?, total_pair_count=?,
			pending_income_fen=?, version=version+1, updated_at=NOW()
			WHERE tenant_id=? AND pool_id=? AND pool_version=? AND version=?`,
			next.UserID, next.SessionID, next.TotalPairCount, next.PendingIncomeFen,
			tenant, session.PoolID, session.PoolVersion, current.Version)
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return errConflict
		}
	}
	if payoutAmount > 0 {
		if err := tx.Exec(`INSERT INTO match_champion_payouts
			(tenant_id, pool_id, pool_version, user_id, displaced_session_id, amount_fen, status, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, 0, NOW(), NOW())`,
			tenant, session.PoolID, session.PoolVersion, payoutUser, payoutSession, payoutAmount).Error; err != nil {
			return err
		}
		var payoutID int64
		if err := tx.Raw(`SELECT LAST_INSERT_ID()`).Scan(&payoutID).Error; err != nil {
			return err
		}
		payload := championPayoutEvent{PayoutID: payoutID, UserID: payoutUser, AmountFen: payoutAmount, Reason: "memory match champion displaced"}
		if err := s.saveOutbox(ctx, tx, tenant,
			fmt.Sprintf("match.champion.payout:%d", payoutSession),
			fmt.Sprintf("%d", payoutSession), "match.champion.payout", payload); err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) GetSession(ctx context.Context, in *matchpb.GetSessionRequest) (*matchpb.SessionResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	session, err := s.loadSession(ctx, s.db, tenant, in.SessionId)
	if err != nil {
		return nil, err
	}
	if in.UserId > 0 && session.UserID != in.UserId {
		return nil, errConflict
	}
	return &matchpb.SessionResponse{Session: toSession(session, session.Awards)}, nil
}

func (s *Server) GetSessionByRequest(ctx context.Context, in *matchpb.GetSessionByRequestRequest) (*matchpb.SessionResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	session, err := s.loadSessionByRequest(ctx, s.db, tenant, in.RequestId)
	if err != nil {
		if errors.Is(err, errNotFound) {
			return nil, status.Error(codes.NotFound, "session not found")
		}
		return nil, err
	}
	if in.UserId > 0 && session.UserID != in.UserId {
		return nil, status.Error(codes.FailedPrecondition, "session belongs to another user")
	}
	return &matchpb.SessionResponse{Session: toSession(session, session.Awards)}, nil
}

func (s *Server) SkipMatch(ctx context.Context, in *matchpb.SkipMatchRequest) (*matchpb.SessionResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Exec(`UPDATE match_sessions SET state=?, updated_at=NOW()
		WHERE tenant_id=? AND id=? AND user_id=? AND state IN (?,?,?)`,
		MatchSessionExpired, tenant, in.SessionId, in.UserId,
		MatchSessionAwaitingDestiny, MatchSessionPlaying, MatchSessionAwaitingSecondDestiny).Error; err != nil {
		return nil, err
	}
	return s.GetSession(ctx, &matchpb.GetSessionRequest{SessionId: in.SessionId, UserId: in.UserId})
}

func (s *Server) GetAppearance(ctx context.Context, in *matchpb.GetAppearanceRequest) (*matchpb.AppearanceResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	var a appearanceRow
	res := s.db.WithContext(ctx).Raw(`SELECT face_preset_id, back_preset_id, version
		FROM match_user_appearances WHERE tenant_id=? AND user_id=? AND pool_id=?
		ORDER BY pool_version DESC LIMIT 1`, tenant, in.UserId, in.PoolId).Scan(&a)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return &matchpb.AppearanceResponse{}, nil
	}
	return &matchpb.AppearanceResponse{Appearance: &matchpb.Appearance{
		FacePresetId: a.FacePresetID, BackPresetId: a.BackPresetID, Version: a.Version,
	}}, nil
}

func (s *Server) SetAppearance(ctx context.Context, in *matchpb.SetAppearanceRequest) (*matchpb.AppearanceResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Exec(`INSERT INTO match_user_appearances
		(tenant_id, user_id, pool_id, pool_version, face_preset_id, back_preset_id, version, updated_at)
		VALUES (?, ?, ?, 1, ?, ?, 1, NOW())
		ON DUPLICATE KEY UPDATE face_preset_id=VALUES(face_preset_id),
			back_preset_id=VALUES(back_preset_id), version=version+1, updated_at=NOW()`,
		tenant, in.UserId, in.PoolId, in.FacePresetId, in.BackPresetId).Error
	if err != nil {
		return nil, err
	}
	return s.GetAppearance(ctx, &matchpb.GetAppearanceRequest{UserId: in.UserId, PoolId: in.PoolId})
}

// Admin pool management.

func (s *Server) CreatePool(ctx context.Context, in *matchpb.CreatePoolRequest) (*matchpb.PoolResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Name) == "" || in.PriceFen <= 0 || in.RoundsPerPurchase < 1 || in.RoundsPerPurchase > 100 ||
		in.MaxPairCount < 1 || in.MaxPairCount > 27 || len(in.Prizes) == 0 {
		return nil, errInvalid
	}
	if err := validateDeckConfig(in.ConfigJson, in.MaxPairCount); err != nil {
		return nil, err
	}
	if _, _, err := poolconfig.ParseEligibilityBindings(defaultJSON(in.ConfigJson)); err != nil {
		return nil, fmt.Errorf("%w: %v", errInvalid, err)
	}
	var poolID int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`INSERT INTO match_pools
			(tenant_id, name, status, price_fen, rounds_per_purchase, max_pair_count, config_json, version, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, 1, NOW(), NOW())`,
			tenant, in.Name, MatchPoolDraft, in.PriceFen, in.RoundsPerPurchase, in.MaxPairCount, defaultJSON(in.ConfigJson)).Error; err != nil {
			return err
		}
		if err := tx.Raw("SELECT LAST_INSERT_ID()").Scan(&poolID).Error; err != nil {
			return err
		}
		return insertMatchPrizes(ctx, tx, tenant, poolID, in.Prizes)
	})
	if err != nil {
		return nil, err
	}
	return s.GetPool(ctx, &matchpb.GetPoolRequest{PoolId: poolID})
}

func (s *Server) UpdatePool(ctx context.Context, in *matchpb.UpdatePoolRequest) (*matchpb.PoolResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var p poolRow
		res := tx.Raw(`SELECT id, name, status, price_fen, rounds_per_purchase, max_pair_count, config_json, version, published_at, created_at, updated_at
			FROM match_pools WHERE tenant_id=? AND id=? FOR UPDATE`, tenant, in.PoolId).Scan(&p)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errNotFound
		}
		if p.Status != MatchPoolDraft && p.Status != MatchPoolOffline && p.Status != MatchPoolLive {
			return errConflict
		}
		// 进行中的赏池允许编辑；已有牌局记录时只允许改名称/价格，避免影响已发牌和库存。
		if p.Status == MatchPoolLive {
			var sessionCount int64
			if err := tx.Raw(`SELECT COUNT(*) FROM match_sessions WHERE tenant_id=? AND pool_id=?`,
				tenant, in.PoolId).Scan(&sessionCount).Error; err != nil {
				return err
			}
			if sessionCount > 0 {
				if in.RoundsPerPurchase > 0 && in.RoundsPerPurchase != p.RoundsPerPurchase {
					return errConflict
				}
				if in.MaxPairCount > 0 && in.MaxPairCount != p.MaxPairCount {
					return errConflict
				}
				if in.ConfigJson != "" && in.ConfigJson != p.ConfigJSON {
					return errConflict
				}
				if len(in.Prizes) > 0 {
					return errConflict
				}
				name := p.Name
				if in.Name != "" {
					name = strings.TrimSpace(in.Name)
					if name == "" || len([]rune(name)) > 64 {
						return errInvalid
					}
				}
				price := p.PriceFen
				if in.PriceFen > 0 {
					price = in.PriceFen
				}
				return tx.Exec(`UPDATE match_pools SET name=?, price_fen=?, version=version+1, updated_at=NOW()
					WHERE tenant_id=? AND id=?`, name, price, tenant, in.PoolId).Error
			}
		}
		name, price := p.Name, p.PriceFen
		rounds, maxPairs, config := p.RoundsPerPurchase, p.MaxPairCount, p.ConfigJSON
		if in.Name != "" {
			name = in.Name
		}
		if in.PriceFen > 0 {
			price = in.PriceFen
		}
		if in.RoundsPerPurchase > 0 {
			rounds = in.RoundsPerPurchase
		}
		if in.MaxPairCount > 0 {
			maxPairs = in.MaxPairCount
		}
		if in.ConfigJson != "" {
			config = in.ConfigJson
		}
		if rounds < 1 || rounds > 100 || maxPairs < 1 || maxPairs > 27 {
			return errInvalid
		}
		if err := validateDeckConfig(config, maxPairs); err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE match_pools SET name=?, price_fen=?, rounds_per_purchase=?,
			max_pair_count=?, config_json=?, version=version+1, updated_at=NOW()
			WHERE tenant_id=? AND id=?`, name, price, rounds, maxPairs, config, tenant, in.PoolId).Error; err != nil {
			return err
		}
		if len(in.Prizes) > 0 {
			if err := tx.Exec("DELETE FROM match_prizes WHERE tenant_id=? AND pool_id=?", tenant, in.PoolId).Error; err != nil {
				return err
			}
			if err := insertMatchPrizes(ctx, tx, tenant, in.PoolId, in.Prizes); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetPool(ctx, &matchpb.GetPoolRequest{PoolId: in.PoolId})
}

func (s *Server) PublishPool(ctx context.Context, in *matchpb.PoolKeyRequest) (*matchpb.PoolResponse, error) {
	resp, err := s.setPoolStatus(ctx, in.PoolId, MatchPoolDraft, MatchPoolLive)
	if err == nil {
		return resp, nil
	}
	// 已下线的赏池允许重新上架。
	return s.setPoolStatus(ctx, in.PoolId, MatchPoolOffline, MatchPoolLive)
}

func (s *Server) OfflinePool(ctx context.Context, in *matchpb.PoolKeyRequest) (*matchpb.PoolResponse, error) {
	return s.setPoolStatus(ctx, in.PoolId, MatchPoolLive, MatchPoolOffline)
}

func (s *Server) setPoolStatus(ctx context.Context, poolID int64, from, to int32) (*matchpb.PoolResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	res := s.db.WithContext(ctx).Exec(`UPDATE match_pools SET status=?, published_at=IF(?=?, NOW(), published_at), version=version+1, updated_at=NOW()
		WHERE tenant_id=? AND id=? AND status=?`, to, to, MatchPoolLive, tenant, poolID, from)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, errConflict
	}
	return s.GetPool(ctx, &matchpb.GetPoolRequest{PoolId: poolID})
}

func (s *Server) ListRecords(ctx context.Context, in *matchpb.ListRecordsRequest) (*matchpb.ListRecordsResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if in.UserId <= 0 {
		return nil, errInvalid
	}
	limit := int(in.PageSize)
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset := parseOffset(in.PageToken)
	var total int64
	if err := s.db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM match_records
		WHERE tenant_id=? AND user_id=? AND status=?`, tenant, in.UserId, MatchRecordCompleted).Scan(&total).Error; err != nil {
		return nil, err
	}
	var rows []struct {
		ID              int64  `gorm:"column:id"`
		RequestID       string `gorm:"column:request_id"`
		PoolID          int64  `gorm:"column:pool_id"`
		PoolName        string `gorm:"column:pool_name"`
		PurchasedRounds int32  `gorm:"column:purchased_rounds"`
		TotalPairCount  int32  `gorm:"column:total_pair_count"`
		Status          int32  `gorm:"column:status"`
		PriceFen        int64  `gorm:"column:price_fen"`
		CreatedAt       int64  `gorm:"column:created_at"`
	}
	if err := s.db.WithContext(ctx).Raw(`SELECT r.id, r.request_id, r.pool_id, COALESCE(p.name, '') AS pool_name,
		r.purchased_rounds, r.total_pair_count, r.status,
		COALESCE(s.price_fen, 0) AS price_fen, UNIX_TIMESTAMP(r.created_at) AS created_at
		FROM match_records r
		LEFT JOIN match_pools p ON p.tenant_id=r.tenant_id AND p.id=r.pool_id
		LEFT JOIN match_sessions s ON s.tenant_id=r.tenant_id AND s.request_id=r.request_id
		WHERE r.tenant_id=? AND r.user_id=? AND r.status=?
		ORDER BY r.id DESC LIMIT ? OFFSET ?`, tenant, in.UserId, MatchRecordCompleted, limit, offset).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &matchpb.ListRecordsResponse{Total: total}
	for _, row := range rows {
		record := &matchpb.Record{
			Id: row.ID, RequestId: row.RequestID, PoolId: row.PoolID, PoolName: row.PoolName,
			PurchasedRounds: row.PurchasedRounds, TotalPairCount: row.TotalPairCount,
			Status: row.Status, PriceFen: row.PriceFen, CreatedAt: row.CreatedAt,
		}
		awards, err := s.loadAwards(ctx, tenant, row.RequestID, in.UserId)
		if err != nil {
			return nil, err
		}
		for _, a := range awards {
			record.Awards = append(record.Awards, &matchpb.Award{
				PrizeIndex: a.PrizeIndex, Unit: a.Unit, Name: a.Name, Grade: a.Grade,
				PrizeKind: matchpb.PrizeKind(a.PrizeKind), CashFen: a.CashFen,
				PointsAmount: a.PointsAmount, CouponTemplateNo: a.CouponTemplateNo, SkuId: a.SkuID,
				ImageUrl: a.ImageURL,
			})
		}
		out.Records = append(out.Records, record)
	}
	if len(rows) == limit {
		out.NextPageToken = fmt.Sprintf("%d", offset+limit)
	}
	return out, nil
}

func (s *Server) GetPool(ctx context.Context, in *matchpb.GetPoolRequest) (*matchpb.PoolResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	var p poolRow
	res := s.db.WithContext(ctx).Raw(`SELECT id, name, status, price_fen, rounds_per_purchase, max_pair_count,
		config_json, version, published_at, created_at, updated_at FROM match_pools WHERE tenant_id=? AND id=?`, tenant, in.PoolId).Scan(&p)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, errNotFound
	}
	prizes, err := s.loadPrizes(ctx, tenant, in.PoolId)
	if err != nil {
		return nil, err
	}
	return &matchpb.PoolResponse{Pool: toPool(p, prizes)}, nil
}

func (s *Server) GetChampion(ctx context.Context, in *matchpb.GetChampionRequest) (*matchpb.GetChampionResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if in.PoolId <= 0 {
		return nil, errInvalid
	}
	var row championRow
	res := s.db.WithContext(ctx).Raw(`SELECT user_id, total_pair_count, pending_income_fen
		FROM match_champions WHERE tenant_id=? AND pool_id=? ORDER BY pool_version DESC LIMIT 1`,
		tenant, in.PoolId).Scan(&row)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return &matchpb.GetChampionResponse{Champion: &matchpb.Champion{}}, nil
	}
	pending := int64(0)
	if in.UserId > 0 && in.UserId == row.UserID {
		pending = row.PendingIncomeFen
	}
	return &matchpb.GetChampionResponse{Champion: &matchpb.Champion{
		Exists: true, UserId: row.UserID, TotalPairCount: row.TotalPairCount, PendingIncomeFen: pending,
	}}, nil
}

func (s *Server) ListPools(ctx context.Context, in *matchpb.ListPoolsRequest) (*matchpb.ListPoolsResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	limit := int(in.PageSize)
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset := parseOffset(in.PageToken)
	var rows []poolRow
	if err := s.db.WithContext(ctx).Raw(`SELECT id, name, status, price_fen, rounds_per_purchase, max_pair_count,
		config_json, version, published_at, created_at, updated_at FROM match_pools WHERE tenant_id=? AND status=?
		ORDER BY id DESC LIMIT ? OFFSET ?`, tenant, MatchPoolLive, limit, offset).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &matchpb.ListPoolsResponse{}
	for _, p := range rows {
		prizes, err := s.loadPrizes(ctx, tenant, p.ID)
		if err != nil {
			return nil, err
		}
		out.Pools = append(out.Pools, toPool(p, prizes))
	}
	if len(rows) == limit {
		out.NextPageToken = fmt.Sprintf("%d", offset+limit)
	}
	return out, nil
}

func (s *Server) ListAdminPools(ctx context.Context, in *matchpb.ListAdminPoolsRequest) (*matchpb.ListAdminPoolsResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	limit := int(in.PageSize)
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset := parseOffset(in.PageToken)
	q := `SELECT id, name, status, price_fen, rounds_per_purchase, max_pair_count,
		config_json, version, published_at, created_at, updated_at FROM match_pools WHERE tenant_id=?`
	args := []any{tenant}
	if in.Status != matchpb.PoolStatus_POOL_STATUS_UNSPECIFIED {
		q += " AND status=?"
		args = append(args, fromProtoPoolStatus(in.Status))
	}
	q += " ORDER BY id DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	var rows []poolRow
	if err := s.db.WithContext(ctx).Raw(q, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &matchpb.ListAdminPoolsResponse{}
	for _, p := range rows {
		prizes, err := s.loadPrizes(ctx, tenant, p.ID)
		if err != nil {
			return nil, err
		}
		out.Pools = append(out.Pools, toPool(p, prizes))
	}
	if len(rows) == limit {
		out.NextPageToken = fmt.Sprintf("%d", offset+limit)
	}
	return out, nil
}

// Helpers.

func (s *Server) loadSession(ctx context.Context, tx *gorm.DB, tenant, id int64) (*sessionRow, error) {
	var sess sessionRow
	res := tx.WithContext(ctx).Raw(`SELECT id, request_id, pool_id, pool_version, user_id, state,
		current_round_no, total_pair_count, destiny_pattern, second_destiny_pattern, buff_offered, buff_active, buff_choice, engine_seed,
		purchased_rounds, max_pair_count, price_fen, rules_json, appearance_json, payment_id, created_at, updated_at
		FROM match_sessions WHERE tenant_id=? AND id=?`, tenant, id).Scan(&sess)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, errNotFound
	}
	sess.Awards, _ = s.loadAwards(ctx, tenant, sess.RequestID, sess.UserID)
	return &sess, nil
}

func (s *Server) loadSessionForUpdate(ctx context.Context, tx *gorm.DB, tenant, id int64) (*sessionRow, error) {
	var sess sessionRow
	res := tx.WithContext(ctx).Raw(`SELECT id, request_id, pool_id, pool_version, user_id, state,
		current_round_no, total_pair_count, destiny_pattern, second_destiny_pattern, buff_offered, buff_active, buff_choice, engine_seed,
		purchased_rounds, max_pair_count, price_fen, rules_json, appearance_json, payment_id, created_at, updated_at
		FROM match_sessions WHERE tenant_id=? AND id=? FOR UPDATE`, tenant, id).Scan(&sess)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, errNotFound
	}
	return &sess, nil
}

func (s *Server) loadSessionByRequest(ctx context.Context, tx *gorm.DB, tenant int64, requestID string) (*sessionRow, error) {
	var sess sessionRow
	res := tx.WithContext(ctx).Raw(`SELECT id, request_id, pool_id, pool_version, user_id, state,
		current_round_no, total_pair_count, destiny_pattern, second_destiny_pattern, buff_offered, buff_active, buff_choice, engine_seed,
		purchased_rounds, max_pair_count, price_fen, rules_json, appearance_json, payment_id, created_at, updated_at
		FROM match_sessions WHERE tenant_id=? AND request_id=?`, tenant, requestID).Scan(&sess)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, errNotFound
	}
	sess.Awards, _ = s.loadAwards(ctx, tenant, sess.RequestID, sess.UserID)
	return &sess, nil
}

func (s *Server) loadRound(ctx context.Context, tx *gorm.DB, tenant, sessionID int64, roundNo int32) (*roundRow, error) {
	var r roundRow
	res := tx.WithContext(ctx).Raw(`SELECT id, session_id, round_no, state, state_json, pair_count, result_json, version
		FROM match_rounds WHERE tenant_id=? AND session_id=? AND round_no=?`, tenant, sessionID, roundNo).Scan(&r)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, errNotFound
	}
	return &r, nil
}

func (s *Server) loadRoundForUpdate(ctx context.Context, tx *gorm.DB, tenant, sessionID int64, roundNo int32) (*roundRow, error) {
	var r roundRow
	res := tx.WithContext(ctx).Raw(`SELECT id, session_id, round_no, state, state_json, pair_count, result_json, version
		FROM match_rounds WHERE tenant_id=? AND session_id=? AND round_no=? FOR UPDATE`, tenant, sessionID, roundNo).Scan(&r)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, errNotFound
	}
	return &r, nil
}

func (s *Server) loadAwards(ctx context.Context, tenant int64, requestID string, userID int64) ([]awardRow, error) {
	var rows []awardRow
	err := s.db.WithContext(ctx).Raw(`SELECT a.id, a.request_id, a.pool_id, a.user_id, a.prize_index, a.unit,
		p.name, p.grade, a.prize_kind, a.cash_fen, a.points_amount, a.coupon_template_no, a.sku_id,
		COALESCE(p.image_url, '') AS image_url
		FROM match_awards a
		LEFT JOIN match_prizes p ON p.tenant_id=a.tenant_id AND p.pool_id=a.pool_id AND p.prize_index=a.prize_index
		WHERE a.tenant_id=? AND a.request_id=? AND a.user_id=? ORDER BY a.unit`, tenant, requestID, userID).Scan(&rows).Error
	return rows, err
}

func (s *Server) loadPrizes(ctx context.Context, tenant, poolID int64) ([]prizeRow, error) {
	var rows []prizeRow
	err := s.db.WithContext(ctx).Raw(`SELECT id, pool_id, prize_index, total_pair_count, quantity, remaining, name, grade,
		prize_kind, cash_fen, points_amount, coupon_template_no, sku_id, image_url
		FROM match_prizes WHERE tenant_id=? AND pool_id=? ORDER BY total_pair_count`, tenant, poolID).Scan(&rows).Error
	return rows, err
}

func (s *Server) saveOutbox(ctx context.Context, tx *gorm.DB, tenant int64, key, aggregateID, eventType string, payload any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return tx.WithContext(ctx).Exec(`INSERT INTO match_outbox_events
		(tenant_id, event_key, aggregate_id, event_type, payload, status, attempts, next_at, last_error, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, 0, NOW(), '', NOW(), NOW())`,
		tenant, key, aggregateID, eventType, string(b), kafka.OutboxStatusPending).Error
}

func insertMatchPrizes(ctx context.Context, tx *gorm.DB, tenant, poolID int64, prizes []*matchpb.Prize) error {
	seenPair := make(map[int32]struct{})
	seenIndex := make(map[int32]struct{})
	for _, p := range prizes {
		if p.TotalPairCount < 0 || p.PrizeIndex <= 0 || p.Quantity <= 0 || p.Remaining < 0 || p.Remaining > p.Quantity {
			return errInvalid
		}
		if p.PrizeKind == matchpb.PrizeKind_PRIZE_KIND_NONE || strings.TrimSpace(p.Name) == "" {
			return errInvalid
		}
		if _, ok := seenPair[p.TotalPairCount]; ok {
			return errInvalid
		}
		if _, ok := seenIndex[p.PrizeIndex]; ok {
			return errInvalid
		}
		seenPair[p.TotalPairCount] = struct{}{}
		seenIndex[p.PrizeIndex] = struct{}{}
		if err := tx.Exec(`INSERT INTO match_prizes
			(tenant_id, pool_id, prize_index, total_pair_count, quantity, remaining, name, grade, prize_kind,
			 cash_fen, points_amount, coupon_template_no, sku_id, image_url, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())`,
			tenant, poolID, p.PrizeIndex, p.TotalPairCount, p.Quantity, p.Remaining, p.Name, p.Grade, int32(p.PrizeKind),
			p.CashFen, p.PointsAmount, p.CouponTemplateNo, p.SkuId, p.ImageUrl).Error; err != nil {
			return err
		}
	}
	if _, ok := seenPair[0]; !ok {
		return errInvalid
	}
	return nil
}

func patternOf(card int32) int32 {
	if card < 1 || card > 54 {
		return 0
	}
	return (card-1)/6 + 1
}

func indexOf(hand []int32, card int32) int {
	for i, c := range hand {
		if c == card {
			return i
		}
	}
	return -1
}

func hasPair(hand []int32) bool {
	counts := make(map[int32]int)
	for _, c := range hand {
		counts[patternOf(c)]++
		if counts[patternOf(c)] >= 2 {
			return true
		}
	}
	return false
}

func countDestinyInHand(hand []int32, destiny, _ int32) int {
	n := 0
	for _, c := range hand {
		if patternOf(c) == destiny {
			n++
		}
	}
	return n
}

// destinyPairBonus 返回本次配对吉祥图案应额外增加的吉祥数。
// 超吉BUFF激活，或第二命运与第一命运相同，二者满足其一即 +1（同一次配对不重复叠加）。
func destinyPairBonus(session *sessionRow, pattern int32) int {
	if session == nil || pattern != session.DestinyPattern {
		return 0
	}
	if session.BuffActive == 1 || session.SecondDestinyPattern == session.DestinyPattern {
		return 1
	}
	return 0
}

func drawOneCard(state *roundState, session *sessionRow) {
	if state.DrawPos >= len(state.Deck) {
		return
	}
	card := state.Deck[state.DrawPos]
	state.DrawPos++
	state.Hand = append(state.Hand, card)
	if patternOf(card) == session.DestinyPattern {
		state.AvailableDestiny++
	}
}

func terminal(session *sessionRow, state *roundState) bool {
	if int32(state.PairCount) >= session.MaxPairCount {
		return true
	}
	if !hasPair(state.Hand) {
		// 无牌可碰，且没有吉祥数或卡桌已满，无法继续补牌。
		if state.AvailableDestiny <= 0 || len(state.Hand) >= 9 {
			return true
		}
		if state.DrawPos >= len(state.Deck) {
			return true
		}
	}
	return false
}

func toSession(s *sessionRow, awards []awardRow) *matchpb.Session {
	out := &matchpb.Session{
		Id: s.ID, RequestId: s.RequestID, PoolId: s.PoolID, UserId: s.UserID,
		State: toProtoSessionState(s.State), PurchasedRounds: s.PurchasedRounds,
		TotalPairCount: s.TotalPairCount, CurrentRoundNo: s.CurrentRoundNo,
		BuffOffered: s.BuffOffered == 1, BuffActive: s.BuffActive == 1, BuffChoice: s.BuffChoice,
		CreatedAt: s.CreatedAt.Unix(), UpdatedAt: s.UpdatedAt.Unix(),
	}
	for _, a := range awards {
		out.Awards = append(out.Awards, &matchpb.Award{
			PrizeIndex: a.PrizeIndex, Unit: a.Unit, Name: a.Name, Grade: a.Grade,
			PrizeKind: matchpb.PrizeKind(a.PrizeKind), CashFen: a.CashFen,
			PointsAmount: a.PointsAmount, CouponTemplateNo: a.CouponTemplateNo, SkuId: a.SkuID,
			ImageUrl: a.ImageURL,
		})
	}
	return out
}

func toRound(session *sessionRow, r *roundRow) *matchpb.Round {
	var state roundState
	_ = json.Unmarshal([]byte(r.StateJSON), &state)
	resultHash := ""
	if r.ResultJSON != "" {
		sum := sha256.Sum256([]byte(r.ResultJSON))
		resultHash = hex.EncodeToString(sum[:])
	}
	out := &matchpb.Round{
		SessionId: r.SessionID, RoundNo: r.RoundNo, State: toProtoRoundState(r.State),
		PairCount: r.PairCount, MaxPairCount: session.MaxPairCount,
		DestinyPattern: session.DestinyPattern, SecondDestinyPattern: session.SecondDestinyPattern,
		AvailableDestiny: int32(state.AvailableDestiny), DeckRemaining: int32(len(state.Deck) - state.DrawPos),
		DestinyDraws: int32(state.DestinyDraws), SeedCommitment: state.SeedCommitment,
		DestinyPairBonusGains: int32(state.DestinyPairBonusGains),
		Actions:               state.Actions, ResultHash: resultHash,
		Completed: r.State == MatchRoundResolved || r.State == MatchRoundSkipped,
	}
	for _, c := range state.Hand {
		out.Hand = append(out.Hand, &matchpb.Card{CardId: c, PatternId: patternOf(c)})
	}
	return out
}

func toPool(p poolRow, prizes []prizeRow) *matchpb.Pool {
	out := &matchpb.Pool{
		Id: p.ID, Name: p.Name, Status: toProtoPoolStatus(p.Status),
		PriceFen: p.PriceFen, RoundsPerPurchase: p.RoundsPerPurchase,
		MaxPairCount: p.MaxPairCount, ConfigJson: p.ConfigJSON, Version: p.Version,
		PublishedAt: unixPtr(p.PublishedAt), CreatedAt: p.CreatedAt.Unix(), UpdatedAt: p.UpdatedAt.Unix(),
	}
	bindings, _, err := poolconfig.ParseEligibilityBindings(p.ConfigJSON)
	if err != nil {
		logx.Errorf("match pool %d eligibility bindings: %v", p.ID, err)
	} else {
		for _, binding := range bindings {
			out.EligibilityBindings = append(out.EligibilityBindings, &matchpb.EligibilityBinding{
				Scene: binding.Scene, PolicyId: binding.PolicyID, PolicyVersion: binding.PolicyVersion,
			})
		}
	}
	for _, prize := range prizes {
		out.Prizes = append(out.Prizes, &matchpb.Prize{
			PrizeIndex: prize.PrizeIndex, TotalPairCount: prize.TotalPairCount,
			Quantity: prize.Quantity, Remaining: prize.Remaining,
			Name: prize.Name, Grade: prize.Grade, PrizeKind: matchpb.PrizeKind(prize.PrizeKind),
			CashFen: prize.CashFen, PointsAmount: prize.PointsAmount,
			CouponTemplateNo: prize.CouponTemplateNo, SkuId: prize.SkuID, ImageUrl: prize.ImageURL,
		})
	}
	return out
}

func unixPtr(t *time.Time) int64 {
	if t == nil {
		return 0
	}
	return t.Unix()
}

func parseOffset(token string) int {
	var n int
	_, _ = fmt.Sscanf(token, "%d", &n)
	if n < 0 {
		return 0
	}
	return n
}

func defaultJSON(s string) string {
	if s == "" {
		return "{}"
	}
	return s
}

func nullString(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
