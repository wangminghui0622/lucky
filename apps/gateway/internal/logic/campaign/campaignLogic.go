package campaign

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/apps/marketing/marketing"
	"lucky/pkg/utils/userctx"
)

// 营销活动类型转换：后台内部用 13 表示转盘，小程序展示用 3。
const (
	campaignKindPrizeWheel = 13 // 13 PRIZE_WHEEL
	campaignKindWheelUI    = 3  // 3 小程序转盘类型
)

type CampaignLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCampaignLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CampaignLogic {
	return &CampaignLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func campaignUser(ctx context.Context) (int64, error) {
	userID, ok := userctx.FromContext(ctx)
	if !ok || userID <= 0 {
		return 0, status.Error(codes.Unauthenticated, "unauthorized")
	}
	return userID, nil
}

func campaignKind(kind int64) int64 {
	if kind == campaignKindPrizeWheel {
		return campaignKindWheelUI
	}
	return kind
}

func campaignPrize(p *marketing.PrizeItem) types.CampaignPrize {
	if p == nil {
		return types.CampaignPrize{Amount: "0.00"}
	}
	return types.CampaignPrize{
		Kind: p.Kind, Amount: p.Amount, Points: p.Points,
		CouponTemplateNo: p.CouponTemplateNo, CouponName: p.CouponName,
		BoxId: p.BoxId, BoxName: p.BoxName,
	}
}

func campaignPrizes(items []*marketing.PrizeItem) []types.CampaignPrize {
	out := make([]types.CampaignPrize, 0, len(items))
	for _, item := range items {
		out = append(out, campaignPrize(item))
	}
	return out
}

func (l *CampaignLogic) List() (*types.CampaignListResp, error) {
	userID, err := campaignUser(l.ctx)
	if err != nil {
		return nil, err
	}
	resp, err := l.svcCtx.MarketingRpc.ListCampaigns(l.ctx, &marketing.ListCampaignsReq{UserId: userID})
	if err != nil {
		return nil, err
	}
	out := &types.CampaignListResp{List: make([]types.CampaignItem, 0, len(resp.Items))}
	for _, item := range resp.Items {
		out.List = append(out.List, types.CampaignItem{
			CampaignKey: item.CampaignKey, Name: item.Name, Kind: campaignKind(item.Kind),
			StartAt: item.StartAt, EndAt: item.EndAt, InWindow: item.InWindow,
			SignedToday: item.SignedToday, Streak: item.Streak, TotalDays: item.TotalDays,
			SpinsLeft: item.SpinsLeft, SpinDailyLimit: item.SpinDailyLimit,
		})
	}
	return out, nil
}

func (l *CampaignLogic) Preview(req *types.CampaignPreviewReq) (*types.CampaignPreviewResp, error) {
	userID, err := campaignUser(l.ctx)
	if err != nil {
		return nil, err
	}
	resp, err := l.svcCtx.MarketingRpc.CampaignPreview(l.ctx, &marketing.CampaignPreviewReq{
		UserId: userID, CampaignKey: req.CampaignKey, Code: req.Code,
	})
	if err != nil {
		return nil, err
	}
	out := &types.CampaignPreviewResp{
		CampaignKey: resp.CampaignKey, Kind: campaignKind(resp.Kind),
		AlreadyParticipated: resp.AlreadyParticipated, Streak: resp.Streak,
		NextStreak: resp.NextStreak, SpinsLeft: resp.SpinsLeft, SpinDailyLimit: resp.SpinDailyLimit,
		RedemptionTimes: resp.RedemptionTimes, RedemptionUserLimit: resp.RedemptionUserLimit,
		PreviewPrizes: campaignPrizes(resp.PreviewPrizes),
		Slots:         make([]types.CampaignWheelSlot, 0, len(resp.Slots)),
	}
	for _, slot := range resp.Slots {
		out.Slots = append(out.Slots, types.CampaignWheelSlot{
			SlotIndex: slot.SlotIndex, Label: slot.Label, Weight: slot.Weight,
			Remaining: slot.Remaining, Prize: campaignPrize(slot.Prize),
		})
	}
	return out, nil
}

func (l *CampaignLogic) Participate(req *types.CampaignParticipateReq) (*types.CampaignParticipateResp, error) {
	userID, err := campaignUser(l.ctx)
	if err != nil {
		return nil, err
	}
	resp, err := l.svcCtx.MarketingRpc.CampaignParticipate(l.ctx, &marketing.CampaignParticipateReq{
		UserId: userID, RequestId: req.RequestId, CampaignKey: req.CampaignKey, Code: req.Code,
	})
	if err != nil {
		return nil, err
	}
	return &types.CampaignParticipateResp{
		RequestId: resp.RequestId, Replayed: resp.Replayed, Streak: resp.Streak,
		SpinsLeft: resp.SpinsLeft, Prizes: campaignPrizes(resp.Prizes),
	}, nil
}

func (l *CampaignLogic) ListBoxes() (*types.CampaignBoxListResp, error) {
	userID, err := campaignUser(l.ctx)
	if err != nil {
		return nil, err
	}
	resp, err := l.svcCtx.MarketingRpc.ListCampaignBoxEntitlements(l.ctx, &marketing.ListCampaignBoxEntitlementsReq{UserId: userID})
	if err != nil {
		return nil, err
	}
	out := &types.CampaignBoxListResp{List: make([]types.CampaignEntitlementItem, 0, len(resp.Items))}
	for _, item := range resp.Items {
		out.List = append(out.List, types.CampaignEntitlementItem{
			EntitlementNo: item.EntitlementNo, BoxId: item.BoxId, BoxName: item.BoxName,
			Status: item.Status, GrantedAt: item.GrantedAt,
		})
	}
	return out, nil
}
