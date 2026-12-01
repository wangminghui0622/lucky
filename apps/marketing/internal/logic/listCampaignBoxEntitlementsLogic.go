package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListCampaignBoxEntitlementsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListCampaignBoxEntitlementsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCampaignBoxEntitlementsLogic {
	return &ListCampaignBoxEntitlementsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ---- 活动宝箱资格 ----
func (l *ListCampaignBoxEntitlementsLogic) ListCampaignBoxEntitlements(in *marketing.ListCampaignBoxEntitlementsReq) (*marketing.ListCampaignBoxEntitlementsResp, error) {
	// todo: add your logic here and delete this line

	return &marketing.ListCampaignBoxEntitlementsResp{}, nil
}
