package logic

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"lucky/apps/assets/assets"
	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"
	"lucky/pkg/utils/tenantctx"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type campaignRow struct {
	ID               int64     `gorm:"column:id"`
	CampaignKey      string    `gorm:"column:campaign_key"`
	Name             string    `gorm:"column:name"`
	Kind             int32     `gorm:"column:kind"`
	ConfigJSON       string    `gorm:"column:config_json"`
	StartAt          time.Time `gorm:"column:start_at"`
	EndAt            time.Time `gorm:"column:end_at"`
	Status           int32     `gorm:"column:status"`
	PublishedVersion int32     `gorm:"column:published_version"`
	VersionConfig    string    `gorm:"column:version_config"`
	VersionName      string    `gorm:"column:version_name"`
	VersionState     int32     `gorm:"column:version_state"`
}

type campaignConfig struct {
	TotalDays      int             `json:"totalDays"`
	SpinDailyLimit int             `json:"spinDailyLimit"`
	Prizes         []campaignPrize `json:"prizes"`
}

type campaignPrize struct {
	Kind             int64  `json:"kind"`
	Amount           string `json:"amount"`
	CashFen          int64  `json:"cashFen"`
	Points           int64  `json:"points"`
	CouponTemplateNo string `json:"couponTemplateNo"`
	CouponName       string `json:"couponName"`
	BoxId            int64  `json:"boxId"`
	BoxName          string `json:"boxName"`
}

func loadCampaign(ctx context.Context, db *gorm.DB, tenant int64, key string) (*campaignRow, error) {
	var row campaignRow
	err := db.WithContext(ctx).Table("campaigns AS c").
		Select(`c.id, c.campaign_key, c.name, c.kind, c.config_json,
			c.start_at, c.end_at, c.status, c.published_version,
			COALESCE(v.config_json, c.config_json) AS version_config,
			COALESCE(v.name, c.name) AS version_name,
			COALESCE(v.state, ?) AS version_state`, campaignVersionStateNone).
		Joins("LEFT JOIN campaign_versions v ON v.tenant_id = c.tenant_id AND v.campaign_id = c.id AND v.version = c.published_version").
		Where("c.tenant_id = ? AND c.campaign_key = ?", tenant, key).
		Limit(1).
		Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &row, nil
}

func campaignConfigOf(row *campaignRow) campaignConfig {
	var cfg campaignConfig
	_ = json.Unmarshal([]byte(row.VersionConfig), &cfg)
	if cfg.TotalDays <= 0 {
		cfg.TotalDays = 7
	}
	return cfg
}

func campaignKindForClient(kind int32) int64 {
	if kind == 13 {
		return 3
	}
	return int64(kind)
}

func campaignPrizeAmount(p campaignPrize) string {
	if p.Amount != "" {
		return p.Amount
	}
	if p.CashFen > 0 {
		return fmt.Sprintf("%.2f", float64(p.CashFen)/100)
	}
	return "0.00"
}

func campaignPrizeItem(p campaignPrize) *marketing.PrizeItem {
	return &marketing.PrizeItem{
		Kind: p.Kind, Amount: campaignPrizeAmount(p), Points: p.Points,
		CouponTemplateNo: p.CouponTemplateNo, CouponName: p.CouponName,
		BoxId: p.BoxId, BoxName: p.BoxName,
	}
}

func campaignPrizeItems(prizes []campaignPrize) []*marketing.PrizeItem {
	out := make([]*marketing.PrizeItem, 0, len(prizes))
	for _, p := range prizes {
		out = append(out, campaignPrizeItem(p))
	}
	return out
}

func campaignInWindow(row *campaignRow, now time.Time) bool {
	return row.Status == campaignStatusActive && row.PublishedVersion > 0 && !now.Before(row.StartAt) && !now.After(row.EndAt)
}

func todayString() string {
	return time.Now().Format("2006-01-02")
}

func grantCampaignPrizes(ctx context.Context, svcCtx *svc.ServiceContext, tenant, userID, campaignID, participationID int64, idemKey string, prizes []campaignPrize) ([]*marketing.PrizeItem, error) {
	out := make([]*marketing.PrizeItem, 0, len(prizes))
	for i, prize := range prizes {
		index := i + 1
		grantNo := fmt.Sprintf("pg_%s#%d", idemKey, index)
		if err := svcCtx.DB.WithContext(ctx).Table("campaign_prize_grants").
			Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{
				"grant_no": gorm.Expr("VALUES(grant_no)"),
			})}).
			Create(map[string]any{
				"grant_no": grantNo, "participation_id": participationID, "idem_key": idemKey,
				"user_id": userID, "prize_kind": prize.Kind, "amount_fen": prize.CashFen,
				"points_amount": prize.Points, "coupon_template_no": prize.CouponTemplateNo,
				"box_id": prize.BoxId, "status": campaignPrizeGrantStatusPending,
				"created_at": gorm.Expr("NOW()"), "updated_at": gorm.Expr("NOW()"), "tenant_id": tenant,
			}).Error; err != nil {
			return nil, err
		}
		granted := true
		switch prize.Kind {
		case 1, 2:
			walletKind := assets.WalletKind_WALLET_KIND_CASH
			amount := prize.CashFen
			if prize.Kind == 2 {
				walletKind, amount = assets.WalletKind_WALLET_KIND_POINTS, prize.Points
			}
			if amount > 0 {
				ctxOut := tenantctx.Outgoing(ctx, tenant)
				if _, err := svcCtx.Assets.Credit(ctxOut, &assets.CreditRequest{
					RequestId: fmt.Sprintf("campaign-grant:%s:%d", idemKey, index),
					UserId:    userID, WalletKind: walletKind, AmountFen: amount,
					BizType: "campaign_prize", BizId: idemKey, Remark: "campaign prize",
				}); err != nil {
					granted = false
				}
			}
		case 3:
			couponNo := fmt.Sprintf("uc_%s_%d", idemKey, index)
			if err := svcCtx.DB.WithContext(ctx).Table("user_coupons").
				Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{
					"coupon_no": gorm.Expr("VALUES(coupon_no)"),
				})}).
				Create(map[string]any{
					"tenant_id": tenant, "coupon_no": couponNo, "user_id": userID,
					"template_no": prize.CouponTemplateNo, "status": userCouponStatusAvailable,
					"created_at": gorm.Expr("NOW()"), "updated_at": gorm.Expr("NOW()"),
				}).Error; err != nil {
				granted = false
			}
		case 4:
			entitlementNo := fmt.Sprintf("ce_%s_%d", idemKey, index)
			if err := svcCtx.DB.WithContext(ctx).Table("campaign_box_entitlements").
				Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{
					"entitlement_no": gorm.Expr("VALUES(entitlement_no)"),
				})}).
				Create(map[string]any{
					"entitlement_no": entitlementNo, "user_id": userID, "box_id": prize.BoxId,
					"campaign_id": campaignID, "status": campaignBoxEntitlementStatusAvailable,
					"granted_at": gorm.Expr("NOW()"), "created_at": gorm.Expr("NOW()"),
					"updated_at": gorm.Expr("NOW()"), "tenant_id": tenant,
				}).Error; err != nil {
				granted = false
			}
		}
		if granted {
			_ = svcCtx.DB.WithContext(ctx).Table("campaign_prize_grants").
				Where("tenant_id = ? AND grant_no = ?", tenant, grantNo).
				Updates(map[string]any{
					"status": campaignPrizeGrantStatusGranted, "granted_at": gorm.Expr("NOW()"),
				}).Error
		}
		out = append(out, campaignPrizeItem(prize))
	}
	return out, nil
}
