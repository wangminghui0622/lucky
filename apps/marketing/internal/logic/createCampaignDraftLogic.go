package logic

import (
	"context"
	"strings"
	"time"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type CreateCampaignDraftLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateCampaignDraftLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateCampaignDraftLogic {
	return &CreateCampaignDraftLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *CreateCampaignDraftLogic) CreateCampaignDraft(in *marketing.CreateCampaignDraftRequest) (*marketing.Campaign, error) {
	tenant := couponConsoleTenant(l.ctx, in.TenantId)
	if strings.TrimSpace(in.Name) == "" {
		return nil, status.Error(codes.InvalidArgument, "name required")
	}
	if in.StartAtUnixMillis <= 0 || in.EndAtUnixMillis <= in.StartAtUnixMillis {
		return nil, status.Error(codes.InvalidArgument, "invalid campaign time range")
	}
	configJSON, err := marshalCampaignConfig(in.Config)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid campaign config")
	}
	startAt := time.UnixMilli(in.StartAtUnixMillis)
	endAt := time.UnixMilli(in.EndAtUnixMillis)
	var campaignID uint64
	err = l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		if in.CampaignId == 0 {
			campaignKey := strings.TrimSpace(in.CampaignKey)
			if campaignKey == "" {
				return status.Error(codes.InvalidArgument, "campaignKey required")
			}
			campaign := struct {
				ID               uint64    `gorm:"column:id;primaryKey"`
				CampaignKey      string    `gorm:"column:campaign_key"`
				Name             string    `gorm:"column:name"`
				Kind             int32     `gorm:"column:kind"`
				ConfigJSON       string    `gorm:"column:config_json"`
				StartAt          time.Time `gorm:"column:start_at"`
				EndAt            time.Time `gorm:"column:end_at"`
				Status           int32     `gorm:"column:status"`
				PublishedVersion uint32    `gorm:"column:published_version"`
				TenantID         uint64    `gorm:"column:tenant_id"`
			}{
				CampaignKey: campaignKey, Name: in.Name, Kind: int32(in.Kind),
				ConfigJSON: configJSON, StartAt: startAt, EndAt: endAt,
				Status: campaignStatusActive, PublishedVersion: 0, TenantID: tenant,
			}
			if err := tx.Table("campaigns").Create(&campaign).Error; err != nil {
				return err
			}
			campaignID = campaign.ID
			if err := tx.Table("campaign_versions").Create(map[string]any{
				"campaign_id": campaignID, "version": 1, "kind": int32(in.Kind),
				"name": in.Name, "state": campaignVersionStateDraft, "config_json": configJSON,
				"start_at": startAt, "end_at": endAt, "created_at": gorm.Expr("NOW()"),
				"tenant_id": tenant,
			}).Error; err != nil {
				return err
			}
			return nil
		}
		campaignID = in.CampaignId
		head, err := loadCampaignHead(l.ctx, l.svcCtx, tenant, campaignID)
		if err != nil {
			return err
		}
		var next struct {
			Version uint32 `gorm:"column:next_version"`
		}
		if err := tx.Table("campaign_versions").
			Select("COALESCE(MAX(version), 0) + 1 AS next_version").
			Where("tenant_id = ? AND campaign_id = ?", tenant, campaignID).
			Scan(&next).Error; err != nil {
			return err
		}
		if err := tx.Table("campaigns").
			Where("tenant_id = ? AND id = ?", tenant, campaignID).
			Updates(map[string]any{
				"name": in.Name, "config_json": configJSON, "start_at": startAt,
				"end_at": endAt, "status": campaignStatusActive, "updated_at": gorm.Expr("NOW()"),
			}).Error; err != nil {
			return err
		}
		return tx.Table("campaign_versions").Create(map[string]any{
			"campaign_id": campaignID, "version": next.Version, "kind": head.Kind,
			"name": in.Name, "state": campaignVersionStateDraft, "config_json": configJSON,
			"start_at": startAt, "end_at": endAt, "created_at": gorm.Expr("NOW()"),
			"tenant_id": tenant,
		}).Error
	})
	if err != nil {
		return nil, err
	}
	head, err := loadCampaignHead(l.ctx, l.svcCtx, tenant, campaignID)
	if err != nil {
		return nil, err
	}
	version, err := loadLatestCampaignVersion(l.ctx, l.svcCtx, tenant, campaignID)
	if err != nil {
		return nil, err
	}
	return campaignAdminProto(head, version, tenant), nil
}
