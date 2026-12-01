package logic

import (
	"context"

	"lucky/apps/integration/integration"
	"lucky/apps/integration/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetAliPayOauthTokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetAliPayOauthTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAliPayOauthTokenLogic {
	return &GetAliPayOauthTokenLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetAliPayOauthTokenLogic) GetAliPayOauthToken(in *integration.GetAliPayOauthTokenReq) (*integration.GetAliPayOauthTokenResp, error) {
	// todo: add your logic here and delete this line

	return &integration.GetAliPayOauthTokenResp{}, nil
}
