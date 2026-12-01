package match

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"lucky/apps/assets/assets"
	matchpb "lucky/apps/gacha/match"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/pkg/utils/tenantctx"
	"lucky/pkg/utils/userctx"
)

type MatchLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewMatchLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MatchLogic {
	return &MatchLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func matchUser(ctx context.Context) (int64, error) {
	userID, ok := userctx.FromContext(ctx)
	if !ok || userID <= 0 {
		return 0, status.Error(codes.Unauthenticated, "unauthorized")
	}
	if _, err := tenantctx.FromContext(ctx); err != nil {
		return 0, status.Error(codes.Unauthenticated, "tenant_id missing")
	}
	return userID, nil
}

func matchYuan(fen int64) string {
	return fmt.Sprintf("%.2f", float64(fen)/100)
}

func matchSessionState(state matchpb.SessionState) int32 {
	switch state {
	case matchpb.SessionState_SESSION_STATE_AWAITING_DESTINY:
		return 2
	case matchpb.SessionState_SESSION_STATE_AWAITING_SECOND_DESTINY:
		return 3
	case matchpb.SessionState_SESSION_STATE_PLAYING, matchpb.SessionState_SESSION_STATE_SETTLING:
		return 4
	case matchpb.SessionState_SESSION_STATE_COMPLETED:
		return 6
	case matchpb.SessionState_SESSION_STATE_EXPIRED:
		return 7
	default:
		return 1
	}
}

func matchPrize(kind int32, cashFen, points int64, couponTemplateNo, name string, skuID int64) types.MatchPrize {
	mappedKind := kind
	if kind == int32(matchpb.PrizeKind_PRIZE_KIND_GOODS) {
		mappedKind = 5
	}
	return types.MatchPrize{
		Kind:             mappedKind,
		Amount:           matchYuan(cashFen),
		Points:           points,
		CouponTemplateNo: couponTemplateNo,
		CouponName:       "",
		SkuId:            skuID,
		ItemName:         name,
	}
}

func matchPrizeFromProto(p *matchpb.Prize) types.MatchPrize {
	if p == nil {
		return types.MatchPrize{Amount: "0.00"}
	}
	return matchPrize(int32(p.PrizeKind), p.CashFen, p.PointsAmount, p.CouponTemplateNo, p.Name, p.SkuId)
}

func matchPrizeFromAward(a *matchpb.Award) types.MatchPrize {
	if a == nil {
		return types.MatchPrize{Amount: "0.00"}
	}
	return matchPrize(int32(a.PrizeKind), a.CashFen, a.PointsAmount, a.CouponTemplateNo, a.Name, a.SkuId)
}

type matchRules struct {
	SecondDestinyEnabled bool  `json:"secondDestinyEnabled"`
	DeckStrategy         int32 `json:"deckStrategy"`
}

func buildMatchConfig(pool *matchpb.Pool) types.MatchConfig {
	config := types.MatchConfig{
		ConfigId:              pool.Id,
		Name:                  pool.Name,
		RoundsPerPurchase:     pool.RoundsPerPurchase,
		MaxPairCount:          pool.MaxPairCount,
		PurchasePrice:         matchYuan(pool.PriceFen),
		WalletKind:            1,
		PatternWeights:        []int32{1, 1, 1, 1, 1, 1, 1, 1, 1},
		FacePresets:           []types.MatchFacePreset{},
		BackPresets:           []types.MatchBackPreset{},
		Status:                int32(pool.Status),
		Entries:               []types.MatchEntry{},
		InitialHandSize:       9,
		PairSize:              2,
		ReplenishCount:        0,
		ResumeEnabled:         true,
		ChampionMinTotalPairs: 0,
		ChampionShareBps:      0,
	}
	var rules matchRules
	if err := json.Unmarshal([]byte(pool.ConfigJson), &rules); err == nil {
		config.SecondDestinyEnabled = rules.SecondDestinyEnabled
		config.DeckStrategy = rules.DeckStrategy
	}
	for _, prize := range pool.Prizes {
		config.Entries = append(config.Entries, types.MatchEntry{
			EntryId:        int64(prize.PrizeIndex),
			Name:           prize.Name,
			TotalPairCount: prize.TotalPairCount,
			Prize:          matchPrizeFromProto(prize),
			Remaining:      -1,
			ImageUrl:       "",
			Weight:         1,
		})
	}
	return config
}

func (l *MatchLogic) configForPool(poolID int64) (*matchpb.Pool, types.MatchConfig, error) {
	poolResp, err := l.svcCtx.MatchRpc.GetPool(l.ctx, &matchpb.GetPoolRequest{PoolId: poolID})
	if err != nil {
		return nil, types.MatchConfig{}, err
	}
	if poolResp.GetPool() == nil {
		return nil, types.MatchConfig{}, status.Error(codes.NotFound, "pool not found")
	}
	return poolResp.Pool, buildMatchConfig(poolResp.Pool), nil
}

func (l *MatchLogic) appearance(userID, poolID int64) types.MatchAppearance {
	resp, err := l.svcCtx.MatchRpc.GetAppearance(l.ctx, &matchpb.GetAppearanceRequest{UserId: userID, PoolId: poolID})
	if err != nil || resp.GetAppearance() == nil {
		return types.MatchAppearance{OwnedFacePresetIds: []int64{}}
	}
	return types.MatchAppearance{
		FacePresetId:       resp.Appearance.FacePresetId,
		BackPresetId:       resp.Appearance.BackPresetId,
		OwnedFacePresetIds: []int64{},
	}
}

func (l *MatchLogic) sessionResponse(session *matchpb.Session) types.MatchSessionResp {
	resp := types.MatchSessionResp{
		SessionId:              session.Id,
		ConfigId:               session.PoolId,
		State:                  matchSessionState(session.State),
		PurchasedRounds:        session.PurchasedRounds,
		CurrentRound:           session.CurrentRoundNo,
		Rounds:                 []types.MatchRoundBrief{},
		SecondDestinyPatternId: 0,
	}
	if session.CurrentRoundNo > 0 {
		resp.CompletedRounds = session.CurrentRoundNo - 1
	}
	if session.State == matchpb.SessionState_SESSION_STATE_COMPLETED && resp.CompletedRounds < session.PurchasedRounds {
		resp.CompletedRounds = session.PurchasedRounds
	}
	if _, config, err := l.configForPool(session.PoolId); err == nil {
		resp.SecondDestinyEnabled = config.SecondDestinyEnabled
	}
	if userID, err := matchUser(l.ctx); err == nil {
		appearance := l.appearance(userID, session.PoolId)
		resp.FacePresetId = appearance.FacePresetId
		resp.BackPresetId = appearance.BackPresetId
	}
	if resp.State == 6 {
		settlement := &types.MatchSettlement{
			TotalPairCount: session.TotalPairCount,
			FinalHash:      "",
			Prize:          types.MatchPrize{Amount: "0.00"},
			Status:         1,
		}
		if len(session.Awards) > 0 {
			settlement.Prize = matchPrizeFromAward(session.Awards[0])
		}
		resp.Settlement = settlement
	}
	return resp
}

func matchRoundResponse(round *matchpb.Round, pairSize int32) types.MatchRoundResp {
	if pairSize < 2 {
		pairSize = 2
	}
	resp := types.MatchRoundResp{
		RoundNo:                round.RoundNo,
		State:                  int32(round.State),
		HandCardIds:            make([]int32, 0, len(round.Hand)),
		DrawPosition:           round.DeckRemaining,
		PairCount:              round.PairCount,
		MaxPairCount:           round.MaxPairCount,
		AvailableDestiny:       round.AvailableDestiny,
		DestinyDraws:           0,
		SeedCommitment:         "",
		Actions:                []string{},
		Terminal:               round.Completed,
		ResultHash:             "",
		DestinyPatternId:       round.DestinyPattern,
		SecondDestinyPatternId: round.SecondDestinyPattern,
		PairSize:               pairSize,
	}
	for _, card := range round.Hand {
		resp.HandCardIds = append(resp.HandCardIds, card.CardId)
	}
	return resp
}

func (l *MatchLogic) ListConfigs() (*types.MatchConfigListResp, error) {
	resp, err := l.svcCtx.MatchRpc.ListPools(l.ctx, &matchpb.ListPoolsRequest{PageSize: 100})
	if err != nil {
		return nil, err
	}
	out := &types.MatchConfigListResp{Configs: []types.MatchConfigSummary{}}
	for _, pool := range resp.Pools {
		out.Configs = append(out.Configs, types.MatchConfigSummary{
			ConfigId:          pool.Id,
			Name:              pool.Name,
			PurchasePrice:     matchYuan(pool.PriceFen),
			RoundsPerPurchase: pool.RoundsPerPurchase,
			MaxPairCount:      pool.MaxPairCount,
			Status:            int32(pool.Status),
			CoverImage:        "",
		})
	}
	return out, nil
}

func (l *MatchLogic) GetConfig(poolID int64) (*types.MatchConfigResp, error) {
	_, config, err := l.configForPool(poolID)
	if err != nil {
		return nil, err
	}
	appearance := types.MatchAppearance{OwnedFacePresetIds: []int64{}}
	if userID, err := matchUser(l.ctx); err == nil {
		appearance = l.appearance(userID, poolID)
	}
	return &types.MatchConfigResp{
		Config:     config,
		Champion:   types.MatchChampion{PendingIncome: "0.00"},
		Appearance: appearance,
	}, nil
}

func (l *MatchLogic) Purchase(req *types.MatchPurchaseReq) (*types.MatchPurchaseResp, error) {
	userID, err := matchUser(l.ctx)
	if err != nil {
		return nil, err
	}
	method := strings.ToUpper(strings.TrimSpace(req.PaymentMethod))
	if method == "" {
		method = "WALLET"
	}
	if method != "WALLET" {
		return nil, status.Error(codes.Unimplemented, "only wallet payment is supported")
	}
	pool, _, err := l.configForPool(req.ConfigId)
	if err != nil {
		return nil, err
	}
	if pool.Status != matchpb.PoolStatus_POOL_STATUS_LIVE {
		return nil, status.Error(codes.FailedPrecondition, "pool is not live")
	}
	requestID := strings.TrimSpace(req.RequestId)
	if requestID == "" {
		requestID = uuid.NewString()
	}
	if _, err := l.svcCtx.AssetsRpc.Hold(l.ctx, &assets.HoldRequest{
		RequestId:  requestID,
		UserId:     userID,
		WalletKind: assets.WalletKind_WALLET_KIND_CASH,
		AmountFen:  pool.PriceFen,
		BizType:    "match",
		BizId:      strconv.FormatInt(pool.Id, 10),
	}); err != nil {
		return nil, err
	}
	sessionResp, err := l.svcCtx.MatchRpc.StartSession(l.ctx, &matchpb.StartSessionRequest{
		RequestId:    requestID,
		UserId:       userID,
		PoolId:       pool.Id,
		PaymentId:    requestID,
		FacePresetId: req.FacePresetId,
		BackPresetId: req.BackPresetId,
	})
	if err != nil {
		_, _ = l.svcCtx.AssetsRpc.ReleaseHold(l.ctx, &assets.ReleaseHoldRequest{RequestId: requestID, Reason: "match start failed"})
		return nil, err
	}
	if _, err := l.svcCtx.AssetsRpc.CaptureHold(l.ctx, &assets.CaptureHoldRequest{RequestId: requestID}); err != nil {
		return nil, err
	}
	session := sessionResp.Session
	return &types.MatchPurchaseResp{
		SessionId:       session.Id,
		PurchasedRounds: session.PurchasedRounds,
		PaidMinor:       pool.PriceFen,
		State:           matchSessionState(session.State),
		FacePresetId:    req.FacePresetId,
		BackPresetId:    req.BackPresetId,
	}, nil
}

func (l *MatchLogic) GetSession(sessionID int64) (*types.MatchSessionResp, error) {
	userID, err := matchUser(l.ctx)
	if err != nil {
		return nil, err
	}
	resp, err := l.svcCtx.MatchRpc.GetSession(l.ctx, &matchpb.GetSessionRequest{SessionId: sessionID, UserId: userID})
	if err != nil {
		return nil, err
	}
	session := l.sessionResponse(resp.Session)
	return &session, nil
}

func (l *MatchLogic) SelectDestiny(sessionID int64, patternID int32, second bool) (*types.MatchActionResp, error) {
	userID, err := matchUser(l.ctx)
	if err != nil {
		return nil, err
	}
	if _, err := l.svcCtx.MatchRpc.GetSession(l.ctx, &matchpb.GetSessionRequest{SessionId: sessionID, UserId: userID}); err != nil {
		return nil, err
	}
	req := &matchpb.SelectDestinyRequest{SessionId: sessionID, RoundNo: 1, PatternId: patternID}
	if second {
		_, err = l.svcCtx.MatchRpc.SelectSecondDestiny(l.ctx, req)
	} else {
		_, err = l.svcCtx.MatchRpc.SelectDestiny(l.ctx, req)
	}
	if err != nil {
		return nil, err
	}
	return &types.MatchActionResp{PatternId: patternID, Status: "ok"}, nil
}

func (l *MatchLogic) GetRound(sessionID int64, roundNo int32) (*types.MatchRoundResp, error) {
	userID, err := matchUser(l.ctx)
	if err != nil {
		return nil, err
	}
	if _, err := l.svcCtx.MatchRpc.GetSession(l.ctx, &matchpb.GetSessionRequest{SessionId: sessionID, UserId: userID}); err != nil {
		return nil, err
	}
	resp, err := l.svcCtx.MatchRpc.GetRound(l.ctx, &matchpb.GetRoundRequest{SessionId: sessionID, RoundNo: roundNo})
	if err != nil {
		return nil, err
	}
	out := matchRoundResponse(resp.Round, 2)
	return &out, nil
}

func (l *MatchLogic) ApplyPair(sessionID int64, roundNo int32, req *types.MatchPairReq) (*types.MatchRoundActionResp, error) {
	userID, err := matchUser(l.ctx)
	if err != nil {
		return nil, err
	}
	if _, err := l.svcCtx.MatchRpc.GetSession(l.ctx, &matchpb.GetSessionRequest{SessionId: sessionID, UserId: userID}); err != nil {
		return nil, err
	}
	cardA, cardB := req.FirstCard, req.SecondCard
	if len(req.Cards) >= 2 {
		cardA, cardB = req.Cards[0], req.Cards[1]
	}
	resp, err := l.svcCtx.MatchRpc.ApplyPair(l.ctx, &matchpb.ApplyPairRequest{
		SessionId: sessionID,
		RoundNo:   roundNo,
		CardA:     cardA,
		CardB:     cardB,
	})
	if err != nil {
		return nil, err
	}
	out := matchRoundResponse(resp.Round, 2)
	return &types.MatchRoundActionResp{Round: out}, nil
}

func (l *MatchLogic) ApplyDestinyDraw(sessionID int64, roundNo int32) (*types.MatchRoundActionResp, error) {
	userID, err := matchUser(l.ctx)
	if err != nil {
		return nil, err
	}
	if _, err := l.svcCtx.MatchRpc.GetSession(l.ctx, &matchpb.GetSessionRequest{SessionId: sessionID, UserId: userID}); err != nil {
		return nil, err
	}
	resp, err := l.svcCtx.MatchRpc.ApplyDestinyDraw(l.ctx, &matchpb.ApplyDestinyDrawRequest{SessionId: sessionID, RoundNo: roundNo})
	if err != nil {
		return nil, err
	}
	out := matchRoundResponse(resp.Round, 2)
	return &types.MatchRoundActionResp{Round: out}, nil
}

func (l *MatchLogic) CompleteRound(sessionID int64, roundNo int32) (*types.MatchCompleteResp, error) {
	userID, err := matchUser(l.ctx)
	if err != nil {
		return nil, err
	}
	if _, err := l.svcCtx.MatchRpc.GetSession(l.ctx, &matchpb.GetSessionRequest{SessionId: sessionID, UserId: userID}); err != nil {
		return nil, err
	}
	sessionResp, err := l.svcCtx.MatchRpc.CompleteRound(l.ctx, &matchpb.CompleteRoundRequest{SessionId: sessionID, RoundNo: roundNo})
	if err != nil {
		return nil, err
	}
	session := sessionResp.Session
	roundResp, err := l.svcCtx.MatchRpc.GetRound(l.ctx, &matchpb.GetRoundRequest{SessionId: sessionID, RoundNo: roundNo})
	if err != nil {
		return nil, err
	}
	mappedSession := l.sessionResponse(session)
	return &types.MatchCompleteResp{
		Round:        matchRoundResponse(roundResp.Round, 2),
		SessionState: mappedSession.State,
		Settlement:   mappedSession.Settlement,
	}, nil
}

func (l *MatchLogic) Skip(sessionID int64) (*types.MatchSkipResp, error) {
	userID, err := matchUser(l.ctx)
	if err != nil {
		return nil, err
	}
	resp, err := l.svcCtx.MatchRpc.SkipMatch(l.ctx, &matchpb.SkipMatchRequest{SessionId: sessionID, UserId: userID})
	if err != nil {
		return nil, err
	}
	mapped := l.sessionResponse(resp.Session)
	return &types.MatchSkipResp{
		SessionId:    sessionID,
		SessionState: mapped.State,
		Settlement:   mapped.Settlement,
	}, nil
}

func (l *MatchLogic) ListRecords(req *types.MatchRecordListReq) (*types.MatchRecordListResp, error) {
	userID, err := matchUser(l.ctx)
	if err != nil {
		return nil, err
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageToken := ""
	if page > 1 {
		pageToken = fmt.Sprintf("%d", int(page-1)*int(pageSize))
	}
	resp, err := l.svcCtx.MatchRpc.ListRecords(l.ctx, &matchpb.ListRecordsRequest{
		UserId:    userID,
		PageSize:  pageSize,
		PageToken: pageToken,
	})
	if err != nil {
		return nil, err
	}
	out := &types.MatchRecordListResp{List: make([]types.MatchRecordItem, 0, len(resp.Records)), Total: resp.Total}
	for _, record := range resp.Records {
		statusText := "pending"
		switch record.Status {
		case 1:
			statusText = "success"
		case 2:
			statusText = "failed"
		}
		item := types.MatchRecordItem{
			RecordId:       record.Id,
			RequestId:      record.RequestId,
			PoolId:         record.PoolId,
			PoolName:       record.PoolName,
			Count:          record.PurchasedRounds,
			TotalPairCount: record.TotalPairCount,
			Status:         statusText,
			AmountFen:      record.PriceFen,
			CreatedAt:      record.CreatedAt,
			Awards:         make([]types.MatchAwardItem, 0, len(record.Awards)),
		}
		for _, award := range record.Awards {
			item.Awards = append(item.Awards, types.MatchAwardItem{
				PrizeIndex:       award.PrizeIndex,
				Unit:             award.Unit,
				Name:             award.Name,
				Grade:            award.Grade,
				PrizeKind:        int32(award.PrizeKind),
				CashFen:          award.CashFen,
				PointsAmount:     award.PointsAmount,
				CouponTemplateNo: award.CouponTemplateNo,
				SkuId:            award.SkuId,
			})
		}
		out.List = append(out.List, item)
	}
	return out, nil
}

func (l *MatchLogic) GetAppearance(poolID int64) (*types.MatchAppearance, error) {
	userID, err := matchUser(l.ctx)
	if err != nil {
		return nil, err
	}
	out := l.appearance(userID, poolID)
	return &out, nil
}

func (l *MatchLogic) SetAppearance(req *types.MatchSetAppearanceReq) (*types.MatchAppearance, error) {
	userID, err := matchUser(l.ctx)
	if err != nil {
		return nil, err
	}
	resp, err := l.svcCtx.MatchRpc.SetAppearance(l.ctx, &matchpb.SetAppearanceRequest{
		UserId:       userID,
		PoolId:       req.ConfigId,
		FacePresetId: req.FacePresetId,
		BackPresetId: req.BackPresetId,
	})
	if err != nil {
		return nil, err
	}
	out := types.MatchAppearance{
		FacePresetId:       req.FacePresetId,
		BackPresetId:       req.BackPresetId,
		OwnedFacePresetIds: []int64{},
	}
	if resp.GetAppearance() != nil {
		out.FacePresetId = resp.Appearance.FacePresetId
		out.BackPresetId = resp.Appearance.BackPresetId
	}
	return &out, nil
}
