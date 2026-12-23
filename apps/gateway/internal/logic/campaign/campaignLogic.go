package campaign

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/apps/marketing/marketing"
	"lucky/apps/trade/trade"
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
	requestID := strings.TrimSpace(req.RequestId)
	if requestID == "" {
		requestID = uuid.NewString()
	}
	resp, err := l.svcCtx.MarketingRpc.CampaignParticipate(l.ctx, &marketing.CampaignParticipateReq{
		UserId: userID, RequestId: requestID, CampaignKey: req.CampaignKey, Code: req.Code,
	})
	if err != nil {
		return nil, err
	}
	return &types.CampaignParticipateResp{
		RequestId: resp.RequestId, Replayed: resp.Replayed, Streak: resp.Streak,
		SpinsLeft: resp.SpinsLeft, Prizes: campaignPrizes(resp.Prizes),
	}, nil
}

func (l *CampaignLogic) OpenBox(req *types.OpenCampaignBoxReq) (*types.OpenCampaignBoxResp, error) {
	userID, err := campaignUser(l.ctx)
	if err != nil {
		return nil, err
	}
	entitlementRef := strings.TrimSpace(req.EntitlementNo)
	if entitlementRef == "" {
		return nil, status.Error(codes.InvalidArgument, "entitlementNo is required")
	}
	key := strings.TrimSpace(req.IdempotencyKey)
	if key == "" {
		key = uuid.NewString()
	}
	if len(key) > 64 {
		return nil, status.Error(codes.InvalidArgument, "Idempotency-Key is too long")
	}
	entitlement, err := l.svcCtx.MarketingRpc.GetCampaignBoxEntitlement(l.ctx, &marketing.GetCampaignBoxEntitlementReq{
		UserId: userID, EntitlementNo: entitlementRef,
	})
	if err != nil {
		return nil, err
	}
	if entitlement == nil || entitlement.BoxId <= 0 {
		return nil, status.Error(codes.FailedPrecondition, "campaign box entitlement is invalid")
	}
	sum := sha256.Sum256([]byte("campaign-open:" + key))
	seed := hex.EncodeToString(sum[:])
	resp, err := l.svcCtx.TradeRpc.Buy(l.ctx, &trade.BuyRequest{
		RequestId:      key,
		IdempotencyKey: key,
		UserId:         userID,
		PoolId:         entitlement.BoxId,
		Count:          1,
		PaymentMethod:  trade.PaymentMethod_PAYMENT_METHOD_WALLET,
		EngineSeed:     seed,
		EntitlementNo:  entitlement.EntitlementNo,
	})
	if err != nil {
		return nil, err
	}
	order := resp.GetOrder()
	if order == nil {
		return nil, status.Error(codes.Internal, "campaign box open returned empty order")
	}
	openStatus := "pending"
	switch order.OrderStatus {
	case trade.OrderStatus_ORDER_STATUS_GRANTED:
		openStatus = "success"
	case trade.OrderStatus_ORDER_STATUS_FAILED,
		trade.OrderStatus_ORDER_STATUS_CLOSED,
		trade.OrderStatus_ORDER_STATUS_EXPIRED,
		trade.OrderStatus_ORDER_STATUS_REFUNDED:
		return nil, status.Error(codes.FailedPrecondition, "campaign box open failed")
	}
	return &types.OpenCampaignBoxResp{
		RequestId: key,
		OrderId:   "",
		OrderNo:   "",
		Status:    openStatus,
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
