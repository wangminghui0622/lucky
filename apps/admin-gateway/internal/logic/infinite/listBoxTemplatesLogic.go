package infinite

import (
	"context"
	"strconv"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	gachapb "lucky/apps/gacha/gacha"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListBoxTemplatesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListBoxTemplatesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListBoxTemplatesLogic {
	return &ListBoxTemplatesLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListBoxTemplatesLogic) ListBoxTemplates(req *types.PageReq) (*types.InfiniteBoxTemplateListResp, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	size := req.PageSize
	if size <= 0 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	token := ""
	if page > 1 {
		token = strconv.Itoa((page - 1) * size)
	}
	resp, err := l.svcCtx.GachaRpc.ListBoxTemplates(l.ctx, &gachapb.ListBoxTemplatesRequest{
		PageSize: int32(size), PageToken: token,
	})
	if err != nil {
		return nil, err
	}
	out := &types.InfiniteBoxTemplateListResp{NextPageToken: resp.NextPageToken}
	for _, t := range resp.Templates {
		out.List = append(out.List, toBoxTemplate(t))
	}
	return out, nil
}
