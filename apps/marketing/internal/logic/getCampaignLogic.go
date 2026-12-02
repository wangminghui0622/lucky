package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type GetCampaignLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetCampaignLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCampaignLogic {
	return &GetCampaignLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetCampaignLogic) GetCampaign(in *marketing.GetCampaignRequest) (*marketing.Campaign, error) {
	tenant := couponConsoleTenant(l.ctx, in.TenantId)
	if in.CampaignId == 0 {
		return nil, status.Error(codes.InvalidArgument, "campaignId required")
	}
	head, err := loadCampaignHead(l.ctx, l.svcCtx, tenant, in.CampaignId)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, status.Error(codes.NotFound, "campaign not found")
		}
		return nil, err
	}
	version, err := loadLatestCampaignVersion(l.ctx, l.svcCtx, tenant, in.CampaignId)
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	return campaignAdminProto(head, version, tenant), nil
}
