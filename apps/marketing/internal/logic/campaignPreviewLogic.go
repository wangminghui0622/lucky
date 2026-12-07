package logic

import (
	"context"
	"encoding/json"
	"time"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CampaignPreviewLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCampaignPreviewLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CampaignPreviewLogic {
	return &CampaignPreviewLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *CampaignPreviewLogic) CampaignPreview(in *marketing.CampaignPreviewReq) (*marketing.CampaignPreviewResp, error) {
	tenant, err := couponTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	row, err := loadCampaign(l.ctx, l.svcCtx.DB, tenant, in.CampaignKey)
	if err != nil {
		return nil, status.Error(codes.NotFound, "campaign not found")
	}
	cfg := campaignConfigOf(row)
	today := todayString()
	out := &marketing.CampaignPreviewResp{
		CampaignKey: row.CampaignKey, Kind: campaignKindForClient(row.Kind),
		SpinDailyLimit: int64(cfg.SpinDailyLimit), PreviewPrizes: campaignPrizeItems(cfg.Prizes),
	}
	if out.SpinDailyLimit <= 0 {
		out.SpinDailyLimit = -1
		out.SpinsLeft = -1
	}
	switch row.Kind {
	case 1:
		var sign struct {
			LastDate string `gorm:"column:last_date"`
			Streak   int64  `gorm:"column:streak"`
		}
		res := l.svcCtx.DB.WithContext(l.ctx).Table("campaign_sign_ins").
			Select("DATE_FORMAT(last_signed_on, '%Y-%m-%d') AS last_date, streak").
			Where("tenant_id = ? AND campaign_id = ? AND user_id = ?", tenant, row.ID, in.UserId).
			Limit(1).
			Scan(&sign)
		if res.Error == nil && sign.LastDate != "" {
			out.Streak = sign.Streak
			out.AlreadyParticipated = sign.LastDate == today
		}
		out.NextStreak = out.Streak + 1
		if out.AlreadyParticipated {
			out.NextStreak = out.Streak
		} else if sign.LastDate != time.Now().AddDate(0, 0, -1).Format("2006-01-02") {
			out.NextStreak = 1
		}
	case 2:
		if in.Code != "" {
			var codeRow struct {
				ID           int64  `gorm:"column:id"`
				Max          int64  `gorm:"column:max_redemptions"`
				Redeemed     int64  `gorm:"column:redeemed_count"`
				PerUserLimit int64  `gorm:"column:per_user_limit"`
				PrizeConfig  string `gorm:"column:prize_config"`
				Status       int32  `gorm:"column:status"`
			}
			res := l.svcCtx.DB.WithContext(l.ctx).Table("campaign_redemption_codes").
				Select("id, max_redemptions, redeemed_count, per_user_limit, prize_config, status").
				Where("tenant_id = ? AND campaign_id = ? AND code = ?", tenant, row.ID, in.Code).
				Limit(1).
				Scan(&codeRow)
			if res.Error != nil || res.RowsAffected == 0 || codeRow.Status != campaignRedemptionCodeStatusEnabled {
				return nil, status.Error(codes.NotFound, "redemption code not found")
			}
			var times int64
			_ = l.svcCtx.DB.WithContext(l.ctx).Table("campaign_redemption_users").
				Select("COALESCE(times, 0)").
				Where("tenant_id = ? AND campaign_id = ? AND code = ? AND user_id = ?",
					tenant, row.ID, in.Code, in.UserId).
				Limit(1).
				Scan(&times).Error
			out.RedemptionTimes = times
			out.RedemptionUserLimit = codeRow.PerUserLimit
			out.AlreadyParticipated = times >= codeRow.PerUserLimit || (codeRow.Max > 0 && codeRow.Redeemed >= codeRow.Max)
			var prizes []campaignPrize
			_ = json.Unmarshal([]byte(codeRow.PrizeConfig), &prizes)
			if len(prizes) > 0 {
				out.PreviewPrizes = campaignPrizeItems(prizes)
			}
		}
	case 13:
		var slots []struct {
			SlotIndex        int64  `gorm:"column:slot_index"`
			Label            string `gorm:"column:label"`
			Weight           int64  `gorm:"column:weight"`
			PrizeKind        int64  `gorm:"column:prize_kind"`
			CashFen          int64  `gorm:"column:cash_fen"`
			PointsAmount     int64  `gorm:"column:points_amount"`
			CouponTemplateNo string `gorm:"column:coupon_template_no"`
			Remaining        int64  `gorm:"column:remaining"`
		}
		_ = l.svcCtx.DB.WithContext(l.ctx).Table("campaign_wheel_slots").
			Select("slot_index, label, weight, prize_kind, cash_fen, points_amount, coupon_template_no, remaining").
			Where("tenant_id = ? AND campaign_id = ? AND (remaining < 0 OR remaining > 0)", tenant, row.ID).
			Order("slot_index").
			Scan(&slots).Error
		out.Slots = make([]*marketing.WheelSlotItem, 0, len(slots))
		for _, slot := range slots {
			out.Slots = append(out.Slots, &marketing.WheelSlotItem{
				SlotIndex: slot.SlotIndex, Label: slot.Label, Weight: slot.Weight, Remaining: slot.Remaining,
				Prize: campaignPrizeItem(campaignPrize{
					Kind: slot.PrizeKind, CashFen: slot.CashFen, Points: slot.PointsAmount,
					CouponTemplateNo: slot.CouponTemplateNo,
				}),
			})
		}
		if out.SpinDailyLimit > 0 {
			var used int64
			_ = l.svcCtx.DB.WithContext(l.ctx).Table("campaign_wheel_daily").
				Select("COALESCE(spin_count, 0)").
				Where("tenant_id = ? AND campaign_id = ? AND user_id = ? AND spin_date = ?",
					tenant, row.ID, in.UserId, today).
				Limit(1).
				Scan(&used).Error
			out.SpinsLeft = out.SpinDailyLimit - used
			if out.SpinsLeft < 0 {
				out.SpinsLeft = 0
			}
		}
	}
	return out, nil
}
