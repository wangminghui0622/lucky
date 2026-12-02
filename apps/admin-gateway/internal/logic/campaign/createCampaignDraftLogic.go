package campaign

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateCampaignDraftLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateCampaignDraftLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateCampaignDraftLogic {
	return &CreateCampaignDraftLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *CreateCampaignDraftLogic) CreateCampaignDraft(req *types.CreateCampaignDraftReq) (*types.CampaignResp, error) {
	campaignID := parseMillis(req.CampaignId)
	campaign, err := l.svcCtx.MarketingRpc.CreateCampaignDraft(l.ctx, &marketing.CreateCampaignDraftRequest{
		TenantId: uint64(req.TenantId), CampaignId: uint64(campaignID), CampaignKey: req.CampaignKey,
		Kind: marketing.CampaignKind(req.Kind), Name: req.Name,
		StartAtUnixMillis: parseMillis(req.StartAtUnixMillis), EndAtUnixMillis: parseMillis(req.EndAtUnixMillis),
		Config: parseCampaignConfig(req.Config),
	})
	if err != nil {
		return nil, err
	}
	out := toCampaign(campaign)
	return &out, nil
}
