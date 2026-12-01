package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCampaignBoxEntitlementLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetCampaignBoxEntitlementLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCampaignBoxEntitlementLogic {
	return &GetCampaignBoxEntitlementLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetCampaignBoxEntitlementLogic) GetCampaignBoxEntitlement(in *marketing.GetCampaignBoxEntitlementReq) (*marketing.GetCampaignBoxEntitlementResp, error) {
	// todo: add your logic here and delete this line

	return &marketing.GetCampaignBoxEntitlementResp{}, nil
}
