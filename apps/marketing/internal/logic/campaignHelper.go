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
	err := db.WithContext(ctx).Raw(`SELECT c.id, c.campaign_key, c.name, c.kind, c.config_json,
		c.start_at, c.end_at, c.status, c.published_version,
		COALESCE(v.config_json, c.config_json) AS version_config,
		COALESCE(v.name, c.name) AS version_name,
		COALESCE(v.state, ?) AS version_state
		FROM campaigns c
		LEFT JOIN campaign_versions v ON v.tenant_id=c.tenant_id AND v.campaign_id=c.id AND v.version=c.published_version
		WHERE c.tenant_id=? AND c.campaign_key=? LIMIT 1`,
		campaignVersionStateNone, tenant, key).Scan(&row).Error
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
		if err := svcCtx.DB.WithContext(ctx).Exec(`INSERT INTO campaign_prize_grants
			(grant_no, participation_id, idem_key, user_id, prize_kind, amount_fen, points_amount,
			 coupon_template_no, box_id, status, created_at, updated_at, tenant_id)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW(), ?)
			ON DUPLICATE KEY UPDATE grant_no=VALUES(grant_no)`,
			grantNo, participationID, idemKey, userID, prize.Kind, prize.CashFen,
			prize.Points, prize.CouponTemplateNo, prize.BoxId, campaignPrizeGrantStatusPending, tenant).Error; err != nil {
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
			if err := svcCtx.DB.WithContext(ctx).Exec(`INSERT INTO user_coupons
				(tenant_id, coupon_no, user_id, template_no, status, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, NOW(), NOW())
				ON DUPLICATE KEY UPDATE coupon_no=VALUES(coupon_no)`,
				tenant, couponNo, userID, prize.CouponTemplateNo, userCouponStatusAvailable).Error; err != nil {
				granted = false
			}
		case 4:
			entitlementNo := fmt.Sprintf("ce_%s_%d", idemKey, index)
			if err := svcCtx.DB.WithContext(ctx).Exec(`INSERT INTO campaign_box_entitlements
				(entitlement_no, user_id, box_id, campaign_id, status, granted_at, created_at, updated_at, tenant_id)
				VALUES (?, ?, ?, ?, ?, NOW(), NOW(), NOW(), ?)
				ON DUPLICATE KEY UPDATE entitlement_no=VALUES(entitlement_no)`,
				entitlementNo, userID, prize.BoxId, campaignID, campaignBoxEntitlementStatusAvailable, tenant).Error; err != nil {
				granted = false
			}
		}
		if granted {
			_ = svcCtx.DB.WithContext(ctx).Exec(`UPDATE campaign_prize_grants SET status=?, granted_at=NOW()
				WHERE tenant_id=? AND grant_no=?`, campaignPrizeGrantStatusGranted, tenant, grantNo).Error
		}
		out = append(out, campaignPrizeItem(prize))
	}
	return out, nil
}
