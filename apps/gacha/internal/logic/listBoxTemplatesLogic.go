package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListBoxTemplatesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListBoxTemplatesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListBoxTemplatesLogic {
	return &ListBoxTemplatesLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListBoxTemplatesLogic) ListBoxTemplates(in *gacha.ListBoxTemplatesRequest) (*gacha.ListBoxTemplatesResponse, error) {
	limit := pageSize(in.PageSize)
	offset := parseOffset(in.PageToken)
	items, err := l.svcCtx.Store.ListBoxTemplates(l.ctx, offset, limit)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	out := &gacha.ListBoxTemplatesResponse{}
	for i := range items {
		out.Templates = append(out.Templates, toBoxTemplate(&items[i]))
	}
	out.NextPageToken = nextToken(offset, limit, len(items))
	return out, nil
}
