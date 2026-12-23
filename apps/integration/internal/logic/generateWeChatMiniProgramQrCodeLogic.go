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
	return &GenerateWeChatMiniProgramQrCodeLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GenerateWeChatMiniProgramQrCodeLogic) GenerateWeChatMiniProgramQrCode(in *integration.GenerateWeChatMiniProgramQrCodeReq) (*integration.GenerateWeChatMiniProgramQrCodeResp, error) {
	if in == nil {
		return nil, mapWeChatError(errWeChatInvalid)
	}
	img, err := wechatMiniQrCode(l.ctx, l.svcCtx, in.Scene, in.Page, in.Width, in.CheckPath)
	if err != nil {
		return nil, mapWeChatError(err)
	}
	return &integration.GenerateWeChatMiniProgramQrCodeResp{ImagePng: img}, nil
}
