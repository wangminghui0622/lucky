package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetBoxTemplateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetBoxTemplateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetBoxTemplateLogic {
	return &GetBoxTemplateLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetBoxTemplateLogic) GetBoxTemplate(in *gacha.GetBoxTemplateRequest) (*gacha.BoxTemplateResponse, error) {
	t, err := l.svcCtx.Store.GetBoxTemplate(l.ctx, in.TemplateId)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &gacha.BoxTemplateResponse{Template: toBoxTemplate(t)}, nil
}
