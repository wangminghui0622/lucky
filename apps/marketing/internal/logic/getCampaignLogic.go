package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCampaignLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetCampaignLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCampaignLogic {
	return &GetCampaignLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetCampaignLogic) GetCampaign(in *marketing.GetCampaignRequest) (*marketing.Campaign, error) {
	// todo: add your logic here and delete this line

	return &marketing.Campaign{}, nil
}
