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
			res := tx.Exec(`INSERT INTO campaigns
				(campaign_key, name, kind, config_json, start_at, end_at, status, published_version, created_at, updated_at, tenant_id)
				VALUES (?, ?, ?, ?, ?, ?, ?, 0, NOW(), NOW(), ?)`,
				campaignKey, in.Name, int32(in.Kind), configJSON, startAt, endAt, campaignStatusActive, tenant)
			if res.Error != nil {
				return res.Error
			}
			var inserted struct {
				ID uint64 `gorm:"column:id"`
			}
			if err := tx.Raw(`SELECT LAST_INSERT_ID() AS id`).Scan(&inserted).Error; err != nil {
				return err
			}
			campaignID = inserted.ID
			if err := tx.Exec(`INSERT INTO campaign_versions
				(campaign_id, version, kind, name, state, config_json, start_at, end_at, created_at, tenant_id)
				VALUES (?, 1, ?, ?, ?, ?, ?, ?, NOW(), ?)`,
				campaignID, int32(in.Kind), in.Name, campaignVersionStateDraft, configJSON, startAt, endAt, tenant).Error; err != nil {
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
		if err := tx.Raw(`SELECT COALESCE(MAX(version), 0) + 1 AS next_version
			FROM campaign_versions WHERE tenant_id=? AND campaign_id=?`, tenant, campaignID).Scan(&next).Error; err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE campaigns SET name=?, config_json=?, start_at=?, end_at=?, status=?, updated_at=NOW()
			WHERE tenant_id=? AND id=?`, in.Name, configJSON, startAt, endAt, campaignStatusActive, tenant, campaignID).Error; err != nil {
			return err
		}
		return tx.Exec(`INSERT INTO campaign_versions
			(campaign_id, version, kind, name, state, config_json, start_at, end_at, created_at, tenant_id)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, NOW(), ?)`,
			campaignID, next.Version, head.Kind, in.Name, campaignVersionStateDraft, configJSON, startAt, endAt, tenant).Error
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
