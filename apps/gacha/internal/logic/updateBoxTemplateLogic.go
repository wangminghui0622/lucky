package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/store"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateBoxTemplateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateBoxTemplateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateBoxTemplateLogic {
	return &UpdateBoxTemplateLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *UpdateBoxTemplateLogic) UpdateBoxTemplate(in *gacha.UpdateBoxTemplateRequest) (*gacha.BoxTemplateResponse, error) {
	t, err := l.svcCtx.Store.UpdateBoxTemplate(l.ctx, in.TemplateId, store.BoxTemplateInput{
		Name: in.Name, Description: in.Description, ImageURL: in.ImageUrl,
		ExpiresDays: in.ExpiresDays, DailyOpenLimit: in.DailyOpenLimit, Status: in.Status,
		DropItems: fromBoxDropItems(in.DropItems),
	})
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &gacha.BoxTemplateResponse{Template: toBoxTemplate(t)}, nil
}
