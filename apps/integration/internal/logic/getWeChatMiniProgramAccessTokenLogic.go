package logic

import (
	"context"

	"lucky/apps/integration/integration"
	"lucky/apps/integration/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetWeChatMiniProgramAccessTokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetWeChatMiniProgramAccessTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetWeChatMiniProgramAccessTokenLogic {
	return &GetWeChatMiniProgramAccessTokenLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetWeChatMiniProgramAccessTokenLogic) GetWeChatMiniProgramAccessToken(in *integration.GetWeChatMiniProgramAccessTokenReq) (*integration.GetWeChatMiniProgramAccessTokenResp, error) {
	token, err := wechatMiniAccessToken(l.ctx, l.svcCtx)
	if err != nil {
		return nil, mapWeChatError(err)
	}
	return &integration.GetWeChatMiniProgramAccessTokenResp{AccessToken: token}, nil
}
