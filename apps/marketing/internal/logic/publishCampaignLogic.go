package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type PublishCampaignLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPublishCampaignLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishCampaignLogic {
	return &PublishCampaignLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *PublishCampaignLogic) PublishCampaign(in *marketing.PublishCampaignRequest) (*marketing.Campaign, error) {
	// todo: add your logic here and delete this line

	return &marketing.Campaign{}, nil
}
