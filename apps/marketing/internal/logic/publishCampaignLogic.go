package logic

import (
	"context"
	"errors"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type PublishCampaignLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPublishCampaignLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishCampaignLogic {
	return &PublishCampaignLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *PublishCampaignLogic) PublishCampaign(in *marketing.PublishCampaignRequest) (*marketing.Campaign, error) {
	tenant := couponConsoleTenant(l.ctx, in.TenantId)
	if in.CampaignId == 0 {
		return nil, status.Error(codes.InvalidArgument, "campaignId required")
	}
	head, err := loadCampaignHead(l.ctx, l.svcCtx, tenant, in.CampaignId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, "campaign not found")
		}
		return nil, err
	}
	version, err := loadLatestCampaignVersion(l.ctx, l.svcCtx, tenant, in.CampaignId)
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, "campaign has no draft version")
	}
	if version.State != campaignVersionStateDraft {
		return nil, status.Error(codes.FailedPrecondition, "latest campaign version is not draft")
	}
	err = l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("campaign_versions").
			Where("tenant_id = ? AND campaign_id = ? AND version = ?", tenant, in.CampaignId, version.Version).
			Update("state", campaignVersionStatePublished).Error; err != nil {
			return err
		}
		return tx.Table("campaigns").
			Where("tenant_id = ? AND id = ?", tenant, in.CampaignId).
			Updates(map[string]any{
				"status": campaignStatusActive, "published_version": version.Version,
				"config_json": version.ConfigJSON, "name": version.Name,
				"start_at": version.StartAt, "end_at": version.EndAt,
				"updated_at": gorm.Expr("NOW()"),
			}).Error
	})
	if err != nil {
		return nil, err
	}
	head, err = loadCampaignHead(l.ctx, l.svcCtx, tenant, in.CampaignId)
	if err != nil {
		return nil, err
	}
	version.State = campaignVersionStatePublished
	return campaignAdminProto(head, version, tenant), nil
}
