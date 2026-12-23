package match

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"lucky/apps/assets/assets"
	matchpb "lucky/apps/gacha/match"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/apps/identity/identity"
	"lucky/apps/marketing/marketing"
	"lucky/pkg/utils/pagination"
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
		return matchUIStateAwaitingDestiny
	case matchpb.SessionState_SESSION_STATE_AWAITING_SECOND_DESTINY:
		return matchUIStateAwaitingSecondDestiny
	case matchpb.SessionState_SESSION_STATE_PLAYING, matchpb.SessionState_SESSION_STATE_SETTLING:
		return matchUIStatePlaying
	case matchpb.SessionState_SESSION_STATE_COMPLETED:
		return matchUIStateCompleted
	case matchpb.SessionState_SESSION_STATE_EXPIRED:
		return matchUIStateExpired
	default:
		return matchUIStateDefault
	}
}

func matchPrize(kind int32, cashFen, points int64, couponTemplateNo, name string, skuID int64, imageURL string) types.MatchPrize {
	mappedKind := kind
	if kind == int32(matchpb.PrizeKind_PRIZE_KIND_GOODS) {
		mappedKind = matchPrizeKindGoodsUI
	}
	return types.MatchPrize{
		Kind:             mappedKind,
		Amount:           matchYuan(cashFen),
		Points:           points,
		CouponTemplateNo: couponTemplateNo,
		CouponName:       "",
		SkuId:            skuID,
		ItemName:         name,
		ImageUrl:         imageURL,
	}
}

func matchPrizeFromProto(p *matchpb.Prize) types.MatchPrize {
	if p == nil {
		return types.MatchPrize{Amount: "0.00"}
	}
	return matchPrize(int32(p.PrizeKind), p.CashFen, p.PointsAmount, p.CouponTemplateNo, p.Name, p.SkuId, p.ImageUrl)
}

func matchPrizeFromAward(a *matchpb.Award) types.MatchPrize {
	if a == nil {
		return types.MatchPrize{Amount: "0.00"}
	}
	return matchPrize(int32(a.PrizeKind), a.CashFen, a.PointsAmount, a.CouponTemplateNo, a.Name, a.SkuId, "")
}

type matchRules struct {
	FollowGlobal            *bool   `json:"followGlobal"`
	SecondDestinyEnabled    *bool   `json:"secondDestinyEnabled"`
	DeckStrategy            *int32  `json:"deckStrategy"`
	PatternWeights          []int32 `json:"patternWeights"`
	InitialHandSize         *int32  `json:"initialHandSize"`
	PairSize                *int32  `json:"pairSize"`
	ReplenishCount          *int32  `json:"replenishCount"`
	DestinyDoubleEnabled    *bool   `json:"destinyDoubleEnabled"`
	DestinyIncome           *int64  `json:"destinyIncome"`
	DoubleDestinyBuff       *int32  `json:"doubleDestinyBuff"`
	DestinyReplenishCost    *int32  `json:"destinyReplenishCost"`
	ResumeEnabled           *bool   `json:"resumeEnabled"`
	HostModeEnabled         *bool   `json:"hostModeEnabled"`
	KingPrizeTotalPairCount *int32  `json:"kingPrizeTotalPairCount"`
	KingRewardCentiPoints   *int64  `json:"kingRewardCentiPoints"`
}

func defaultMatchConfig(pool *matchpb.Pool) types.MatchConfig {
	return types.MatchConfig{
		ConfigId:                pool.Id,
		Name:                    pool.Name,
		RoundsPerPurchase:       pool.RoundsPerPurchase,
		MaxPairCount:            pool.MaxPairCount,
		PurchasePrice:           matchYuan(pool.PriceFen),
		WalletKind:              1,
		PatternWeights:          []int32{1, 1, 1, 1, 1, 1, 1, 1, 1},
		FacePresets:             []types.MatchFacePreset{},
		BackPresets:             []types.MatchBackPreset{},
		Status:                  int32(pool.Status),
		Entries:                 []types.MatchEntry{},
		InitialHandSize:         9,
		PairSize:                2,
		ReplenishCount:          0,
		ResumeEnabled:           true,
		KingRewardPoints:        "1.39",
		KingPrizeTotalPairCount: 0,
	}
}

