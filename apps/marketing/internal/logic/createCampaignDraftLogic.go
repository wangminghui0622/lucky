package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateCampaignDraftLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateCampaignDraftLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateCampaignDraftLogic {
	return &CreateCampaignDraftLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ── 控制台：活动版本化（消息形状 campaign）──
func (l *CreateCampaignDraftLogic) CreateCampaignDraft(in *marketing.CreateCampaignDraftRequest) (*marketing.Campaign, error) {
	// todo: add your logic here and delete this line

	return &marketing.Campaign{}, nil
}
