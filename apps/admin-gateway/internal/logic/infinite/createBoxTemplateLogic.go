package infinite

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	gachapb "lucky/apps/gacha/gacha"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateBoxTemplateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateBoxTemplateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateBoxTemplateLogic {
	return &CreateBoxTemplateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *CreateBoxTemplateLogic) CreateBoxTemplate(req *types.CreateInfiniteBoxTemplateReq) (*types.InfiniteBoxTemplate, error) {
	resp, err := l.svcCtx.GachaRpc.CreateBoxTemplate(l.ctx, &gachapb.CreateBoxTemplateRequest{
		RequestId: req.RequestId, Name: req.Name, Description: req.Description, ImageUrl: req.ImageUrl,
		ExpiresDays: req.ExpiresDays, DailyOpenLimit: req.DailyOpenLimit, Status: req.Status,
		DropItems: toBoxDropItems(req.DropItems),
	})
	if err != nil {
		return nil, err
	}
	item := toBoxTemplate(resp.Template)
	return &item, nil
}
