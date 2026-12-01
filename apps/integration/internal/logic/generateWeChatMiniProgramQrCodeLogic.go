package logic

import (
	"context"

	"lucky/apps/integration/integration"
	"lucky/apps/integration/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GenerateWeChatMiniProgramQrCodeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGenerateWeChatMiniProgramQrCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GenerateWeChatMiniProgramQrCodeLogic {
	return &GenerateWeChatMiniProgramQrCodeLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GenerateWeChatMiniProgramQrCodeLogic) GenerateWeChatMiniProgramQrCode(in *integration.GenerateWeChatMiniProgramQrCodeReq) (*integration.GenerateWeChatMiniProgramQrCodeResp, error) {
	// todo: add your logic here and delete this line

	return &integration.GenerateWeChatMiniProgramQrCodeResp{}, nil
}
