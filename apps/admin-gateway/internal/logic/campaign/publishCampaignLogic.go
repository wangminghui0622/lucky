package campaign

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type PublishCampaignLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPublishCampaignLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishCampaignLogic {
	return &PublishCampaignLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *PublishCampaignLogic) PublishCampaign(req *types.PublishCampaignReq) (*types.CampaignResp, error) {
	campaign, err := l.svcCtx.MarketingRpc.PublishCampaign(l.ctx, &marketing.PublishCampaignRequest{
		TenantId: uint64(req.TenantId), CampaignId: uint64(req.CampaignId),
	})
	if err != nil {
		return nil, err
	}
	out := toCampaign(campaign)
	return &out, nil
}
