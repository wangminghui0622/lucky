package logic

import (
	"context"
	"time"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListCampaignsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListCampaignsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCampaignsLogic {
	return &ListCampaignsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListCampaignsLogic) ListCampaigns(in *marketing.ListCampaignsReq) (*marketing.ListCampaignsResp, error) {
	tenant, err := couponTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	var rows []campaignRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("campaigns AS c").
		Select(`c.id, c.campaign_key, c.name, c.kind, c.config_json,
			c.start_at, c.end_at, c.status, c.published_version,
			COALESCE(v.config_json, c.config_json) AS version_config,
			COALESCE(v.name, c.name) AS version_name,
			COALESCE(v.state, ?) AS version_state`, campaignVersionStateNone).
		Joins("LEFT JOIN campaign_versions v ON v.tenant_id = c.tenant_id AND v.campaign_id = c.id AND v.version = c.published_version").
		Where("c.tenant_id = ? AND c.status = ? AND c.published_version > 0", tenant, campaignStatusActive).
		Order("c.id DESC").
		Limit(100).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	now := time.Now()
	today := todayString()
	out := &marketing.ListCampaignsResp{Items: make([]*marketing.CampaignItem, 0, len(rows))}
	for i := range rows {
		row := &rows[i]
		cfg := campaignConfigOf(row)
		item := &marketing.CampaignItem{
			CampaignKey: row.CampaignKey, Name: row.VersionName, Kind: campaignKindForClient(row.Kind),
			StartAt: row.StartAt.Unix(), EndAt: row.EndAt.Unix(),
			InWindow: campaignInWindow(row, now), SpinDailyLimit: int64(cfg.SpinDailyLimit),
		}
		if item.SpinDailyLimit <= 0 {
			item.SpinDailyLimit = -1
			item.SpinsLeft = -1
		}
		if row.Kind == 1 {
			var sign struct {
				LastDate string `gorm:"column:last_date"`
				Streak   int64  `gorm:"column:streak"`
				Total    int64  `gorm:"column:total_days"`
			}
			res := l.svcCtx.DB.WithContext(l.ctx).Table("campaign_sign_ins").
				Select("DATE_FORMAT(last_signed_on, '%Y-%m-%d') AS last_date, streak, total_days").
				Where("tenant_id = ? AND campaign_id = ? AND user_id = ?", tenant, row.ID, in.UserId).
				Limit(1).
				Scan(&sign)
			if res.Error == nil && sign.LastDate != "" {
				item.Streak = sign.Streak
				item.TotalDays = sign.Total
				item.SignedToday = sign.LastDate == today
			}
		}
		if row.Kind == 13 && item.SpinDailyLimit > 0 {
			var used int64
			_ = l.svcCtx.DB.WithContext(l.ctx).Table("campaign_wheel_daily").
				Select("COALESCE(spin_count, 0)").
				Where("tenant_id = ? AND campaign_id = ? AND user_id = ? AND spin_date = ?",
					tenant, row.ID, in.UserId, today).
				Limit(1).
				Scan(&used).Error
			item.SpinsLeft = item.SpinDailyLimit - used
			if item.SpinsLeft < 0 {
				item.SpinsLeft = 0
			}
		}
		out.Items = append(out.Items, item)
	}
	return out, nil
}
