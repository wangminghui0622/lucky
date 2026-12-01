package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/store"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateBoxTemplateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateBoxTemplateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateBoxTemplateLogic {
	return &CreateBoxTemplateLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *CreateBoxTemplateLogic) CreateBoxTemplate(in *gacha.CreateBoxTemplateRequest) (*gacha.BoxTemplateResponse, error) {
	t, err := l.svcCtx.Store.CreateBoxTemplate(l.ctx, store.BoxTemplateInput{
		Name: in.Name, Description: in.Description, ImageURL: in.ImageUrl,
		ExpiresDays: in.ExpiresDays, DailyOpenLimit: in.DailyOpenLimit, Status: in.Status,
		DropItems: fromBoxDropItems(in.DropItems),
	})
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &gacha.BoxTemplateResponse{Template: toBoxTemplate(t)}, nil
}
