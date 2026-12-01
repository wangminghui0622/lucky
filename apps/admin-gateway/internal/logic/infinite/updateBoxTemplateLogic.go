package infinite

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	gachapb "lucky/apps/gacha/gacha"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateBoxTemplateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateBoxTemplateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateBoxTemplateLogic {
	return &UpdateBoxTemplateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *UpdateBoxTemplateLogic) UpdateBoxTemplate(req *types.UpdateInfiniteBoxTemplateReq) (*types.InfiniteBoxTemplate, error) {
	resp, err := l.svcCtx.GachaRpc.UpdateBoxTemplate(l.ctx, &gachapb.UpdateBoxTemplateRequest{
		TemplateId: req.TemplateId, RequestId: req.RequestId,
		Name: req.Name, Description: req.Description, ImageUrl: req.ImageUrl,
		ExpiresDays: req.ExpiresDays, DailyOpenLimit: req.DailyOpenLimit, Status: req.Status,
		DropItems: toBoxDropItems(req.DropItems),
	})
	if err != nil {
		return nil, err
	}
	item := toBoxTemplate(resp.Template)
	return &item, nil
}
