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
	return &GenerateWeChatMiniProgramUrlLinkLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GenerateWeChatMiniProgramUrlLinkLogic) GenerateWeChatMiniProgramUrlLink(in *integration.GenerateWeChatMiniProgramUrlLinkReq) (*integration.GenerateWeChatMiniProgramUrlLinkResp, error) {
	// todo: add your logic here and delete this line

	return &integration.GenerateWeChatMiniProgramUrlLinkResp{}, nil
}
