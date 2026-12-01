package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type CampaignParticipateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCampaignParticipateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CampaignParticipateLogic {
	return &CampaignParticipateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// CampaignParticipate 统一参与入口（kind 分发 + idem_key 幂等重放 + PENDING 补发）
func (l *CampaignParticipateLogic) CampaignParticipate(in *marketing.CampaignParticipateReq) (*marketing.CampaignParticipateResp, error) {
	// todo: add your logic here and delete this line

	return &marketing.CampaignParticipateResp{}, nil
}
