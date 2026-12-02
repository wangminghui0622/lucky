package campaign

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCampaignLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetCampaignLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCampaignLogic {
	return &GetCampaignLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetCampaignLogic) GetCampaign(req *types.GetCampaignReq) (*types.CampaignResp, error) {
	campaign, err := l.svcCtx.MarketingRpc.GetCampaign(l.ctx, &marketing.GetCampaignRequest{
		CampaignId: uint64(req.CampaignId),
	})
	if err != nil {
		return nil, err
	}
	out := toCampaign(campaign)
	return &out, nil
}
