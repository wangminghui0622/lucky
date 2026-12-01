package infinite

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	gachapb "lucky/apps/gacha/gacha"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetBoxTemplateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetBoxTemplateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetBoxTemplateLogic {
	return &GetBoxTemplateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetBoxTemplateLogic) GetBoxTemplate(req *types.InfiniteBoxTemplateReq) (*types.InfiniteBoxTemplate, error) {
	resp, err := l.svcCtx.GachaRpc.GetBoxTemplate(l.ctx, &gachapb.GetBoxTemplateRequest{TemplateId: req.TemplateId})
	if err != nil {
		return nil, err
	}
	item := toBoxTemplate(resp.Template)
	return &item, nil
}
