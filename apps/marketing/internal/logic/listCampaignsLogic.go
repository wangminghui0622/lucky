package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListCampaignsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListCampaignsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCampaignsLogic {
	return &ListCampaignsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ── campaign 活动域 ──
func (l *ListCampaignsLogic) ListCampaigns(in *marketing.ListCampaignsReq) (*marketing.ListCampaignsResp, error) {
	// todo: add your logic here and delete this line

	return &marketing.ListCampaignsResp{}, nil
}
