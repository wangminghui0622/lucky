package logic

import (
	"context"
	"time"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"google.golang.org/protobuf/encoding/protojson"
	"gorm.io/gorm"
)

type campaignHeadRow struct {
	ID               uint64    `gorm:"column:id"`
	CampaignKey      string    `gorm:"column:campaign_key"`
	Name             string    `gorm:"column:name"`
	Kind             int32     `gorm:"column:kind"`
	ConfigJSON       string    `gorm:"column:config_json"`
	StartAt          time.Time `gorm:"column:start_at"`
	EndAt            time.Time `gorm:"column:end_at"`
	Status           int32     `gorm:"column:status"`
	PublishedVersion uint32    `gorm:"column:published_version"`
}

type campaignVersionRow struct {
	Version    uint32    `gorm:"column:version"`
	Kind       int32     `gorm:"column:kind"`
	Name       string    `gorm:"column:name"`
	State      uint32    `gorm:"column:state"`
	ConfigJSON string    `gorm:"column:config_json"`
	StartAt    time.Time `gorm:"column:start_at"`
	EndAt      time.Time `gorm:"column:end_at"`
}

func loadCampaignHead(ctx context.Context, svcCtx *svc.ServiceContext, tenant, id uint64) (*campaignHeadRow, error) {
	var row campaignHeadRow
	if err := svcCtx.DB.WithContext(ctx).Table("campaigns").
		Select("id, campaign_key, name, kind, config_json, start_at, end_at, status, published_version").
		Where("tenant_id = ? AND id = ?", tenant, id).
		Limit(1).
		Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &row, nil
}

func loadLatestCampaignVersion(ctx context.Context, svcCtx *svc.ServiceContext, tenant, campaignID uint64) (*campaignVersionRow, error) {
	var row campaignVersionRow
	if err := svcCtx.DB.WithContext(ctx).Table("campaign_versions").
		Select("version, kind, name, state, config_json, start_at, end_at").
		Where("tenant_id = ? AND campaign_id = ?", tenant, campaignID).
		Order("version DESC").
		Limit(1).
		Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.Version == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &row, nil
}

func toCampaign(head *campaignHeadRow, version *campaignVersionRow) *marketing.Campaign {
	out := &marketing.Campaign{
		TenantId: head.ID, CampaignId: head.ID, CampaignKey: head.CampaignKey,
		Kind: marketing.CampaignKind(head.Kind), Name: head.Name,
		StartAtUnixMillis: head.StartAt.UnixMilli(), EndAtUnixMillis: head.EndAt.UnixMilli(),
		PublishedVersion: head.PublishedVersion,
	}
	// TenantId must be the tenant, not campaign id; set by caller in campaignAdminProto.
	if version == nil {
		out.State = marketing.CampaignState_CAMPAIGN_STATE_DRAFT
		return out
	}
	out.CampaignId = head.ID
	out.Name = version.Name
	out.Kind = marketing.CampaignKind(version.Kind)
	out.Version = version.Version
	out.State = marketing.CampaignState(version.State)
	out.StartAtUnixMillis = version.StartAt.UnixMilli()
	out.EndAtUnixMillis = version.EndAt.UnixMilli()
	out.Config = &marketing.CampaignConfig{}
	if version.ConfigJSON != "" {
		_ = protojson.Unmarshal([]byte(version.ConfigJSON), out.Config)
	}
	return out
}

func campaignAdminProto(head *campaignHeadRow, version *campaignVersionRow, tenant uint64) *marketing.Campaign {
	campaign := toCampaign(head, version)
	campaign.TenantId = tenant
	return campaign
}

func marshalCampaignConfig(config *marketing.CampaignConfig) (string, error) {
	if config == nil {
		return "{}", nil
	}
	raw, err := protojson.Marshal(config)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}
