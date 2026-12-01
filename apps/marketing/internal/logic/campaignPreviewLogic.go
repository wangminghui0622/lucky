package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type CampaignPreviewLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCampaignPreviewLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CampaignPreviewLogic {
	return &CampaignPreviewLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// CampaignPreview 参与预览（kind 分发，无写入）
func (l *CampaignPreviewLogic) CampaignPreview(in *marketing.CampaignPreviewReq) (*marketing.CampaignPreviewResp, error) {
	// todo: add your logic here and delete this line

	return &marketing.CampaignPreviewResp{}, nil
}
