package logic

import (
	"context"
	"encoding/json"
	"math/rand"
	"time"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type CampaignParticipateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCampaignParticipateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CampaignParticipateLogic {
	return &CampaignParticipateLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *CampaignParticipateLogic) CampaignParticipate(in *marketing.CampaignParticipateReq) (*marketing.CampaignParticipateResp, error) {
	tenant, err := couponTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	if in.UserId <= 0 || in.CampaignKey == "" || in.RequestId == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id, campaign_key and request_id required")
	}
	var replay string
	res := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT result_json FROM campaign_participations
		WHERE tenant_id=? AND idem_key=?`, tenant, in.RequestId).Scan(&replay)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected > 0 && replay != "" {
		var old marketing.CampaignParticipateResp
		if err := json.Unmarshal([]byte(replay), &old); err == nil {
			old.Replayed = true
			return &old, nil
		}
	}
	row, err := loadCampaign(l.ctx, l.svcCtx.DB, tenant, in.CampaignKey)
	if err != nil {
		return nil, status.Error(codes.NotFound, "campaign not found")
	}
	if !campaignInWindow(row, time.Now()) {
		return nil, status.Error(codes.FailedPrecondition, "campaign is not active")
	}
	cfg := campaignConfigOf(row)
	var prizes []campaignPrize
	var streak int64
	today := todayString()

	err = l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		switch row.Kind {
		case 1:
			var sign struct {
				LastDate string `gorm:"column:last_date"`
				Streak   int64  `gorm:"column:streak"`
				Total    int64  `gorm:"column:total_days"`
			}
			_ = tx.Raw(`SELECT DATE_FORMAT(last_signed_on, '%Y-%m-%d') AS last_date, streak, total_days FROM campaign_sign_ins
				WHERE tenant_id=? AND campaign_id=? AND user_id=? FOR UPDATE`,
				tenant, row.ID, in.UserId).Scan(&sign)
			found := sign.LastDate != ""
			if found && sign.LastDate == today {
				return status.Error(codes.FailedPrecondition, "already signed in today")
			}
			streak = 1
			total := int64(1)
			if found {
				yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
				if sign.LastDate == yesterday {
					streak = sign.Streak + 1
				}
				total = sign.Total + 1
			}
			if err := tx.Exec(`INSERT INTO campaign_sign_ins
				(tenant_id, campaign_id, user_id, streak, total_days, last_signed_on, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, NOW(), NOW())
				ON DUPLICATE KEY UPDATE streak=VALUES(streak), total_days=VALUES(total_days),
					last_signed_on=VALUES(last_signed_on), updated_at=NOW()`,
				tenant, row.ID, in.UserId, streak, total, today).Error; err != nil {
				return err
			}
			prizes = cfg.Prizes
		case 2:
			if in.Code == "" {
				return status.Error(codes.InvalidArgument, "redemption code required")
			}
			var codeRow struct {
				ID           int64  `gorm:"column:id"`
				Max          int64  `gorm:"column:max_redemptions"`
				Redeemed     int64  `gorm:"column:redeemed_count"`
				PerUserLimit int64  `gorm:"column:per_user_limit"`
				PrizeConfig  string `gorm:"column:prize_config"`
				Status       int32  `gorm:"column:status"`
			}
			r := tx.Raw(`SELECT id, max_redemptions, redeemed_count, per_user_limit, prize_config, status
				FROM campaign_redemption_codes WHERE tenant_id=? AND campaign_id=? AND code=? FOR UPDATE`,
				tenant, row.ID, in.Code).Scan(&codeRow)
			if r.Error != nil {
				return r.Error
			}
			if r.RowsAffected == 0 || codeRow.Status != campaignRedemptionCodeStatusEnabled {
				return status.Error(codes.NotFound, "redemption code not found")
			}
			if codeRow.Max > 0 && codeRow.Redeemed >= codeRow.Max {
				return status.Error(codes.FailedPrecondition, "redemption code exhausted")
			}
			var times int64
			_ = tx.Raw(`SELECT COALESCE(times,0) FROM campaign_redemption_users
				WHERE tenant_id=? AND campaign_id=? AND code=? AND user_id=? FOR UPDATE`,
				tenant, row.ID, in.Code, in.UserId).Scan(&times).Error
			if codeRow.PerUserLimit > 0 && times >= codeRow.PerUserLimit {
				return status.Error(codes.FailedPrecondition, "redemption limit reached")
			}
			if err := tx.Exec(`INSERT INTO campaign_redemption_users
				(tenant_id, campaign_id, code, user_id, times, created_at, updated_at)
				VALUES (?, ?, ?, ?, 1, NOW(), NOW())
				ON DUPLICATE KEY UPDATE times=times+1, updated_at=NOW()`,
				tenant, row.ID, in.Code, in.UserId).Error; err != nil {
				return err
			}
			if err := tx.Exec(`UPDATE campaign_redemption_codes SET redeemed_count=redeemed_count+1, updated_at=NOW()
				WHERE tenant_id=? AND id=?`, tenant, codeRow.ID).Error; err != nil {
				return err
			}
			_ = json.Unmarshal([]byte(codeRow.PrizeConfig), &prizes)
		case 13:
			var slots []struct {
				SlotIndex        int64  `gorm:"column:slot_index"`
				Weight           int64  `gorm:"column:weight"`
				PrizeKind        int64  `gorm:"column:prize_kind"`
				CashFen          int64  `gorm:"column:cash_fen"`
				PointsAmount     int64  `gorm:"column:points_amount"`
				CouponTemplateNo string `gorm:"column:coupon_template_no"`
				Remaining        int64  `gorm:"column:remaining"`
			}
			if err := tx.Raw(`SELECT slot_index, weight, prize_kind, cash_fen, points_amount,
				coupon_template_no, remaining FROM campaign_wheel_slots
				WHERE tenant_id=? AND campaign_id=? AND (remaining < 0 OR remaining > 0)
				ORDER BY slot_index FOR UPDATE`, tenant, row.ID).Scan(&slots).Error; err != nil {
				return err
			}
			if len(slots) == 0 {
				return status.Error(codes.FailedPrecondition, "wheel has no available slots")
			}
			var total int64
			for _, slot := range slots {
				if slot.Weight > 0 {
					total += slot.Weight
				}
			}
			if total <= 0 {
				return status.Error(codes.FailedPrecondition, "wheel has no weight")
			}
			pick := rand.Int63n(total)
			var chosen *struct {
				SlotIndex        int64  `gorm:"column:slot_index"`
				Weight           int64  `gorm:"column:weight"`
				PrizeKind        int64  `gorm:"column:prize_kind"`
				CashFen          int64  `gorm:"column:cash_fen"`
				PointsAmount     int64  `gorm:"column:points_amount"`
				CouponTemplateNo string `gorm:"column:coupon_template_no"`
				Remaining        int64  `gorm:"column:remaining"`
			}
			for i := range slots {
				if slots[i].Weight <= 0 {
					continue
				}
				if pick < slots[i].Weight {
					chosen = &slots[i]
					break
				}
				pick -= slots[i].Weight
			}
			if chosen == nil {
				return status.Error(codes.Internal, "wheel pick failed")
			}
			if chosen.Remaining > 0 {
				if err := tx.Exec(`UPDATE campaign_wheel_slots SET remaining=remaining-1, updated_at=NOW()
					WHERE tenant_id=? AND campaign_id=? AND slot_index=? AND remaining>0`,
					tenant, row.ID, chosen.SlotIndex).Error; err != nil {
					return err
				}
			}
			if err := tx.Exec(`INSERT INTO campaign_wheel_daily
				(tenant_id, campaign_id, user_id, spin_date, spin_count, created_at, updated_at)
				VALUES (?, ?, ?, ?, 1, NOW(), NOW())
				ON DUPLICATE KEY UPDATE spin_count=spin_count+1, updated_at=NOW()`,
				tenant, row.ID, in.UserId, today).Error; err != nil {
				return err
			}
			prizes = []campaignPrize{{
				Kind: chosen.PrizeKind, CashFen: chosen.CashFen, Points: chosen.PointsAmount,
				CouponTemplateNo: chosen.CouponTemplateNo,
			}}
		default:
			return status.Error(codes.Unimplemented, "campaign kind not supported")
		}
		return tx.Exec(`INSERT INTO campaign_participations
			(idem_key, campaign_id, user_id, kind, result_json, created_at, tenant_id)
			VALUES (?, ?, ?, ?, '{}', NOW(), ?)`,
			in.RequestId, row.ID, in.UserId, row.Kind, tenant).Error
	})
	if err != nil {
		return nil, err
	}
	var participationID int64
	_ = l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT id FROM campaign_participations
		WHERE tenant_id=? AND idem_key=?`, tenant, in.RequestId).Scan(&participationID).Error
	granted, err := grantCampaignPrizes(l.ctx, l.svcCtx, tenant, in.UserId, row.ID, participationID, in.RequestId, prizes)
	if err != nil {
		return nil, err
	}
	out := &marketing.CampaignParticipateResp{
		RequestId: in.RequestId, IdemKey: in.RequestId, Streak: streak, SpinsLeft: -1, Prizes: granted,
	}
	if row.Kind == 13 {
		out.SpinsLeft = -1
	}
	if payload, err := json.Marshal(out); err == nil {
		_ = l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE campaign_participations SET result_json=?
			WHERE tenant_id=? AND idem_key=?`, string(payload), tenant, in.RequestId).Error
	}
	return out, nil
}
