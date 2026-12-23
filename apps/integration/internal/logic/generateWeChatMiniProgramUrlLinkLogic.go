package logic

import (
	"context"

	"lucky/apps/integration/integration"
	"lucky/apps/integration/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GenerateWeChatMiniProgramUrlLinkLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGenerateWeChatMiniProgramUrlLinkLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GenerateWeChatMiniProgramUrlLinkLogic {
	return &GenerateWeChatMiniProgramUrlLinkLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GenerateWeChatMiniProgramUrlLinkLogic) GenerateWeChatMiniProgramUrlLink(in *integration.GenerateWeChatMiniProgramUrlLinkReq) (*integration.GenerateWeChatMiniProgramUrlLinkResp, error) {
	if in == nil {
		return nil, mapWeChatError(errWeChatInvalid)
	}
	link, err := wechatMiniUrlLink(l.ctx, l.svcCtx, in.Path, in.Query)
	if err != nil {
		return nil, mapWeChatError(err)
	}
	return &integration.GenerateWeChatMiniProgramUrlLinkResp{UrlLink: link}, nil
}