func (l *MatchLogic) buildMatchConfig(pool *matchpb.Pool) types.MatchConfig {
	config := defaultMatchConfig(pool)
	var rules matchRules
	_ = json.Unmarshal([]byte(pool.ConfigJson), &rules)
	if rules.FollowGlobal == nil || *rules.FollowGlobal {
		if global, err := l.svcCtx.MatchRpc.GetMemoryMatchGlobalRules(l.ctx, &matchpb.GetMemoryMatchGlobalRulesRequest{}); err == nil && global.GetRules() != nil {
			r := global.Rules
			config.SecondDestinyEnabled = r.SecondDestinyEnabled != 0
			config.InitialHandSize = int32(r.InitialHandCount)
			config.PairSize = int32(r.PairSize)
			config.ReplenishCount = int32(r.ReplenishCount)
			config.DestinyDoubleEnabled = r.DestinyDoubleEnabled != 0
			config.DestinyIncome = r.DestinyIncome
			config.DoubleDestinyBuff = int32(r.DoubleDestinyBuff)
			config.DestinyReplenishCost = int32(r.DestinyReplenishCost)
			config.ResumeEnabled = r.ResumeEnabled != 0
			config.HostModeEnabled = r.HostModeEnabled != 0
		}
	}
	if rules.SecondDestinyEnabled != nil {
		config.SecondDestinyEnabled = *rules.SecondDestinyEnabled
	}
	if rules.DeckStrategy != nil {
		config.DeckStrategy = *rules.DeckStrategy
	}
	if len(rules.PatternWeights) > 0 {
		config.PatternWeights = rules.PatternWeights
	}
	if rules.InitialHandSize != nil {
		config.InitialHandSize = *rules.InitialHandSize
	}
	if rules.PairSize != nil {
		config.PairSize = *rules.PairSize
	}
	if rules.ReplenishCount != nil {
		config.ReplenishCount = *rules.ReplenishCount
	}
	if rules.DestinyDoubleEnabled != nil {
		config.DestinyDoubleEnabled = *rules.DestinyDoubleEnabled
	}
	if rules.DestinyIncome != nil {
		config.DestinyIncome = *rules.DestinyIncome
	}
	if rules.DoubleDestinyBuff != nil {
		config.DoubleDestinyBuff = *rules.DoubleDestinyBuff
	}
	if rules.DestinyReplenishCost != nil {
		config.DestinyReplenishCost = *rules.DestinyReplenishCost
	}
	if rules.ResumeEnabled != nil {
		config.ResumeEnabled = *rules.ResumeEnabled
	}
	if rules.HostModeEnabled != nil {
		config.HostModeEnabled = *rules.HostModeEnabled
	}
	if rules.KingPrizeTotalPairCount != nil {
		config.KingPrizeTotalPairCount = *rules.KingPrizeTotalPairCount
	}
	if rules.KingRewardCentiPoints != nil && *rules.KingRewardCentiPoints > 0 {
		config.KingRewardPoints = formatCentiPoints(*rules.KingRewardCentiPoints)
	}

	// 外观池：取 9 张启用的卡面组成默认卡面预设，第一张启用的卡背组成默认卡背预设。
	if faces, err := l.svcCtx.MatchRpc.ListMemoryMatchAppearances(l.ctx, &matchpb.ListMemoryMatchAppearancesRequest{
		Type: matchAppearanceFace, Status: matchAppearanceEnabled, Page: 1, PageSize: 200,
	}); err == nil && len(faces.GetItems()) > 0 {
		preset := types.MatchFacePreset{PresetId: 1, Name: "默认", Faces: []types.MatchFace{}}
		for _, item := range faces.GetItems() {
			if item.Free != 1 {
				continue
			}
			if len(preset.Faces) >= 9 {
				break
			}
			preset.Faces = append(preset.Faces, types.MatchFace{
				PatternId: int32(len(preset.Faces) + 1), Name: item.Name, ImageUrl: item.ImageUrl,
			})
		}
		config.FacePresets = []types.MatchFacePreset{preset}
		config.DefaultFacePresetId = 1
	}
	if backs, err := l.svcCtx.MatchRpc.ListMemoryMatchAppearances(l.ctx, &matchpb.ListMemoryMatchAppearancesRequest{
		Type: matchAppearanceBack, Status: matchAppearanceEnabled, Page: 1, PageSize: 20,
	}); err == nil && len(backs.GetItems()) > 0 {
		for _, item := range backs.GetItems() {
			config.BackPresets = append(config.BackPresets, types.MatchBackPreset{
				PresetId: item.Id, Name: item.Name,
				BackImageUrl: item.ImageUrl, FaceBackgroundImageUrl: item.BackImageUrl,
			})
		}
		config.DefaultBackPresetId = config.BackPresets[0].PresetId
	}
	if userID, ok := userctx.FromContext(l.ctx); ok && userID > 0 {
		if groups, err := l.svcCtx.MatchRpc.ListMemoryMatchFaceGroups(l.ctx, &matchpb.ListMemoryMatchFaceGroupsRequest{
			UserId: userID,
		}); err == nil {
			for _, group := range groups.GetItems() {
				if group == nil || group.IsSystem || group.Id == 0 {
					continue
				}
				preset := types.MatchFacePreset{
					PresetId: group.Id, Name: group.Name,
					Faces: make([]types.MatchFace, 0, len(group.Faces)),
				}
				for _, face := range group.Faces {
					if face == nil {
						continue
					}
					preset.Faces = append(preset.Faces, types.MatchFace{
						PatternId: face.PatternId, Name: face.Name, ImageUrl: face.ImageUrl,
					})
				}
				if len(preset.Faces) > 0 {
					config.FacePresets = append(config.FacePresets, preset)
				}
			}
		}
	}

	for _, prize := range pool.Prizes {
		config.Entries = append(config.Entries, types.MatchEntry{
			EntryId:        int64(prize.PrizeIndex),
			Name:           prize.Name,
			TotalPairCount: prize.TotalPairCount,
			Prize:          matchPrizeFromProto(prize),
			Remaining:      int64(prize.Remaining),
			ImageUrl:       prize.ImageUrl,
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
	return poolResp.Pool, l.buildMatchConfig(poolResp.Pool), nil
}

func (l *MatchLogic) appearance(userID, poolID int64) types.MatchAppearance {
	out := types.MatchAppearance{FacePresetId: 1, OwnedFacePresetIds: []int64{}}
	if resp, err := l.svcCtx.MatchRpc.GetAppearance(l.ctx, &matchpb.GetAppearanceRequest{UserId: userID, PoolId: poolID}); err == nil &&
		resp.GetAppearance() != nil {
		out.FacePresetId = resp.Appearance.FacePresetId
		out.BackPresetId = resp.Appearance.BackPresetId
	}
	if out.FacePresetId <= 0 {
		out.FacePresetId = 1
	}
	if out.BackPresetId <= 0 {
		if backs, err := l.svcCtx.MatchRpc.ListMemoryMatchBackPresets(l.ctx, &matchpb.ListMemoryMatchBackPresetsRequest{UserId: userID}); err == nil {
			for _, item := range backs.GetItems() {
				if item != nil && item.Id > 0 && (item.IsInuse || item.IsDefault) {
					out.BackPresetId = item.Id
					break
				}
			}
		}
	}
	if groups, err := l.svcCtx.MatchRpc.ListMemoryMatchFaceGroups(l.ctx, &matchpb.ListMemoryMatchFaceGroupsRequest{UserId: userID}); err == nil {
		for _, group := range groups.GetItems() {
			if group != nil && !group.IsSystem && group.Id > 0 {
				out.OwnedFacePresetIds = append(out.OwnedFacePresetIds, group.Id)
			}
		}
	}
	return out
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
		BuffOffered:            session.BuffOffered,
		BuffActive:             session.BuffActive,
		BuffChoice:             session.BuffChoice,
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
	if resp.State == matchUIStateCompleted {
		settlement := &types.MatchSettlement{
			TotalPairCount: session.TotalPairCount,
			FinalHash:      "",
			Prize:          types.MatchPrize{Amount: "0.00"},
			Status:         matchSettlementGranted,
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
		DestinyDraws:           round.DestinyDraws,
		DestinyPairBonusGains:  round.DestinyPairBonusGains,
		SeedCommitment:         round.SeedCommitment,
		Actions:                round.Actions,
		Terminal:               round.Completed,
		ResultHash:             round.ResultHash,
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
	userID, _ := userctx.FromContext(l.ctx)
	out := &types.MatchConfigListResp{Configs: []types.MatchConfigSummary{}}
	for _, pool := range resp.Pools {
		allowed, err := evaluateMatchBindings(l.ctx, l.svcCtx, userID, pool.Id, "DISCOVER", matchEligibilityChecks(pool.EligibilityBindings), nil)
		if err != nil {
			return nil, err
		}
		if !allowed {
			continue
		}
		var summary struct {
			CoverImage string `json:"coverImage"`
		}
		_ = json.Unmarshal([]byte(pool.ConfigJson), &summary)
		out.Configs = append(out.Configs, types.MatchConfigSummary{
			ConfigId:          pool.Id,
			Name:              pool.Name,
			PurchasePrice:     matchYuan(pool.PriceFen),
			RoundsPerPurchase: pool.RoundsPerPurchase,
			MaxPairCount:      pool.MaxPairCount,
			Status:            int32(pool.Status),
			CoverImage:        summary.CoverImage,
		})
	}
	return out, nil
}

func formatCentiPoints(value int64) string {
	if value < 0 {
		value = 0
	}
	return fmt.Sprintf("%d.%02d", value/100, value%100)
}

func maskMatchNickname(name string) string {
	name = strings.TrimSpace(name)
	runes := []rune(name)
	if len(runes) == 0 {
		return "匿名用户"
	}
	if len(runes) == 1 {
		return string(runes[0]) + "***"
	}
	return string(runes[0]) + "***" + string(runes[len(runes)-1])
}

func (l *MatchLogic) kingProfile(userID int64) (string, string) {
	if userID <= 0 {
		return "", ""
	}
	resp, err := l.svcCtx.IdentityRpc.GetProfile(l.ctx, &identity.GetProfileReq{UserId: userID})
	if err != nil || resp == nil {
		return "", ""
	}
	return maskMatchNickname(resp.Nickname), resp.AvatarUrl
}

func (l *MatchLogic) fillKingStatus(king *types.MatchKingStatus) {
	if king == nil || !king.Exists {
		return
	}
	king.UserNickname, king.AvatarUrl = l.kingProfile(king.UserId)
}

func (l *MatchLogic) GetConfig(poolID int64) (*types.MatchConfigResp, error) {
	pool, config, err := l.configForPool(poolID)
	if err != nil {
		return nil, err
	}
	viewerID, _ := userctx.FromContext(l.ctx)
	allowed, err := evaluateMatchBindings(l.ctx, l.svcCtx, viewerID, pool.Id, "VIEW", matchEligibilityChecks(pool.EligibilityBindings), nil)
	if err != nil {
		return nil, err
	}
	if !allowed {
		if viewerID <= 0 {
			return nil, status.Error(codes.Unauthenticated, "user session required")
		}
		return nil, status.Error(codes.NotFound, "pool not found")
	}
	appearance := types.MatchAppearance{OwnedFacePresetIds: []int64{}}
	king := types.MatchKingStatus{PendingReward: "0.00", RewardPerDraw: config.KingRewardPoints}
	if userID, err := matchUser(l.ctx); err == nil {
		appearance = l.appearance(userID, poolID)
	}
	if reply, e := l.svcCtx.MatchRpc.GetKing(l.ctx, &matchpb.GetKingRequest{PoolId: pool.Id}); e == nil && reply != nil {
		king = types.MatchKingStatus{
			Exists:        reply.Exists,
			UserId:        reply.UserId,
			StartDraw:     reply.StartDraw,
			TotalDraws:    reply.TotalDraws,
			DrawCount:     reply.PendingDrawCount,
			PendingReward: formatCentiPoints(reply.PendingRewardCentiPoints),
			RewardPerDraw: formatCentiPoints(reply.RewardCentiPointsPerDraw),
			StartedAt:     reply.StartedAt,
		}
		l.fillKingStatus(&king)
	}
	return &types.MatchConfigResp{
		Config:     config,
		King:       king,
		Appearance: appearance,
	}, nil
}

func (l *MatchLogic) KingHistory(configID int64, page, pageSize int32) (*types.MatchKingHistoryResp, error) {
	pageNo, size := pagination.NormalizeInt(int(page), int(pageSize), 20)
	pageToken := ""
	if pageNo > 1 {
		pageToken = fmt.Sprintf("%d", (pageNo-1)*size)
	}
	reply, err := l.svcCtx.MatchRpc.ListKingHistory(l.ctx, &matchpb.ListKingHistoryRequest{
		PoolId: configID, PageSize: int32(size), PageToken: pageToken,
	})
	if err != nil {
		return nil, err
	}
	out := &types.MatchKingHistoryResp{
		List:          make([]types.MatchKingReign, 0, len(reply.Reigns)),
		NextPageToken: reply.NextPageToken,
		Total:         reply.Total,
	}
	profiles := make(map[int64][2]string)
	for _, reign := range reply.Reigns {
		if reign == nil {
			continue
		}
		nickname, avatar := profiles[reign.UserId][0], profiles[reign.UserId][1]
		if _, ok := profiles[reign.UserId]; !ok {
			nickname, avatar = l.kingProfile(reign.UserId)
			profiles[reign.UserId] = [2]string{nickname, avatar}
		}
		out.List = append(out.List, types.MatchKingReign{
			UserId:         reign.UserId,
			UserNickname:   nickname,
			AvatarUrl:      avatar,
			StartDraw:      reign.StartDraw,
			EndDraw:        reign.EndDraw,
			DrawCount:      reign.DrawCount,
			RewardPoints:   formatCentiPoints(reign.RewardCentiPoints),
			CreditedPoints: reign.CreditedPoints,
			StartedAt:      reign.StartedAt,
			EndedAt:        reign.EndedAt,
			Active:         reign.Active,
		})
	}
	return out, nil
}

// 对对碰购买入口
func (l *MatchLogic) Quote(req *types.MatchQuoteReq) (*types.MatchQuoteResp, error) {
	if req.UseLoyaltyOffset {
		return nil, status.Error(codes.FailedPrecondition, "memory match does not accept loyalty offset")
	}
	userID, err := matchUser(l.ctx)
	if err != nil {
		return nil, err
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
	quote := matchFullQuote(pool)
	if req.UserCouponId > 0 {
		quote, err = l.svcCtx.MarketingRpc.QuoteCheckout(l.ctx, &marketing.QuoteCheckoutReq{
			RequestId:        requestID,
			UserId:           userID,
			BoxId:            pool.Id,
			UserCouponId:     req.UserCouponId,
			UseLoyaltyOffset: false,
			GrossFen:         pool.PriceFen,
		})
		if err != nil {
			return nil, err
		}
	}
	return &types.MatchQuoteResp{
		RequestId:           requestID,
		QuoteToken:          quote.QuoteToken,
		GrossFen:            quote.GrossFen,
		CouponDiscountFen:   quote.CouponDiscountFen,
		CouponNo:            quote.CouponNo,
		LoyaltyPointsDebit:  quote.LoyaltyPointsDebit,
		LoyaltyFen:          quote.LoyaltyFen,
		PayableFen:          quote.PayableFen,
		CashFen:             quote.CashFen,
		LoyaltyPointBalance: quote.LoyaltyPointBalance,
		LoyaltyOffsetRate:   quote.LoyaltyOffsetRate,
		LoyaltyMaxFen:       quote.LoyaltyMaxFen,
	}, nil
}

func (l *MatchLogic) Purchase(req *types.MatchPurchaseReq) (*types.MatchPurchaseResp, error) {
	if req.UseLoyaltyOffset {
		return nil, status.Error(codes.FailedPrecondition, "memory match does not accept loyalty offset")
	}
	userID, err := matchUser(l.ctx)
	if err != nil {
		return nil, err
	}
	method := strings.ToUpper(strings.TrimSpace(req.PaymentMethod))
	if method == "" {
		method = "WALLET"
	}
	if method != "WALLET" && method != "ALIPAY" && method != "WECHAT" && method != "BANK_CARD" {
		return nil, status.Error(codes.InvalidArgument, "invalid payment method")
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

	// 无券路径与 server_v2 一致：按发布价直接扣款，不创建营销报价。
	quote := matchFullQuote(pool)
	if req.UserCouponId > 0 {
		quote, err = l.svcCtx.MarketingRpc.QuoteCheckout(l.ctx, &marketing.QuoteCheckoutReq{
			RequestId:        requestID,
			UserId:           userID,
			BoxId:            pool.Id,
			UserCouponId:     req.UserCouponId,
			UseLoyaltyOffset: false,
			GrossFen:         pool.PriceFen,
		})
		if err != nil {
			return nil, err
		}
		lock, err := l.svcCtx.MarketingRpc.LockQuote(l.ctx, &marketing.LockQuoteReq{
			RequestId: requestID, QuoteToken: quote.QuoteToken,
		})
		if err != nil {
			return nil, err
		}
		if lock.UserId != userID || lock.BoxId != pool.Id || lock.GrossFen != pool.PriceFen {
			l.releaseMatchQuote(requestID, quote.QuoteToken)
			return nil, status.Error(codes.FailedPrecondition, "quote does not match current user or pool")
		}
		// 已完成过的购买重试：直接读回已有会话，不重复扣款。
		if lock.Status == "USED" {
			sessionResp, err := l.svcCtx.MatchRpc.StartSession(l.ctx, &matchpb.StartSessionRequest{
				RequestId: requestID, UserId: userID, PoolId: pool.Id, PaymentId: requestID,
				FacePresetId: req.FacePresetId, BackPresetId: req.BackPresetId,
			})
			if err != nil {
				return nil, err
			}
			if sessionResp.Session == nil {
				return nil, status.Error(codes.Internal, "match session is empty")
			}
			return matchPurchaseResponse(sessionResp.Session, quote, req), nil
		}
	} else {
		// 无券重试：已有会话直接返回，避免重复冻结/扣款。
		existing, getErr := l.svcCtx.MatchRpc.GetSessionByRequest(l.ctx, &matchpb.GetSessionByRequestRequest{
			RequestId: requestID, UserId: userID,
		})
		if getErr == nil && existing.Session != nil {
			return matchPurchaseResponse(existing.Session, quote, req), nil
		}
		if getErr != nil && status.Code(getErr) != codes.NotFound {
			return nil, getErr
		}
	}

	// 外部支付：先冻结吉祥值，再创建支付宝/微信/银行卡支付单。
	// 支付成功后由 paymentStatus 轮询或支付回调创建会话并核销报价。
	// 如果券/吉祥值把现金腿抵到 0，则无需外部支付，直接走下面的同步流程。
	allowed, err := evaluateMatchBindings(l.ctx, l.svcCtx, userID, pool.Id, "DRAW",
		matchEligibilityChecks(pool.EligibilityBindings), matchEligibilityFacts(req.EligibilityFacts))
	if err != nil {
		l.releaseMatchQuote(requestID, quote.QuoteToken)
		return nil, err
	}
	if !allowed {
		l.releaseMatchQuote(requestID, quote.QuoteToken)
		return nil, status.Error(codes.PermissionDenied, "eligibility check failed")
	}

	if method != "WALLET" && quote.CashFen > 0 {
		return l.createMatchPayment(requestID, userID, pool, quote, req, method)
	}

	cashHoldID, err := matchHoldID(requestID, "c")
	if err != nil {
		l.releaseMatchQuote(requestID, quote.QuoteToken)
		return nil, err
	}
	pointsHoldID, err := matchHoldID(requestID, "p")
	if err != nil {
		l.releaseMatchQuote(requestID, quote.QuoteToken)
		return nil, err
	}

	if quote.CashFen > 0 {
		if _, err := l.svcCtx.AssetsRpc.Hold(l.ctx, &assets.HoldRequest{
			RequestId: cashHoldID, UserId: userID,
			WalletKind: assets.WalletKind_WALLET_KIND_CASH, AmountFen: quote.CashFen,
			BizType: "match", BizId: strconv.FormatInt(pool.Id, 10),
		}); err != nil {
			l.releaseMatchQuote(requestID, quote.QuoteToken)
			return nil, err
		}
	}
	if quote.LoyaltyPointsDebit > 0 {
		if _, err := l.svcCtx.AssetsRpc.Hold(l.ctx, &assets.HoldRequest{
			RequestId: pointsHoldID, UserId: userID,
			WalletKind: assets.WalletKind_WALLET_KIND_FORTUNE, AmountFen: quote.LoyaltyPointsDebit,
			BizType: "match_loyalty", BizId: strconv.FormatInt(pool.Id, 10),
		}); err != nil {
			l.releaseMatchHold(cashHoldID, "match loyalty hold failed")
			l.releaseMatchQuote(requestID, quote.QuoteToken)
			return nil, err
		}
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
		l.releaseMatchHold(cashHoldID, "match start failed")
		l.releaseMatchHold(pointsHoldID, "match start failed")
		l.releaseMatchQuote(requestID, quote.QuoteToken)
		return nil, err
	}

	// 会话已建立，必须完成扣款；这里失败不释放，靠同一个 request_id 重试补扣。
	if quote.CashFen > 0 {
		if _, err := l.svcCtx.AssetsRpc.CaptureHold(l.ctx, &assets.CaptureHoldRequest{RequestId: cashHoldID}); err != nil {
			return nil, err
		}
	}
	if quote.LoyaltyPointsDebit > 0 {
		if _, err := l.svcCtx.AssetsRpc.CaptureHold(l.ctx, &assets.CaptureHoldRequest{RequestId: pointsHoldID}); err != nil {
			return nil, err
		}
	}
	if err := l.commitMatchQuote(quote.QuoteToken); err != nil {
		return nil, err
	}
	if sessionResp.Session == nil {
		return nil, status.Error(codes.Internal, "match session is empty")
	}
	return matchPurchaseResponse(sessionResp.Session, quote, req), nil
}

func matchPurchaseResponse(session *matchpb.Session, quote *marketing.QuoteCheckoutResp, req *types.MatchPurchaseReq) *types.MatchPurchaseResp {
	if session == nil {
		return nil
	}
	return &types.MatchPurchaseResp{
		SessionId:          session.Id,
		PurchasedRounds:    session.PurchasedRounds,
		Status:             "success",
		PaidMinor:          quote.PayableFen,
		GrossFen:           quote.GrossFen,
		CouponDiscountFen:  quote.CouponDiscountFen,
		CouponNo:           quote.CouponNo,
		LoyaltyPointsDebit: quote.LoyaltyPointsDebit,
		LoyaltyFen:         quote.LoyaltyFen,
		PayableFen:         quote.PayableFen,
		CashFen:            quote.CashFen,
		State:              matchSessionState(session.State),
		FacePresetId:       req.FacePresetId,
		BackPresetId:       req.BackPresetId,
	}
}

func (l *MatchLogic) releaseMatchQuote(requestID, token string) {
	if token == "" {
		return
	}
	_, _ = l.svcCtx.MarketingRpc.ReleaseQuote(l.ctx, &marketing.ReleaseQuoteReq{
		RequestId: requestID, QuoteToken: token,
	})
}

func (l *MatchLogic) commitMatchQuote(token string) error {
	if token == "" {
		return nil
	}
	_, err := l.svcCtx.MarketingRpc.CommitQuote(l.ctx, &marketing.CommitQuoteReq{QuoteToken: token})
	return err
}

func matchFullQuote(pool *matchpb.Pool) *marketing.QuoteCheckoutResp {
	return &marketing.QuoteCheckoutResp{
		GrossFen: pool.PriceFen, PayableFen: pool.PriceFen, CashFen: pool.PriceFen,
	}
}

func matchHoldID(requestID, leg string) (string, error) {
	id := requestID + ":" + leg
	if len(id) > 64 {
		return "", status.Error(codes.InvalidArgument, "request_id is too long")
	}
	return id, nil
}

func (l *MatchLogic) releaseMatchHold(holdID, reason string) {
	if holdID == "" {
		return
	}
	_, _ = l.svcCtx.AssetsRpc.ReleaseHold(l.ctx, &assets.ReleaseHoldRequest{RequestId: holdID, Reason: reason})
}

// matchPaymentMeta 是写入 assets.payment_orders.metadata_json 的购买上下文。
// 外部支付确认时，gateway 只拿得到 request_id，需要靠这份 JSON 恢复：
// 买了哪个池、用了哪张券、冻结了多少吉祥值、卡面/卡背是什么。
type matchPaymentMeta struct {
	Biz                string `json:"biz"`
	RequestId          string `json:"requestId"`
	UserId             int64  `json:"userId"`
	PoolId             int64  `json:"poolId"`
	QuoteToken         string `json:"quoteToken"`
	FacePresetId       int64  `json:"facePresetId"`
	BackPresetId       int64  `json:"backPresetId"`
	LoyaltyPointsDebit int64  `json:"loyaltyPointsDebit"`
	GrossFen           int64  `json:"grossFen"`
	CouponDiscountFen  int64  `json:"couponDiscountFen"`
	LoyaltyFen         int64  `json:"loyaltyFen"`
	CashFen            int64  `json:"cashFen"`
	PayableFen         int64  `json:"payableFen"`
	CouponNo           string `json:"couponNo"`
}

func matchPaymentMethodValue(method string) assets.PaymentMethod {
	switch method {
	case "ALIPAY":
		return assets.PaymentMethod_PAYMENT_METHOD_ALIPAY
	case "WECHAT":
		return assets.PaymentMethod_PAYMENT_METHOD_WECHAT
	case "BANK_CARD":
		return assets.PaymentMethod_PAYMENT_METHOD_BANK_CARD
	default:
		return assets.PaymentMethod_PAYMENT_METHOD_WALLET
	}
}

func (l *MatchLogic) createMatchPayment(requestID string, userID int64, pool *matchpb.Pool, quote *marketing.QuoteCheckoutResp, req *types.MatchPurchaseReq, method string) (*types.MatchPurchaseResp, error) {
	pointsHoldID, err := matchHoldID(requestID, "p")
	if err != nil {
		l.releaseMatchQuote(requestID, quote.QuoteToken)
		return nil, err
	}
	// 外部支付只收现金腿；吉祥值仍然走钱包冻结，支付成功后 Capture，失败/过期释放。
	if quote.LoyaltyPointsDebit > 0 {
		if _, err := l.svcCtx.AssetsRpc.Hold(l.ctx, &assets.HoldRequest{
			RequestId: pointsHoldID, UserId: userID,
			WalletKind: assets.WalletKind_WALLET_KIND_FORTUNE, AmountFen: quote.LoyaltyPointsDebit,
			BizType: "match_loyalty", BizId: strconv.FormatInt(pool.Id, 10),
		}); err != nil {
			l.releaseMatchQuote(requestID, quote.QuoteToken)
			return nil, err
		}
	}
	meta := matchPaymentMeta{
		Biz: "match", RequestId: requestID, UserId: userID, PoolId: pool.Id,
		QuoteToken: quote.QuoteToken, FacePresetId: req.FacePresetId, BackPresetId: req.BackPresetId,
		LoyaltyPointsDebit: quote.LoyaltyPointsDebit, GrossFen: quote.GrossFen,
		CouponDiscountFen: quote.CouponDiscountFen, LoyaltyFen: quote.LoyaltyFen,
		CashFen: quote.CashFen, PayableFen: quote.PayableFen, CouponNo: quote.CouponNo,
	}
	raw, _ := json.Marshal(meta)
	payment, err := l.svcCtx.AssetsRpc.CreatePayment(l.ctx, &assets.CreatePaymentRequest{
		RequestId: requestID,
		UserId:    userID,
		AmountFen: quote.CashFen,
		Method:    matchPaymentMethodValue(method),
		Subject:   "memory match purchase",
		ExpireAt:  time.Now().Add(15 * time.Minute).Unix(),
		Metadata:  string(raw),
	})
	if err != nil {
		l.releaseMatchHold(pointsHoldID, "create match payment failed")
		l.releaseMatchQuote(requestID, quote.QuoteToken)
		return nil, err
	}
	return matchPendingResponse(quote, req, method, payment.Payment), nil
}

func matchPendingResponse(quote *marketing.QuoteCheckoutResp, req *types.MatchPurchaseReq, method string, payment *assets.PaymentOrder) *types.MatchPurchaseResp {
	resp := &types.MatchPurchaseResp{
		Status:             "pending",
		PaymentMethod:      method,
		GrossFen:           quote.GrossFen,
		CouponDiscountFen:  quote.CouponDiscountFen,
		CouponNo:           quote.CouponNo,
		LoyaltyPointsDebit: quote.LoyaltyPointsDebit,
		LoyaltyFen:         quote.LoyaltyFen,
		PayableFen:         quote.PayableFen,
		CashFen:            quote.CashFen,
		FacePresetId:       req.FacePresetId,
		BackPresetId:       req.BackPresetId,
	}
	if payment != nil {
		resp.PaymentId = payment.RequestId
		resp.PayUrl = payment.PayUrl
		resp.PayParams = payment.PayParams
		resp.ExpireAt = payment.ExpireAt
	}
	return resp
}

// PaymentStatus 供前端短轮询外部支付结果。支付成功后在这里幂等地创建对碰会话。
func (l *MatchLogic) PaymentStatus(requestID string) (*types.MatchPurchaseResp, error) {
	userID, err := matchUser(l.ctx)
	if err != nil {
		return nil, err
	}
	paymentResp, err := l.svcCtx.AssetsRpc.GetPayment(l.ctx, &assets.GetPaymentRequest{RequestId: requestID})
	if err != nil {
		return nil, err
	}
	payment := paymentResp.Payment
	if payment == nil {
		return nil, status.Error(codes.NotFound, "payment not found")
	}
	if payment.UserId != userID {
		return nil, status.Error(codes.PermissionDenied, "payment does not belong to current user")
	}
	meta, err := parseMatchPaymentMeta(payment.Metadata)
	if err != nil || meta.Biz != "match" {
		return nil, status.Error(codes.NotFound, "match payment not found")
	}
	quote := quoteFromMatchMeta(meta)
	req := &types.MatchPurchaseReq{
		ConfigId: meta.PoolId, FacePresetId: meta.FacePresetId, BackPresetId: meta.BackPresetId,
	}
	if payment.Status != assets.PaymentStatus_PAYMENT_STATUS_PAID &&
		payment.ExpireAt > 0 && payment.ExpireAt <= time.Now().Unix() {
		l.abortMatchPayment(l.ctx, meta)
		resp := matchPendingResponse(quote, req, paymentMethodName(payment.Method), payment)
		resp.Status = "failed"
		return resp, nil
	}
	switch payment.Status {
	case assets.PaymentStatus_PAYMENT_STATUS_PAID:
		return confirmMatchPayment(l.ctx, l.svcCtx, payment, meta, quote, req)
	case assets.PaymentStatus_PAYMENT_STATUS_FAILED,
		assets.PaymentStatus_PAYMENT_STATUS_CLOSED,
		assets.PaymentStatus_PAYMENT_STATUS_REFUNDED:
		l.abortMatchPayment(l.ctx, meta)
		resp := matchPendingResponse(quote, req, paymentMethodName(payment.Method), payment)
		resp.Status = "failed"
		return resp, nil
	default:
		return matchPendingResponse(quote, req, paymentMethodName(payment.Method), payment), nil
	}
}

func parseMatchPaymentMeta(raw string) (*matchPaymentMeta, error) {
	var meta matchPaymentMeta
	if err := json.Unmarshal([]byte(raw), &meta); err != nil {
		return nil, err
	}
	return &meta, nil
}

func quoteFromMatchMeta(meta *matchPaymentMeta) *marketing.QuoteCheckoutResp {
	return &marketing.QuoteCheckoutResp{
		QuoteToken:         meta.QuoteToken,
		GrossFen:           meta.GrossFen,
		CouponDiscountFen:  meta.CouponDiscountFen,
		CouponNo:           meta.CouponNo,
		LoyaltyPointsDebit: meta.LoyaltyPointsDebit,
		PayableFen:         meta.PayableFen,
		CashFen:            meta.CashFen,
		LoyaltyFen:         meta.LoyaltyFen,
	}
}

func paymentMethodName(method assets.PaymentMethod) string {
	switch method {
	case assets.PaymentMethod_PAYMENT_METHOD_ALIPAY:
		return "ALIPAY"
	case assets.PaymentMethod_PAYMENT_METHOD_WECHAT:
		return "WECHAT"
	case assets.PaymentMethod_PAYMENT_METHOD_BANK_CARD:
		return "BANK_CARD"
	default:
		return "WALLET"
	}
}

func confirmMatchPayment(ctx context.Context, svcCtx *svc.ServiceContext, payment *assets.PaymentOrder, meta *matchPaymentMeta, quote *marketing.QuoteCheckoutResp, req *types.MatchPurchaseReq) (*types.MatchPurchaseResp, error) {
	sessionResp, err := svcCtx.MatchRpc.StartSession(ctx, &matchpb.StartSessionRequest{
		RequestId: meta.RequestId, UserId: meta.UserId, PoolId: meta.PoolId, PaymentId: payment.RequestId,
		FacePresetId: meta.FacePresetId, BackPresetId: meta.BackPresetId,
	})
	if err != nil {
		return nil, err
	}
	if meta.LoyaltyPointsDebit > 0 {
		holdID, err := matchHoldID(meta.RequestId, "p")
		if err != nil {
			return nil, err
		}
		if _, err := svcCtx.AssetsRpc.CaptureHold(ctx, &assets.CaptureHoldRequest{RequestId: holdID}); err != nil {
			return nil, err
		}
	}
	if meta.QuoteToken != "" {
		if _, err := svcCtx.MarketingRpc.CommitQuote(ctx, &marketing.CommitQuoteReq{QuoteToken: meta.QuoteToken}); err != nil {
			return nil, err
		}
	}
	if sessionResp.Session == nil {
		return nil, status.Error(codes.Internal, "match session is empty")
	}
	return matchPurchaseResponse(sessionResp.Session, quote, req), nil
}

func (l *MatchLogic) abortMatchPayment(ctx context.Context, meta *matchPaymentMeta) {
	if meta.LoyaltyPointsDebit > 0 {
		if holdID, err := matchHoldID(meta.RequestId, "p"); err == nil {
			_, _ = l.svcCtx.AssetsRpc.ReleaseHold(ctx, &assets.ReleaseHoldRequest{RequestId: holdID, Reason: "match payment failed"})
		}
	}
	if meta.QuoteToken != "" {
		_, _ = l.svcCtx.MarketingRpc.ReleaseQuote(ctx, &marketing.ReleaseQuoteReq{
			RequestId: meta.RequestId, QuoteToken: meta.QuoteToken,
		})
	}
}

// ConfirmMatchPayment 供支付回调调用：如果 request_id 属于外部支付的对碰单，则推进会话。
// 返回 handled=false 表示不是对碰支付，调用方继续走 trade.ConfirmPayment。
func ConfirmMatchPayment(ctx context.Context, svcCtx *svc.ServiceContext, requestID string) (bool, error) {
	paymentResp, err := svcCtx.AssetsRpc.GetPayment(ctx, &assets.GetPaymentRequest{RequestId: requestID})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return false, nil
		}
		return false, err
	}
	payment := paymentResp.Payment
	if payment == nil {
		return false, nil
	}
	meta, err := parseMatchPaymentMeta(payment.Metadata)
	if err != nil || meta.Biz != "match" {
		return false, nil
	}
	if payment.Status != assets.PaymentStatus_PAYMENT_STATUS_PAID {
		return true, nil
	}
	quote := quoteFromMatchMeta(meta)
	req := &types.MatchPurchaseReq{ConfigId: meta.PoolId, FacePresetId: meta.FacePresetId, BackPresetId: meta.BackPresetId}
	if _, err := confirmMatchPayment(ctx, svcCtx, payment, meta, quote, req); err != nil {
		return true, err
	}
	return true, nil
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

func (l *MatchLogic) SelectDestiny(sessionID int64, patternID, buffChoice int32, second bool) (*types.MatchActionResp, error) {
	userID, err := matchUser(l.ctx)
	if err != nil {
		return nil, err
	}
	if _, err := l.svcCtx.MatchRpc.GetSession(l.ctx, &matchpb.GetSessionRequest{SessionId: sessionID, UserId: userID}); err != nil {
		return nil, err
	}
	req := &matchpb.SelectDestinyRequest{SessionId: sessionID, RoundNo: 1, PatternId: patternID, BuffChoice: buffChoice}
	var sessionResp *matchpb.SessionResponse
	if second {
		sessionResp, err = l.svcCtx.MatchRpc.SelectSecondDestiny(l.ctx, req)
	} else {
		sessionResp, err = l.svcCtx.MatchRpc.SelectDestiny(l.ctx, req)
	}
	if err != nil {
		return nil, err
	}
	buffActive := false
	if sessionResp != nil && sessionResp.Session != nil {
		buffActive = sessionResp.Session.BuffActive
	}
	return &types.MatchActionResp{PatternId: patternID, Status: "ok", BuffActive: buffActive}, nil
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
	page, size := pagination.NormalizeInt(int(req.Page), int(req.PageSize), 20)
	pageToken := ""
	if page > 1 {
		pageToken = fmt.Sprintf("%d", (page-1)*size)
	}
	resp, err := l.svcCtx.MatchRpc.ListRecords(l.ctx, &matchpb.ListRecordsRequest{
		UserId:    userID,
		PageSize:  int32(size),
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
				ImageUrl:         award.ImageUrl,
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
