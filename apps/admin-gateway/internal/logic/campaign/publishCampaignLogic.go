// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package campaign

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PublishCampaignLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 发布活动（campaign.definition:publish；发布最新 DRAFT 版本）
func NewPublishCampaignLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishCampaignLogic {
	return &PublishCampaignLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PublishCampaignLogic) PublishCampaign(req *types.PublishCampaignReq) (resp *types.CampaignResp, err error) {
	// todo: add your logic here and delete this line

	return
}
