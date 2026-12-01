// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package campaign

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateCampaignDraftLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 创建活动草稿（campaign.definition:write；可追加下一版草稿）
func NewCreateCampaignDraftLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateCampaignDraftLogic {
	return &CreateCampaignDraftLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateCampaignDraftLogic) CreateCampaignDraft(req *types.CreateCampaignDraftReq) (resp *types.CampaignResp, err error) {
	// todo: add your logic here and delete this line

	return
}
